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

func TestRemoveRoleForEntity(t *testing.T) {
	companyID := "company"
	projectID := "project"
	testCases := map[string]struct {
		changes       roleChanges
		fail          bool
		expectedCalls []string
		expectErr     bool
	}{
		"project role": {
			changes:       roleChanges{companyID: companyID, projectID: projectID, entityID: "client-1", entityType: iam.ServiceAccountsEntityName},
			expectedCalls: []string{`POST /api/rbac/authz/principals/principal-1/unassign {"id":"a1"}`},
		},
		"environment role": {
			changes:       roleChanges{companyID: companyID, projectID: projectID, entityID: "client-1", entityType: iam.ServiceAccountsEntityName, environmentName: "dev"},
			expectedCalls: []string{`POST /api/rbac/authz/principals/principal-1/unassign {"id":"a2"}`},
		},
		"no role to remove": {
			changes: roleChanges{companyID: companyID, projectID: projectID, entityID: "user-1", entityType: iam.UsersEntityName},
		},
		"missing entity": {
			changes:   roleChanges{companyID: companyID, projectID: projectID, entityType: iam.UsersEntityName},
			expectErr: true,
		},
		"error from backend": {
			changes:   roleChanges{companyID: companyID, projectID: projectID, entityID: "user-1", entityType: iam.UsersEntityName},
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

			err := removeRoleForEntity(t.Context(), fake.Client(t), testCase.changes)
			if testCase.expectErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, testCase.expectedCalls, fake.Calls)
		})
	}
}
