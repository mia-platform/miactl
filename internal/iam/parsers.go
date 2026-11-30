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
	"strconv"
	"strings"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

func RowForUser(user Principal) []string {
	groupNames := make([]string, 0, len(user.Groups))
	for _, group := range user.Groups {
		groupNames = append(groupNames, groupName(group.Name, group.Title))
	}
	return []string{
		user.ID,
		userName(user),
		orDash(user.Email),
		orDash(readableRoles(companyRoles(user.Roles))),
		orDash(strings.Join(groupNames, ", ")),
	}
}

// RowForServiceAccount shows the client id of the service account, the one its commands take
func RowForServiceAccount(serviceAccount Principal) []string {
	return []string{
		serviceAccountID(serviceAccount),
		serviceAccountName(serviceAccount),
		orDash(readableRoles(companyRoles(serviceAccount.Roles))),
	}
}

func RowForGroup(group Group) []string {
	return []string{
		group.ID,
		groupName(group.Name, group.Title),
		orDash(readableRoles(companyRoles(group.Roles))),
		strconv.Itoa(group.MembersCount),
	}
}

// RowForProjectPrincipal shows the roles of a user or a service account on the project and its environments
func RowForProjectPrincipal(projectID, entityType string) func(Principal) []string {
	return func(principal Principal) []string {
		if entityType == ServiceAccountsEntityName {
			return projectRow(projectID, serviceAccountID(principal), "service account", serviceAccountName(principal), principal.Roles)
		}
		return projectRow(projectID, principal.ID, UsersEntityName, userName(principal), principal.Roles)
	}
}

func RowForProjectGroup(projectID string) func(Group) []string {
	return func(group Group) []string {
		return projectRow(projectID, group.ID, GroupsEntityName, groupName(group.Name, group.Title), group.Roles)
	}
}

// projectRow shows the role of each scope, inherited from the scope above unless its own one is higher
func projectRow(projectID, id, entityType, name string, assignments []RoleAssignment) []string {
	caser := cases.Title(language.English)
	inheritedKey := ""
	if roles := companyRoles(assignments); len(roles) > 0 {
		inheritedKey = roles[0]
	}

	projectKey, inherited := shownRole(inheritedKey, roleKeys(scopeAssignments(assignments, ProjectScope(projectID), isConsoleRole)))
	projectRole := caser.String(readableRole(projectKey))
	if inherited && len(projectRole) > 0 {
		projectRole += " (inherited)"
	}

	ids := environmentIDs(projectID, assignments)
	environmentRoles := make([]string, 0, len(ids))
	for _, environmentID := range ids {
		ownKeys := roleKeys(scopeAssignments(assignments, EnvironmentScope(projectID, environmentID), isConsoleRole))
		environmentKey, environmentInherited := shownRole(projectKey, ownKeys)
		environmentRole := environmentID + "=" + caser.String(readableRole(environmentKey))
		if environmentInherited {
			environmentRole += " (inherited)"
		}
		environmentRoles = append(environmentRoles, environmentRole)
	}

	return []string{
		id,
		caser.String(entityType),
		name,
		projectRole,
		strings.Join(environmentRoles, " "),
	}
}

// environmentIDs returns the environments of the project with roles directly assigned
func environmentIDs(projectID string, assignments []RoleAssignment) []string {
	prefix := ProjectScope(projectID) + "/environments/"
	ids := make([]string, 0)
	for _, assignment := range assignments {
		if len(assignment.GroupID) > 0 || !isConsoleRole(assignment.Role) {
			continue
		}
		for _, scope := range assignment.AppliedToScopes {
			if id, found := strings.CutPrefix(scope, prefix); found && !slices.Contains(ids, id) {
				ids = append(ids, id)
			}
		}
	}
	slices.Sort(ids)
	return ids
}

func userName(user Principal) string {
	return firstNonEmpty(user.Name, user.PreferredUsername, user.Email, user.Subject)
}

func serviceAccountID(serviceAccount Principal) string {
	return firstNonEmpty(serviceAccount.ClientID, serviceAccount.Subject)
}

func serviceAccountName(serviceAccount Principal) string {
	return firstNonEmpty(serviceAccount.ClientName, serviceAccount.ClientID, serviceAccount.Subject)
}

// groupName names a built-in group without title by the last segment of its urn, as the Console
func groupName(name, title string) string {
	if len(title) > 0 {
		return title
	}
	if isBuiltInGroup(name) {
		return name[strings.LastIndex(name, ":")+1:]
	}
	return name
}

func readableRoles(roleKeys []string) string {
	caser := cases.Title(language.English)
	roles := make([]string, 0, len(roleKeys))
	for _, key := range roleKeys {
		roles = append(roles, readableRole(key))
	}
	return caser.String(strings.Join(roles, ", "))
}

func readableRole(role string) string {
	switch role {
	case "company-owner":
		return "company owner"
	case "project-admin":
		return "project administrator"
	default:
		return role
	}
}

func orDash(value string) string {
	if len(value) == 0 {
		return "-"
	}
	return value
}
