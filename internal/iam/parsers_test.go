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
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRows(t *testing.T) {
	customRole := Role{ID: "role-custom", Name: customRolePrefix + "auditor", Title: "Auditor"}

	user := Principal{
		ID:    "user-1",
		Name:  "John Doe",
		Email: "john@example.com",
		Roles: []RoleAssignment{
			{ID: "a1", Role: BuiltInRole("guest"), AppliedToScopes: []string{CompanyScope}},
			{ID: "a2", Role: customRole},
			{ID: "a3", Role: BuiltInRole("project-admin"), AppliedToScopes: []string{CompanyScope}},
			{ID: "a4", Role: BuiltInRole("company-owner"), GroupID: "group-1"},
		},
		Groups: []GroupRef{{ID: "group-1", Name: builtInGroupPrefix + "admins"}, {ID: "group-2", Name: "devs", Title: "Developers"}},
	}
	assert.Equal(t,
		[]string{"user-1", "John Doe", "john@example.com", "Project Administrator, Guest, Auditor", "admins, Developers"},
		RowForUser(user))
	assert.Equal(t,
		[]string{"user-2", "jdoe", "-", "-", "-"},
		RowForUser(Principal{ID: "user-2", PreferredUsername: "jdoe"}))

	serviceAccount := Principal{ID: "principal-1", ClientID: "client-1", ClientName: "deployer", Roles: []RoleAssignment{
		{ID: "a1", Role: BuiltInRole("developer"), AppliedToScopes: []string{CompanyScope}},
	}}
	assert.Equal(t, []string{"client-1", "deployer", "Developer"}, RowForServiceAccount(serviceAccount))

	group := Group{ID: "group-1", Name: builtInGroupPrefix + "admins", MembersCount: 3, Roles: []RoleAssignment{
		{ID: "a1", Role: BuiltInRole("company-owner"), AppliedToScopes: []string{CompanyScope}},
	}}
	assert.Equal(t, []string{"group-1", "admins", "Company Owner", "3"}, RowForGroup(group))
}

func TestProjectRows(t *testing.T) {
	projectID := "project-id"
	assignments := []RoleAssignment{
		{ID: "a1", Role: BuiltInRole("developer"), AppliedToScopes: []string{CompanyScope}},
		{ID: "a2", Role: BuiltInRole("maintainer"), AppliedToScopes: []string{ProjectScope(projectID), EnvironmentScope(projectID, "prod")}},
		{ID: "a3", Role: BuiltInRole("guest"), AppliedToScopes: []string{EnvironmentScope(projectID, "dev")}},
		{ID: "a4", Role: BuiltInRole("guest"), AppliedToScopes: []string{EnvironmentScope("other-project", "dev")}},
	}

	testCases := map[string]struct {
		row      []string
		expected []string
	}{
		"user with its own project role, higher than the company one": {
			row:      RowForProjectPrincipal(projectID, UsersEntityName)(Principal{ID: "user-1", Email: "john@example.com", Roles: assignments}),
			expected: []string{"user-1", "User", "john@example.com", "Maintainer", "dev=Maintainer (inherited) prod=Maintainer"},
		},
		"service account inheriting the company role": {
			row: RowForProjectPrincipal(projectID, ServiceAccountsEntityName)(Principal{ID: "principal-1", ClientID: "client-1", Roles: []RoleAssignment{
				{ID: "a1", Role: BuiltInRole("developer"), AppliedToScopes: []string{CompanyScope}},
			}}),
			expected: []string{"client-1", "Service Account", "client-1", "Developer (inherited)", ""},
		},
		"group without roles": {
			row:      RowForProjectGroup(projectID)(Group{ID: "group-1", Name: "devs"}),
			expected: []string{"group-1", "Group", "devs", "", ""},
		},
	}

	for testName, testCase := range testCases {
		t.Run(testName, func(t *testing.T) {
			assert.Equal(t, testCase.expected, testCase.row)
		})
	}
}
