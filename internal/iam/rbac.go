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
	"strconv"
	"strings"

	"github.com/mia-platform/miactl/internal/client"
	"github.com/mia-platform/miactl/internal/resources"
)

type Role struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Title string `json:"title,omitempty"`
}

type RoleAssignment struct {
	ID              string   `json:"id"`
	Role            Role     `json:"role"`
	AppliedToScopes []string `json:"appliedToScopes,omitempty"`
	// set when the role comes from a group of the principal
	GroupID string `json:"groupId,omitempty"`
}

type GroupRef struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Title string `json:"title,omitempty"`
}

type Principal struct {
	ID                string           `json:"id"`
	Subject           string           `json:"subject,omitempty"`
	Name              string           `json:"name,omitempty"`
	PreferredUsername string           `json:"preferredUsername,omitempty"`
	Email             string           `json:"email,omitempty"`
	ClientID          string           `json:"clientId,omitempty"`
	ClientName        string           `json:"clientName,omitempty"`
	Roles             []RoleAssignment `json:"roles,omitempty"`
	Groups            []GroupRef       `json:"groups,omitempty"`
}

type Group struct {
	ID           string           `json:"id"`
	Name         string           `json:"name"`
	Title        string           `json:"title,omitempty"`
	MembersCount int              `json:"membersCount,omitempty"`
	Roles        []RoleAssignment `json:"roles,omitempty"`
}

type Page[T any] struct {
	Items    []T    `json:"items"`
	Continue string `json:"continue,omitempty"`
}

type registeredServiceAccount struct {
	ClientID string `json:"client_id"` //nolint: tagliatelle
}

// Context is the company, and the project if any, rbac-management resolves its acl context from
type Context struct {
	CompanyID string
	ProjectID string
}

func (c Context) params(request *client.Request) *client.Request {
	request.SetParam(tenantIDKey, c.CompanyID)
	if len(c.ProjectID) > 0 {
		request.SetParam(projectIDKey, c.ProjectID)
	}
	return request
}

func do(ctx context.Context, request *client.Request, out any) error {
	resp, err := request.Do(ctx)
	if err != nil {
		return fmt.Errorf("error executing request: %w", err)
	}
	if err := resp.Error(); err != nil {
		return err
	}
	if out == nil {
		return nil
	}
	return resp.ParseResponse(out)
}

func pageParams(request *client.Request, limit int, continueToken string) *client.Request {
	request.SetParam(limitKey, strconv.Itoa(limit))
	if len(continueToken) > 0 {
		request.SetParam(continueKey, continueToken)
	}
	return request
}

func GetPrincipal(ctx context.Context, c *client.APIClient, iamCtx Context, principalID string) (*Principal, error) {
	principal := new(Principal)
	request := iamCtx.params(c.Get().APIPath(principalsPath + "/" + principalID))
	return principal, do(ctx, request, principal)
}

// ListPrincipals returns a page of the users or of the service accounts, each with its roles and groups
func ListPrincipals(ctx context.Context, c *client.APIClient, iamCtx Context, entityType, continueToken string) (*Page[Principal], error) {
	principalType := principalTypeUser
	if entityType == ServiceAccountsEntityName {
		principalType = principalTypeServiceAccount
	}

	page := new(Page[Principal])
	request := pageParams(iamCtx.params(c.Get().APIPath(principalsPath)), PageSize, continueToken).
		SetParam("type", principalType)
	if err := do(ctx, request, page); err != nil {
		return nil, err
	}

	for i, principal := range page.Items {
		details, err := GetPrincipal(ctx, c, iamCtx, principal.ID)
		if err != nil {
			// as the Console, a principal whose details fail to load is still listed, without roles and groups
			continue
		}
		// the list fields the details may lack are kept
		details.ClientID = firstNonEmpty(details.ClientID, principal.ClientID)
		details.ClientName = firstNonEmpty(details.ClientName, principal.ClientName)
		page.Items[i] = *details
	}
	return page, nil
}

// FindServiceAccountPrincipal returns the principal, with its roles, of the service account with clientID
func FindServiceAccountPrincipal(ctx context.Context, c *client.APIClient, iamCtx Context, clientID string) (*Principal, error) {
	page := new(Page[Principal])
	request := pageParams(iamCtx.params(c.Get().APIPath(principalsPath)), 1, "").
		SetParam("type", principalTypeServiceAccount).
		SetParam("clientId", clientID)
	if err := do(ctx, request, page); err != nil {
		return nil, err
	}
	if len(page.Items) == 0 {
		return nil, fmt.Errorf("service account %s not found", clientID)
	}

	principal, err := GetPrincipal(ctx, c, iamCtx, page.Items[0].ID)
	if err != nil {
		return nil, err
	}
	principal.ClientID = firstNonEmpty(principal.ClientID, page.Items[0].ClientID, clientID)
	return principal, nil
}

func GetGroup(ctx context.Context, c *client.APIClient, iamCtx Context, groupID string) (*Group, error) {
	group := new(Group)
	request := iamCtx.params(c.Get().APIPath(groupsPath + "/" + groupID))
	return group, do(ctx, request, group)
}

// ListGroups returns a page of the groups, each with its roles
func ListGroups(ctx context.Context, c *client.APIClient, iamCtx Context, continueToken string) (*Page[Group], error) {
	page := new(Page[Group])
	request := pageParams(iamCtx.params(c.Get().APIPath(groupsPath)), PageSize, continueToken)
	if err := do(ctx, request, page); err != nil {
		return nil, err
	}

	for i, group := range page.Items {
		details, err := GetGroup(ctx, c, iamCtx, group.ID)
		if err != nil {
			return nil, err
		}
		page.Items[i] = *details
	}
	return page, nil
}

// RoleID returns the rbac-management id of the built-in console role with roleKey, e.g. developer
func RoleID(ctx context.Context, c *client.APIClient, iamCtx Context, roleKey string) (string, error) {
	continueToken := ""
	for {
		page := new(Page[Role])
		request := pageParams(iamCtx.params(c.Get().APIPath(rolesPath)), rolesPageSize, continueToken)
		if err := do(ctx, request, page); err != nil {
			return "", err
		}
		for _, role := range page.Items {
			if role.Name == builtInRolePrefix+roleKey {
				return role.ID, nil
			}
		}
		if len(page.Continue) == 0 {
			return "", fmt.Errorf("role %s not found", roleKey)
		}
		continueToken = page.Continue
	}
}

func assignRole(ctx context.Context, c *client.APIClient, iamCtx Context, entityPath, roleID string, scopes []string) error {
	body, err := resources.EncodeResourceToJSON(map[string]any{"id": roleID, "appliedToScopes": scopes})
	if err != nil {
		return err
	}
	return do(ctx, iamCtx.params(c.Post().APIPath(entityPath+"/assign").Body(body)), nil)
}

func unassignRole(ctx context.Context, c *client.APIClient, iamCtx Context, entityPath, assignmentID string) error {
	body, err := resources.EncodeResourceToJSON(map[string]string{"id": assignmentID})
	if err != nil {
		return err
	}
	return do(ctx, iamCtx.params(c.Post().APIPath(entityPath+"/unassign").Body(body)), nil)
}

// RegisterServiceAccount registers a private_key_jwt service account authenticating with jwks, and returns its client id
func RegisterServiceAccount(ctx context.Context, c *client.APIClient, companyID, name string, jwks any) (string, error) {
	body, err := resources.EncodeResourceToJSON(map[string]any{"client_name": name, "jwks": jwks})
	if err != nil {
		return "", err
	}

	created := new(registeredServiceAccount)
	request := Context{CompanyID: companyID}.params(c.Post().APIPath(serviceAccountsPath + "/register").Body(body))
	if err := do(ctx, request, created); err != nil {
		return "", err
	}
	return created.ClientID, nil
}

func DeleteServiceAccount(ctx context.Context, c *client.APIClient, companyID, clientID string) error {
	request := Context{CompanyID: companyID}.params(c.Delete().APIPath(serviceAccountsPath + "/" + clientID))
	return do(ctx, request, nil)
}

func isBuiltInGroup(name string) bool {
	return strings.HasPrefix(name, builtInGroupPrefix)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if len(value) > 0 {
			return value
		}
	}
	return ""
}
