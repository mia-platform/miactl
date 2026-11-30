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
	"github.com/stretchr/testify/require"
)

func TestEditRole(t *testing.T) {
	companyID := "company-id"
	projectScope := ProjectScope("project-id")
	envScope := EnvironmentScope("project-id", "dev")
	customRole := Role{ID: "role-custom", Name: customRolePrefix + "custom"}

	assignment := func(id, key string, scopes ...string) RoleAssignment {
		return RoleAssignment{ID: id, Role: BuiltInRole(key), AppliedToScopes: scopes}
	}

	testCases := map[string]struct {
		entityType    string
		entityID      string
		scope         string
		roleKey       string
		principal     Principal
		group         Group
		expectedCalls []string
		expectErr     string
	}{
		"company role of a user is replaced, assigning first": {
			entityType: UsersEntityName,
			entityID:   "user-1",
			scope:      CompanyScope,
			roleKey:    "maintainer",
			principal: Principal{ID: "user-1", Roles: []RoleAssignment{
				assignment("a1", "developer", CompanyScope),
				{ID: "a2", Role: BuiltInRole("guest")},
				{ID: "a3", Role: customRole, AppliedToScopes: []string{CompanyScope}},
				{ID: "a4", Role: BuiltInRole("company-owner"), AppliedToScopes: []string{CompanyScope}, GroupID: "group-1"},
			}},
			expectedCalls: []string{
				`POST /api/rbac/authz/principals/user-1/assign {"appliedToScopes":["/"],"id":"role-maintainer"}`,
				`POST /api/rbac/authz/principals/user-1/unassign {"id":"a1"}`,
				`POST /api/rbac/authz/principals/user-1/unassign {"id":"a2"}`,
			},
		},
		"unchanged highest role keeps the lower ones": {
			entityType: UsersEntityName,
			entityID:   "user-1",
			scope:      CompanyScope,
			roleKey:    "developer",
			principal: Principal{ID: "user-1", Roles: []RoleAssignment{
				assignment("a1", "developer", CompanyScope),
				assignment("a2", "guest", CompanyScope),
			}},
		},
		"role already among the lower ones is not assigned again": {
			entityType: UsersEntityName,
			entityID:   "user-1",
			scope:      CompanyScope,
			roleKey:    "guest",
			principal: Principal{ID: "user-1", Roles: []RoleAssignment{
				assignment("a1", "developer", CompanyScope),
				assignment("a2", "guest", CompanyScope),
			}},
			expectedCalls: []string{`POST /api/rbac/authz/principals/user-1/unassign {"id":"a1"}`},
		},
		"project role of a service account, found by its client id": {
			entityType: ServiceAccountsEntityName,
			entityID:   "client-1",
			scope:      projectScope,
			roleKey:    "developer",
			principal: Principal{ID: "principal-1", ClientID: "client-1", Roles: []RoleAssignment{
				assignment("a1", "maintainer", CompanyScope),
			}},
			expectedCalls: []string{`POST /api/rbac/authz/principals/principal-1/assign {"appliedToScopes":["/projects/project-id"],"id":"role-developer"}`},
		},
		"an assignment on several scopes is kept on the others": {
			entityType: UsersEntityName,
			entityID:   "user-1",
			scope:      envScope,
			roleKey:    "",
			principal: Principal{ID: "user-1", Roles: []RoleAssignment{
				assignment("a1", "developer", projectScope, envScope),
				assignment("a2", "maintainer", CompanyScope),
			}},
			expectedCalls: []string{
				`POST /api/rbac/authz/principals/user-1/assign {"appliedToScopes":["/projects/project-id"],"id":"role-developer"}`,
				`POST /api/rbac/authz/principals/user-1/unassign {"id":"a1"}`,
			},
		},
		"removing a project role leaves the company ones": {
			entityType: GroupsEntityName,
			entityID:   "group-1",
			scope:      projectScope,
			group: Group{ID: "group-1", Name: "developers", Roles: []RoleAssignment{
				assignment("a1", "developer", projectScope),
				assignment("a2", "guest", CompanyScope),
			}},
			expectedCalls: []string{`POST /api/rbac/authz/groups/group-1/unassign {"id":"a1"}`},
		},
		"company role of a built-in group is not changed": {
			entityType: GroupsEntityName,
			entityID:   "group-1",
			scope:      CompanyScope,
			roleKey:    "developer",
			group:      Group{ID: "group-1", Name: builtInGroupPrefix + "admins"},
			expectErr:  "built-in group",
		},
		"unknown role": {
			entityType: UsersEntityName,
			entityID:   "user-1",
			scope:      CompanyScope,
			roleKey:    "unknown",
			principal:  Principal{ID: "user-1"},
			expectErr:  "role unknown not found",
		},
		"unknown service account": {
			entityType: ServiceAccountsEntityName,
			entityID:   "missing",
			scope:      CompanyScope,
			roleKey:    "developer",
			principal:  Principal{ID: "principal-1", ClientID: "client-1"},
			expectErr:  "service account missing not found",
		},
	}

	for testName, testCase := range testCases {
		t.Run(testName, func(t *testing.T) {
			fake := NewFakeRBAC(t, companyID)
			fake.Principals = []Principal{testCase.principal}
			fake.Groups = []Group{testCase.group}

			err := EditRole(t.Context(), fake.Client(t), Context{CompanyID: companyID}, testCase.entityType, testCase.entityID, testCase.scope, testCase.roleKey)
			if len(testCase.expectErr) > 0 {
				require.ErrorContains(t, err, testCase.expectErr)
				assert.Empty(t, fake.Calls)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, testCase.expectedCalls, fake.Calls)
		})
	}
}

func TestEditRoleBackendError(t *testing.T) {
	fake := NewFakeRBAC(t, "company-id")
	fake.Fail = true
	err := EditRole(t.Context(), fake.Client(t), Context{CompanyID: "company-id"}, UsersEntityName, "user-1", CompanyScope, "")
	assert.Error(t, err)
}
