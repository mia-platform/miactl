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

	"github.com/mia-platform/miactl/internal/iam"
)

func TestEditRoleForEntity(t *testing.T) {
	companyID := "company"
	projectID := "project"
	base := roleChanges{companyID: companyID, projectID: projectID}
	with := func(entityType, entityID, environment, role string) roleChanges {
		changes := base
		changes.entityType, changes.entityID, changes.environmentName, changes.role = entityType, entityID, environment, role
		return changes
	}

	testCases := map[string]struct {
		changes       roleChanges
		fail          bool
		expectedCalls []string
		expectErr     bool
	}{
		"project role of a user": {
			changes:       with(iam.UsersEntityName, "user-1", "", "maintainer"),
			expectedCalls: []string{`POST /api/rbac/authz/principals/user-1/assign {"appliedToScopes":["/projects/project"],"id":"role-maintainer"}`},
		},
		"project role of a group": {
			changes:       with(iam.GroupsEntityName, "group-1", "", "maintainer"),
			expectedCalls: []string{`POST /api/rbac/authz/groups/group-1/assign {"appliedToScopes":["/projects/project"],"id":"role-maintainer"}`},
		},
		"project role of a service account replaces the previous one": {
			changes: with(iam.ServiceAccountsEntityName, "client-1", "", "maintainer"),
			expectedCalls: []string{
				`POST /api/rbac/authz/principals/principal-1/assign {"appliedToScopes":["/projects/project"],"id":"role-maintainer"}`,
				`POST /api/rbac/authz/principals/principal-1/unassign {"id":"a1"}`,
			},
		},
		"environment role": {
			changes: with(iam.ServiceAccountsEntityName, "client-1", "dev", "reporter"),
			expectedCalls: []string{
				`POST /api/rbac/authz/principals/principal-1/assign {"appliedToScopes":["/projects/project/environments/dev"],"id":"role-reporter"}`,
				`POST /api/rbac/authz/principals/principal-1/unassign {"id":"a2"}`,
			},
		},
		"invalid project role": {
			changes:   with(iam.UsersEntityName, "user-1", "", "company-owner"),
			expectErr: true,
		},
		"invalid environment role": {
			changes:   with(iam.UsersEntityName, "user-1", "dev", "wrong"),
			expectErr: true,
		},
		"missing company": {
			changes:   roleChanges{projectID: projectID, entityID: "user-1", entityType: iam.UsersEntityName, role: "developer"},
			expectErr: true,
		},
		"missing project": {
			changes:   roleChanges{companyID: companyID, entityID: "user-1", entityType: iam.UsersEntityName, role: "developer"},
			expectErr: true,
		},
		"missing entity": {
			changes:   with(iam.UsersEntityName, "", "", "developer"),
			expectErr: true,
		},
		"error from backend": {
			changes:   with(iam.UsersEntityName, "user-1", "", "developer"),
			fail:      true,
			expectErr: true,
		},
	}

	for testName, testCase := range testCases {
		t.Run(testName, func(t *testing.T) {
			fake := iam.NewFakeRBAC(t, companyID)
			fake.Principals = []iam.Principal{
				{ID: "user-1"},
				{ID: "principal-1", ClientID: "client-1", Roles: []iam.RoleAssignment{
					{ID: "a1", Role: iam.BuiltInRole("developer"), AppliedToScopes: []string{iam.ProjectScope(projectID)}},
					{ID: "a2", Role: iam.BuiltInRole("guest"), AppliedToScopes: []string{iam.EnvironmentScope(projectID, "dev")}},
				}},
			}
			fake.Groups = []iam.Group{{ID: "group-1", Name: "devs"}}
			fake.Fail = testCase.fail

			err := editRoleForEntity(t.Context(), fake.Client(t), testCase.changes)
			if testCase.expectErr {
				assert.Error(t, err)
				assert.Empty(t, fake.Calls)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, testCase.expectedCalls, fake.Calls)
		})
	}
}
