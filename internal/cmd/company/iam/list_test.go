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
	"fmt"
	"strconv"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mia-platform/miactl/internal/clioptions"
	"github.com/mia-platform/miactl/internal/iam"
	"github.com/mia-platform/miactl/internal/printer"
)

func TestListAllIAMIdentitiesNotAvailable(t *testing.T) {
	cmd := ListCmd(clioptions.NewCLIOptions())
	cmd.SetArgs([]string{"--users"})
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	assert.ErrorIs(t, cmd.Execute(), iam.ErrNotAvailable)
}

func TestListEntities(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	companyID := "company-id"
	fake := iam.NewFakeRBAC(t, companyID)
	for i := range iam.PageSize + 1 {
		fake.Principals = append(fake.Principals, iam.Principal{ID: fmt.Sprintf("user-%d", i), Email: "user@example.com"})
	}
	fake.Principals = append(fake.Principals, iam.Principal{ID: "principal-sa", ClientID: "client-1"})
	fake.Groups = []iam.Group{{ID: "group-1", Name: "devs"}}

	testCases := map[string]struct {
		companyID     string
		entityType    string
		continueToken string
		expectedRows  int
		expectedNext  string
		expectErr     bool
	}{
		"first page of users": {
			companyID:    companyID,
			entityType:   iam.UsersEntityName,
			expectedRows: iam.PageSize,
			expectedNext: fmt.Sprintf("--continue %d", iam.PageSize),
		},
		"next page of users": {
			companyID:     companyID,
			entityType:    iam.UsersEntityName,
			continueToken: strconv.Itoa(iam.PageSize),
			expectedRows:  1,
		},
		"service accounts": {
			companyID:    companyID,
			entityType:   iam.ServiceAccountsEntityName,
			expectedRows: 1,
		},
		"groups": {
			companyID:    companyID,
			entityType:   iam.GroupsEntityName,
			expectedRows: 1,
		},
		"missing company": {
			entityType: iam.UsersEntityName,
			expectErr:  true,
		},
	}

	for testName, testCase := range testCases {
		t.Run(testName, func(t *testing.T) {
			p := &recordingPrinter{}
			out := &bytes.Buffer{}
			err := listEntities(t.Context(), fake.Client(t), testCase.companyID, testCase.entityType, testCase.continueToken, false, p, out)
			if testCase.expectErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Len(t, p.rows, testCase.expectedRows)
			if len(testCase.expectedNext) > 0 {
				assert.Contains(t, out.String(), testCase.expectedNext)
			} else {
				assert.Empty(t, out.String())
			}
		})
	}
}

type recordingPrinter struct {
	printer.NopPrinter

	rows [][]string
}

func (p *recordingPrinter) Keys(...string) printer.IPrinter { return p }

func (p *recordingPrinter) BulkRecords(rows ...[]string) printer.IPrinter {
	p.rows = append(p.rows, rows...)
	return p
}

func TestNotAvailableCommands(t *testing.T) {
	options := clioptions.NewCLIOptions()
	testCases := map[string][]string{
		"add user":                  {"add", "user", "--email", "user@example.com", "--role", "guest"},
		"add group":                 {"add", "group", "devs"},
		"add group member":          {"add", "group-member", "--group-id", "group-1"},
		"remove user":               {"remove", "user", "--user-id", "user-1"},
		"remove group":              {"remove", "group"},
		"remove group member":       {"remove", "group-member", "--group-id", "group-1"},
		"create basic sa":           {"add", "serviceaccount", "basic", "foo", "--role", "guest"},
		"list all":                  {"list", "--users"},
		"list all without any flag": {"list"},
	}

	for testName, args := range testCases {
		t.Run(testName, func(t *testing.T) {
			cmd := &cobra.Command{Use: "iam"}
			cmd.AddCommand(AddCmd(options), RemoveCmd(options), ListCmd(options))
			cmd.SetArgs(args)
			cmd.SetOut(&bytes.Buffer{})
			cmd.SetErr(&bytes.Buffer{})
			assert.ErrorIs(t, cmd.Execute(), iam.ErrNotAvailable)
		})
	}
}
