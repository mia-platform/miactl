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

package jwt

import (
	"bytes"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mia-platform/miactl/internal/iam"
	"github.com/mia-platform/miactl/internal/resources"
)

func TestPublicKeyFromKey(t *testing.T) {
	key, err := generateRSAKey()
	require.NoError(t, err)

	publicKey := publicKeyFromKey(key)
	assert.Equal(t, "sig", publicKey.Use)
	assert.Equal(t, "RSA", publicKey.Type)
	assert.Equal(t, "RS256", publicKey.Algorithm)
	assert.Equal(t, defaultKeyID, publicKey.KeyID)
	assert.NotEmpty(t, publicKey.Modulus)
	assert.Equal(t, "AQAB", publicKey.Exponent)
}

func TestCreateServiceAccount(t *testing.T) {
	companyID := "company-id"
	testCases := map[string]struct {
		companyID     string
		role          resources.IAMRole
		roles         []iam.Role
		fail          bool
		expectErr     bool
		expectCreated bool
	}{
		"create successful": {
			companyID:     companyID,
			role:          resources.IAMRoleGuest,
			expectCreated: true,
		},
		"wrong role": {
			companyID: companyID,
			role:      resources.IAMRole("wrong"),
			expectErr: true,
		},
		"missing company": {
			role:      resources.IAMRoleGuest,
			expectErr: true,
		},
		"remote error": {
			companyID: companyID,
			role:      resources.IAMRoleGuest,
			fail:      true,
			expectErr: true,
		},
		"role not assigned keeps the credentials": {
			companyID:     companyID,
			role:          resources.IAMRoleGuest,
			roles:         []iam.Role{},
			expectErr:     true,
			expectCreated: true,
		},
	}

	for testName, testCase := range testCases {
		t.Run(testName, func(t *testing.T) {
			fake := iam.NewFakeRBAC(t, companyID)
			fake.Fail = testCase.fail
			if testCase.roles != nil {
				fake.Roles = testCase.roles
			}

			credentials, err := createJWTServiceAccount(t.Context(), fake.Client(t), "foo", testCase.companyID, testCase.role)
			if testCase.expectErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, `POST /api/rbac/authz/principals/principal-new/assign {"appliedToScopes":["/"],"id":"role-guest"}`, fake.Calls[1])
			}
			if !testCase.expectCreated {
				assert.Nil(t, credentials)
				return
			}
			require.NotNil(t, credentials)
			assert.Equal(t, "new-client-id", credentials.ClientID)
			assert.Equal(t, defaultKeyID, credentials.KeyID)
			assert.Contains(t, fake.Calls[0], `POST /api/rbac/service-accounts/register {"client_name":"foo","jwks":{"keys":[{"kty":"RSA","use":"sig","alg":"RS256","kid":"miactl"`)
		})
	}
}

func TestSaveCredentials(t *testing.T) {
	testBuffer := bytes.NewBuffer([]byte{})
	testCredentials := &resources.JWTServiceAccountJSON{
		Type:           "type",
		KeyID:          "key-id",
		PrivateKeyData: "data",
		ClientID:       "client-id",
	}
	expectedString := `Service account created, save the following json for later uses:
{
	"type": "type",
	"key-id": "key-id",
	"private-key-data": "data",
	"client-id": "client-id"
}
`
	err := saveCredentialsIfNeeded(testCredentials, "", testBuffer)
	assert.NoError(t, err)
	assert.Equal(t, expectedString, testBuffer.String())
	testBuffer.Reset()

	testFile := filepath.Join(t.TempDir(), "file.json")
	expectedString = fmt.Sprintf("Service account created, credentials saved in %s\n", testFile)
	err = saveCredentialsIfNeeded(testCredentials, testFile, testBuffer)
	assert.NoError(t, err)
	assert.Equal(t, expectedString, testBuffer.String())
}
