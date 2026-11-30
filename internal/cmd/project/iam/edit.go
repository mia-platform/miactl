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
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/mia-platform/miactl/internal/client"
	"github.com/mia-platform/miactl/internal/clioptions"
	"github.com/mia-platform/miactl/internal/iam"
	"github.com/mia-platform/miactl/internal/resources"
)

func EditCmd(options *clioptions.CLIOptions) *cobra.Command {
	validArgs := []string{iam.UsersEntityName, iam.GroupsEntityName, iam.ServiceAccountsEntityName}
	cmd := &cobra.Command{
		Use:       "edit " + "[" + strings.Join(validArgs, "|") + "]",
		Short:     "Edit the role of an IAM entity for a project or one of its environment",
		Long:      "Edit the role of an IAM entity for a project or one of its environment",
		Args:      cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
		ValidArgs: validArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			restConfig, err := options.ToRESTConfig()
			cobra.CheckErr(err)
			client, err := client.APIClientForConfig(restConfig)
			cobra.CheckErr(err)
			role := options.ProjectIAMRole
			if len(options.Environment) > 0 {
				role = options.EnvironmentIAMRole
			}
			changes := roleChanges{
				companyID:       restConfig.CompanyID,
				projectID:       restConfig.ProjectID,
				entityID:        options.EntityID,
				entityType:      args[0],
				environmentName: options.Environment,
				role:            role,
			}
			return editRoleForEntity(cmd.Context(), client, changes)
		},
	}

	options.AddEditCompanyIAMFlags(cmd.Flags())
	cmd.MarkFlagsRequiredTogether("environment-role", "environment")
	cmd.MarkFlagsMutuallyExclusive("environment-role", "project-role")
	cmd.MarkFlagsOneRequired("environment-role", "project-role")

	if err := cmd.RegisterFlagCompletionFunc("project-role", resources.IAMRoleCompletion(true)); err != nil {
		// we panic here because if we reach here, something nasty is happening in flag autocomplete registration
		panic(err)
	}

	if err := cmd.RegisterFlagCompletionFunc("environment-role", resources.IAMEnvironmentRoleCompletion()); err != nil {
		// we panic here because if we reach here, something nasty is happening in flag autocomplete registration
		panic(err)
	}

	return cmd
}

func editRoleForEntity(ctx context.Context, client *client.APIClient, changes roleChanges) error {
	switch {
	case len(changes.environmentName) > 0 && !resources.IsValidEnvironmentRole(resources.IAMRole(changes.role)):
		return fmt.Errorf("invalid role for environment: %s", changes.role)
	case len(changes.environmentName) == 0 && !resources.IsValidIAMRole(resources.IAMRole(changes.role), true):
		return fmt.Errorf("invalid role for project: %s", changes.role)
	}

	return applyRoleChanges(ctx, client, changes)
}
