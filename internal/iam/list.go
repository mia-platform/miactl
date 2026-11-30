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
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/mia-platform/miactl/internal/client"
	"github.com/mia-platform/miactl/internal/printer"
)

// ListPage prints a page of the entities of entityType, then the token listing the next one, if any.
// The token is also saved, and useNext lists the page of the token saved by the previous call.
func ListPage(
	ctx context.Context,
	c *client.APIClient,
	iamCtx Context,
	entityType, continueToken string,
	useNext bool,
	rowForPrincipal func(Principal) []string,
	rowForGroup func(Group) []string,
	headers []string,
	p printer.IPrinter,
	out io.Writer,
) error {
	tokenKey := nextTokenKey(iamCtx, entityType)
	if useNext {
		token, err := loadNextToken(tokenKey)
		if err != nil {
			return fmt.Errorf("reading the saved next page token: %w", err)
		}
		if len(token) == 0 {
			return errors.New("no next page to list, run the command without --next")
		}
		continueToken = token
	}

	rows := make([][]string, 0)
	var next string
	switch entityType {
	case UsersEntityName, ServiceAccountsEntityName:
		page, err := ListPrincipals(ctx, c, iamCtx, entityType, continueToken)
		if err != nil {
			return err
		}
		for _, principal := range page.Items {
			rows = append(rows, rowForPrincipal(principal))
		}
		next = page.Continue
	case GroupsEntityName:
		page, err := ListGroups(ctx, c, iamCtx, continueToken)
		if err != nil {
			return err
		}
		for _, group := range page.Items {
			rows = append(rows, rowForGroup(group))
		}
		next = page.Continue
	default:
		return fmt.Errorf("unknown IAM entity: %q", entityType)
	}

	p.Keys(headers...).BulkRecords(rows...).Print()
	if err := saveNextToken(tokenKey, next); err != nil {
		fmt.Fprintf(out, "\nUnable to save the next page token: %s\n", err)
	}
	if len(next) > 0 {
		fmt.Fprintf(out, "\nMore results available, list them with --next or --continue %s\n", next)
	}
	return nil
}
