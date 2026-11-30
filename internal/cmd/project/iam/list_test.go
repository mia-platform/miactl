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
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mia-platform/miactl/internal/iam"
	"github.com/mia-platform/miactl/internal/printer"
)

func TestListEntities(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	companyID := "company-id"
	projectID := "project-id"
	fake := iam.NewFakeRBAC(t, companyID)
	fake.Principals = []iam.Principal{{ID: "user-1"}, {ID: "principal-1", ClientID: "client-1"}}
	fake.Groups = []iam.Group{{ID: "group-1", Name: "devs"}}

	testCases := map[string]struct {
		companyID  string
		projectID  string
		entityType string
		err        error
	}{
		"users":            {companyID: companyID, projectID: projectID, entityType: iam.UsersEntityName},
		"groups":           {companyID: companyID, projectID: projectID, entityType: iam.GroupsEntityName},
		"service accounts": {companyID: companyID, projectID: projectID, entityType: iam.ServiceAccountsEntityName},
		"all the entities": {companyID: companyID, projectID: projectID, err: iam.ErrNotAvailable},
		"missing company":  {projectID: projectID, entityType: iam.UsersEntityName},
		"missing project":  {companyID: companyID, entityType: iam.UsersEntityName},
	}

	for testName, testCase := range testCases {
		t.Run(testName, func(t *testing.T) {
			err := listEntities(t.Context(), fake.Client(t), testCase.companyID, testCase.projectID, testCase.entityType, "", false, &printer.NopPrinter{}, &bytes.Buffer{})
			switch {
			case testCase.err != nil:
				assert.ErrorIs(t, err, testCase.err)
			case len(testCase.companyID) == 0 || len(testCase.projectID) == 0:
				assert.Error(t, err)
			default:
				assert.NoError(t, err)
			}
		})
	}
}
