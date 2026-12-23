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
)

func TestRemoveServiceAccount(t *testing.T) {
	companyID := "company-id"
	testCases := map[string]struct {
		companyID        string
		serviceAccountID string
		fail             bool
		expectErr        bool
	}{
		"remove service account": {
			companyID:        companyID,
			serviceAccountID: "client-1",
		},
		"missing company": {
			serviceAccountID: "client-1",
			expectErr:        true,
		},
		"missing service account id": {
			companyID: companyID,
			expectErr: true,
		},
		"error from backend": {
			companyID:        companyID,
			serviceAccountID: "client-1",
			fail:             true,
			expectErr:        true,
		},
	}

	for testName, testCase := range testCases {
		t.Run(testName, func(t *testing.T) {
			fake := iam.NewFakeRBAC(t, companyID)
			fake.Fail = testCase.fail
			err := removeCompanyServiceAccount(t.Context(), fake.Client(t), testCase.companyID, testCase.serviceAccountID)
			if testCase.expectErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, []string{"DELETE /api/rbac/service-accounts/client-1"}, fake.Calls)
		})
	}
}
