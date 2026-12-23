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
		Short: "List the IAM entities of a project",
		Long: `List the users, the groups or the service accounts of the company, with their roles on the project
and its environments. One of --users, --groups or --serviceAccounts is required: the list of all the
IAM entities together is not available with this Console version.`,

		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			restConfig, err := options.ToRESTConfig()
			cobra.CheckErr(err)
			client, err := client.APIClientForConfig(restConfig)
			cobra.CheckErr(err)

			entityType := ""
			switch {
			case options.ShowUsers:
				entityType = iam.UsersEntityName
			case options.ShowGroups:
				entityType = iam.GroupsEntityName
			case options.ShowServiceAccounts:
				entityType = iam.ServiceAccountsEntityName
			}

			return listEntities(cmd.Context(), client, restConfig.CompanyID, restConfig.ProjectID, entityType, options.ContinueToken, options.NextPage, options.Printer(), cmd.OutOrStdout())
		},
	}

	options.AddIAMListFlags(cmd.Flags())
	cmd.MarkFlagsMutuallyExclusive("users", "groups", "serviceAccounts")
	cmd.MarkFlagsMutuallyExclusive("continue", "next")

	return cmd
}

func listEntities(ctx context.Context, client *client.APIClient, companyID, projectID, entityType, continueToken string, useNext bool, p printer.IPrinter, out io.Writer) error {
	if len(entityType) == 0 {
		return iam.ErrNotAvailable
	}

	if len(companyID) == 0 {
		return errors.New("missing company id, please set one with the flag or context")
	}

	if len(projectID) == 0 {
		return errors.New("missing project id, please set one with the flag or context")
	}

	iamCtx := iam.Context{CompanyID: companyID, ProjectID: projectID}
	headers := []string{"ID", "Type", "Name", "Roles", "Environments Roles"}
	return iam.ListPage(ctx, client, iamCtx, entityType, continueToken, useNext, iam.RowForProjectPrincipal(projectID, entityType), iam.RowForProjectGroup(projectID), headers, p, out)
}
