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
	"slices"
	"strings"
)

// the built-in roles from the highest: a scope without roles of its own inherits the highest of the scope above
var roleHierarchy = []string{"company-owner", "project-admin", "maintainer", "developer", "reporter", "guest"}

// only the built-in console roles are assigned and removed: the custom ones are managed elsewhere and left as they are
func isBuiltInRole(role Role) bool {
	return strings.HasPrefix(role.Name, builtInRolePrefix)
}

func isConsoleRole(role Role) bool {
	return isBuiltInRole(role) || strings.HasPrefix(role.Name, customRolePrefix)
}

// roleKey is the slug of a built-in role, e.g. developer, the title or the name of a custom one
func roleKey(role Role) string {
	if isBuiltInRole(role) {
		return strings.TrimPrefix(role.Name, builtInRolePrefix)
	}
	return firstNonEmpty(role.Title, role.Name)
}

// roleRank sorts the roles of the hierarchy from the highest, then the other built-in ones and the custom ones last
func roleRank(role Role) int {
	if rank := slices.Index(roleHierarchy, roleKey(role)); isBuiltInRole(role) && rank >= 0 {
		return rank
	}
	if isBuiltInRole(role) {
		return len(roleHierarchy)
	}
	return len(roleHierarchy) + 1
}

func isCompanyWide(assignment RoleAssignment) bool {
	return len(assignment.AppliedToScopes) == 0 || slices.Contains(assignment.AppliedToScopes, CompanyScope)
}

// scopeAssignments returns the direct assignments of the roles matching filter on scope, from the highest role.
// The company-wide ones are the company roles, the project and environment scopes inherit them.
func scopeAssignments(assignments []RoleAssignment, scope string, filter func(Role) bool) []RoleAssignment {
	result := make([]RoleAssignment, 0)
	for _, assignment := range assignments {
		if len(assignment.GroupID) > 0 || !filter(assignment.Role) {
			continue
		}
		companyWide := isCompanyWide(assignment)
		if (scope == CompanyScope && companyWide) || (scope != CompanyScope && !companyWide && slices.Contains(assignment.AppliedToScopes, scope)) {
			result = append(result, assignment)
		}
	}
	slices.SortStableFunc(result, func(first, second RoleAssignment) int { return roleRank(first.Role) - roleRank(second.Role) })
	return result
}

func roleKeys(assignments []RoleAssignment) []string {
	keys := make([]string, 0, len(assignments))
	for _, assignment := range assignments {
		keys = append(keys, roleKey(assignment.Role))
	}
	return keys
}

// companyRoles returns the console roles directly assigned to the company, from the highest
func companyRoles(assignments []RoleAssignment) []string {
	return roleKeys(scopeAssignments(assignments, CompanyScope, isConsoleRole))
}

// isHigherRole compares only the roles of the hierarchy: a custom role on its own scope always wins
func isHigherRole(key, otherKey string) bool {
	rank, otherRank := slices.Index(roleHierarchy, key), slices.Index(roleHierarchy, otherKey)
	return rank >= 0 && otherRank >= 0 && rank < otherRank
}

// shownRole is the role a scope shows: its own highest one, unless the one inherited from the scope above is higher
func shownRole(inheritedKey string, ownKeys []string) (key string, inherited bool) {
	if len(ownKeys) > 0 && !isHigherRole(inheritedKey, ownKeys[0]) {
		return ownKeys[0], false
	}
	return inheritedKey, true
}
