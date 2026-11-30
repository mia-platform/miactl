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
	"io"

	"github.com/spf13/cobra"

	"github.com/mia-platform/miactl/internal/client"
	"github.com/mia-platform/miactl/internal/clioptions"
	"github.com/mia-platform/miactl/internal/iam"
	"github.com/mia-platform/miactl/internal/printer"
)

func ListCmd(options *clioptions.CLIOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List the IAM entities of a company",
		Long: `List the users, the groups or the service accounts of a company, with their company roles.
The list of all the IAM entities together is not available with this Console version.`,
		// the flags filtering the list of all the entities are gone: whatever is passed, it is not available
		Args:               cobra.ArbitraryArgs,
		DisableFlagParsing: true,
		RunE: func(*cobra.Command, []string) error {
			return iam.ErrNotAvailable
		},
	}

	cmd.AddCommand(
		listEntity(
			options,
			"users",
			"List all users that have access to the company, directly or via a group",
			iam.UsersEntityName,
		),
		listEntity(
			options,
			"groups",
			"List all groups that have access to the company",
			iam.GroupsEntityName,
		),
		listEntity(
			options,
			"serviceaccounts",
			"List all service accounts that have access to the company",
			iam.ServiceAccountsEntityName,
		),
	)

	return cmd
}

func listEntity(options *clioptions.CLIOptions, commandName, help, entityName string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   commandName,
		Short: help,
		Long:  help,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			restConfig, err := options.ToRESTConfig()
			cobra.CheckErr(err)
			client, err := client.APIClientForConfig(restConfig)
			cobra.CheckErr(err)
			return listEntities(cmd.Context(), client, restConfig.CompanyID, entityName, options.ContinueToken, options.NextPage, options.Printer(), cmd.OutOrStdout())
		},
	}

	options.AddContinueFlag(cmd.Flags())
	cmd.MarkFlagsMutuallyExclusive("continue", "next")
	return cmd
}

func listEntities(ctx context.Context, client *client.APIClient, companyID, entityType, continueToken string, useNext bool, p printer.IPrinter, out io.Writer) error {
	if len(companyID) == 0 {
		return errors.New("missing company id, please set one with the flag or context")
	}

	var headers []string
	switch entityType {
	case iam.UsersEntityName:
		headers = []string{"ID", "Name", "Email", "Roles", "Groups"}
	case iam.GroupsEntityName:
		headers = []string{"ID", "Name", "Roles", "Members"}
	case iam.ServiceAccountsEntityName:
		headers = []string{"ID", "Name", "Roles"}
	}

	rowForPrincipal := iam.RowForUser
	if entityType == iam.ServiceAccountsEntityName {
		rowForPrincipal = iam.RowForServiceAccount
	}

	return iam.ListPage(ctx, client, iam.Context{CompanyID: companyID}, entityType, continueToken, useNext, rowForPrincipal, iam.RowForGroup, headers, p, out)
}
