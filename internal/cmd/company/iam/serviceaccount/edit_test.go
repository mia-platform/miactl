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

package serviceaccount

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mia-platform/miactl/internal/iam"
	"github.com/mia-platform/miactl/internal/resources"
)

func TestEditServiceAccount(t *testing.T) {
	companyID := "company-id"
	entityID := "entity-1"
	testCases := map[string]struct {
		companyID string
		role      resources.IAMRole
		entityID  string
		fail      bool
		expectErr bool
	}{
		"edit role": {
			companyID: companyID,
			role:      resources.IAMRoleGuest,
			entityID:  entityID,
		},
		"missing company": {
			role:      resources.IAMRoleGuest,
			entityID:  entityID,
			expectErr: true,
		},
		"missing id": {
			companyID: companyID,
			role:      resources.IAMRoleGuest,
			expectErr: true,
		},
		"wrong role": {
			companyID: companyID,
			role:      resources.IAMRole("example"),
			entityID:  entityID,
			expectErr: true,
		},
		"error from backend": {
			companyID: companyID,
			role:      resources.IAMRoleCompanyOwner,
			entityID:  entityID,
			fail:      true,
			expectErr: true,
		},
	}

	for testName, testCase := range testCases {
		t.Run(testName, func(t *testing.T) {
			fake := iam.NewFakeRBAC(t, companyID)
			fake.Principals = []iam.Principal{{ID: "principal-1", ClientID: entityID}}
			fake.Fail = testCase.fail
			err := editCompanyServiceAccount(t.Context(), fake.Client(t), testCase.companyID, testCase.entityID, testCase.role)
			if testCase.expectErr {
				assert.Error(t, err)
				assert.Empty(t, fake.Calls)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, []string{`POST /api/rbac/authz/principals/principal-1/assign {"appliedToScopes":["/"],"id":"role-guest"}`}, fake.Calls)
		})
	}
}
