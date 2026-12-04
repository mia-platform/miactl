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
	"errors"

	"github.com/spf13/cobra"
)

const (
	GroupsEntityName          = "group"
	UsersEntityName           = "user"
	ServiceAccountsEntityName = "serviceaccount"

	// the console bff exposes the rbac-management apis under this prefix
	rbacBasePath        = "/api/rbac"
	principalsPath      = rbacBasePath + "/authz/principals"
	groupsPath          = rbacBasePath + "/authz/groups"
	rolesPath           = rbacBasePath + "/authz/roles"
	serviceAccountsPath = rbacBasePath + "/service-accounts"

	tenantIDKey  = "tenantId"
	projectIDKey = "projectId"
	limitKey     = "limit"
	continueKey  = "continue"

	// PageSize is the number of entities listed in a page, as the Console does
	PageSize = 25
	// the largest page of roles rbac-management serves
	rolesPageSize = 200

	CompanyScope = "/"

	builtInRolePrefix  = "urn:mia-platform-internal:role:console:"
	customRolePrefix   = "urn:mia-platform-rbac:role:console:"
	builtInGroupPrefix = "urn:mia-platform-internal:group:"

	principalTypeUser           = "user"
	principalTypeServiceAccount = "service_account"
)

// ErrNotAvailable is returned by the commands whose operation the centralized user management does not allow
var ErrNotAvailable = errors.New("not available with this Console version")

// NotAvailableCmd returns a command that only reports that its operation is not available anymore
func NotAvailableCmd(use, short string) *cobra.Command {
	return &cobra.Command{
		Use:   use,
		Short: short + " (not available with this Console version)",
		// the flags of the operation are gone: whatever is passed, the command only reports it is not available
		Args:               cobra.ArbitraryArgs,
		DisableFlagParsing: true,
		RunE: func(*cobra.Command, []string) error {
			return ErrNotAvailable
		},
	}
}
