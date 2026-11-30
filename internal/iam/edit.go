// Copyright Mia srl
// SPDX-License-Identifier: Apache-2.0
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package iam

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/mia-platform/miactl/internal/client"
)

func ProjectScope(projectID string) string {
	return "/projects/" + projectID
}

func EnvironmentScope(projectID, environmentID string) string {
	return ProjectScope(projectID) + "/environments/" + environmentID
}

// EditRole replaces the built-in console roles the entity has on scope with roleKey, or removes them if roleKey is empty.
// A service account is identified by its client id.
func EditRole(ctx context.Context, c *client.APIClient, iamCtx Context, entityType, entityID, scope, roleKey string) error {
	roleID := ""
	if len(roleKey) > 0 {
		var err error
		if roleID, err = RoleID(ctx, c, iamCtx, roleKey); err != nil {
			return err
		}
	}

	var entityPath string
	var assignments []RoleAssignment
	switch entityType {
	case UsersEntityName:
		principal, err := GetPrincipal(ctx, c, iamCtx, entityID)
		if err != nil {
			return err
		}
		entityPath, assignments = principalsPath+"/"+principal.ID, principal.Roles
	case ServiceAccountsEntityName:
		principal, err := FindServiceAccountPrincipal(ctx, c, iamCtx, entityID)
		if err != nil {
			return err
		}
		entityPath, assignments = principalsPath+"/"+principal.ID, principal.Roles
	case GroupsEntityName:
		group, err := GetGroup(ctx, c, iamCtx, entityID)
		if err != nil {
			return err
		}
		// as the Console, the company roles of the groups seeded in every company are not changed
		if scope == CompanyScope && isBuiltInGroup(group.Name) {
			return errors.New("the company role of a built-in group cannot be changed")
		}
		entityPath, assignments = groupsPath+"/"+group.ID, group.Roles
	default:
		return fmt.Errorf("unknown IAM entity: %q", entityType)
	}

	return replaceScopeRole(ctx, c, iamCtx, entityPath, assignments, scope, roleID)
}

// replaceScopeRole replaces the built-in console roles directly assigned on scope with roleID.
// While the highest one is unchanged the lower ones stay. The new role is assigned before the others are removed:
// a failure in between leaves an extra role rather than no role at all.
func replaceScopeRole(ctx context.Context, c *client.APIClient, iamCtx Context, entityPath string, assignments []RoleAssignment, scope, roleID string) error {
	current := scopeAssignments(assignments, scope, isBuiltInRole)
	if len(roleID) > 0 && len(current) > 0 && current[0].Role.ID == roleID {
		return nil
	}

	hasNewRole := slices.ContainsFunc(current, func(assignment RoleAssignment) bool { return assignment.Role.ID == roleID })
	if len(roleID) > 0 && !hasNewRole {
		if err := assignRole(ctx, c, iamCtx, entityPath, roleID, []string{scope}); err != nil {
			return err
		}
	}

	for _, assignment := range current {
		if assignment.Role.ID == roleID {
			continue
		}
		// the api cannot change the scopes of an assignment: it is re-created on the ones it keeps, then removed
		keptScopes := slices.DeleteFunc(slices.Clone(assignment.AppliedToScopes), func(s string) bool { return s == scope })
		if len(keptScopes) > 0 && !isAssigned(assignments, current, assignment.Role.ID, keptScopes) {
			if err := assignRole(ctx, c, iamCtx, entityPath, assignment.Role.ID, keptScopes); err != nil {
				return err
			}
		}
		if err := unassignRole(ctx, c, iamCtx, entityPath, assignment.ID); err != nil {
			return err
		}
	}
	return nil
}

// isAssigned tells if a direct assignment, other than the removed ones, already gives roleID on exactly scopes
func isAssigned(assignments, removed []RoleAssignment, roleID string, scopes []string) bool {
	return slices.ContainsFunc(assignments, func(assignment RoleAssignment) bool {
		isRemoved := slices.ContainsFunc(removed, func(r RoleAssignment) bool { return r.ID == assignment.ID })
		return !isRemoved && len(assignment.GroupID) == 0 && assignment.Role.ID == roleID && sameScopes(assignment.AppliedToScopes, scopes)
	})
}

func sameScopes(scopes, otherScopes []string) bool {
	if len(scopes) != len(otherScopes) {
		return false
	}
	for _, scope := range scopes {
		if !slices.Contains(otherScopes, scope) {
			return false
		}
	}
	return true
}
