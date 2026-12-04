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

	"github.com/mia-platform/miactl/internal/client"
	"github.com/mia-platform/miactl/internal/iam"
)

type roleChanges struct {
	companyID       string
	projectID       string
	entityID        string
	entityType      string
	environmentName string
	// the new role, or empty to remove it
	role string
}

// applyRoleChanges replaces the role of the entity on the project, or on its environment if any
func applyRoleChanges(ctx context.Context, client *client.APIClient, changes roleChanges) error {
	if len(changes.companyID) == 0 {
		return errors.New("missing company id, please set one with the flag or context")
	}

	if len(changes.projectID) == 0 {
		return errors.New("missing project id, please set one with the flag or context")
	}

	if len(changes.entityID) == 0 {
		return errors.New("missing entity id, please set one with the flag")
	}

	scope := iam.ProjectScope(changes.projectID)
	if len(changes.environmentName) > 0 {
		scope = iam.EnvironmentScope(changes.projectID, changes.environmentName)
	}

	iamCtx := iam.Context{CompanyID: changes.companyID, ProjectID: changes.projectID}
	if err := iam.EditRole(ctx, client, iamCtx, changes.entityType, changes.entityID, scope, changes.role); err != nil {
		return err
	}

	fmt.Printf("%s %s role successfully updated\n", changes.entityType, changes.entityID)
	return nil
}
