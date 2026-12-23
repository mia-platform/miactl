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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mia-platform/miactl/internal/printer"
)

type countingPrinter struct {
	printer.NopPrinter

	rows int
}

func (p *countingPrinter) Keys(...string) printer.IPrinter { return p }

func (p *countingPrinter) BulkRecords(rows ...[]string) printer.IPrinter {
	p.rows += len(rows)
	return p
}

func TestListPageNext(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())

	fake := NewFakeRBAC(t, "company-id")
	for i := range 2*PageSize + 1 {
		fake.Principals = append(fake.Principals, Principal{ID: fmt.Sprintf("user-%d", i)})
	}
	c := fake.Client(t)
	iamCtx := Context{CompanyID: "company-id"}

	list := func(useNext bool) (int, string, error) {
		p := &countingPrinter{}
		out := &bytes.Buffer{}
		err := ListPage(t.Context(), c, iamCtx, UsersEntityName, "", useNext, RowForUser, RowForGroup, nil, p, out)
		return p.rows, out.String(), err
	}

	_, _, err := list(true)
	require.ErrorContains(t, err, "no next page", "nothing saved yet")

	rows, out, err := list(false)
	require.NoError(t, err)
	assert.Equal(t, PageSize, rows)
	assert.Contains(t, out, "--next")

	// the saved token is per company, project and entity: another list does not see it
	err = ListPage(t.Context(), c, iamCtx, GroupsEntityName, "", true, RowForUser, RowForGroup, nil, &countingPrinter{}, &bytes.Buffer{})
	require.ErrorContains(t, err, "no next page")

	rows, _, err = list(true)
	require.NoError(t, err)
	assert.Equal(t, PageSize, rows)

	rows, out, err = list(true)
	require.NoError(t, err)
	assert.Equal(t, 1, rows)
	assert.NotContains(t, out, "--next")

	_, _, err = list(true)
	require.ErrorContains(t, err, "no next page", "the last page clears the saved token")
}
