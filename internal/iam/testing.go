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
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/mia-platform/miactl/internal/client"
)

// FakeRBAC is an in-memory rbac-management of a company, recording the role changes and the service account calls
type FakeRBAC struct {
	Principals []Principal
	Groups     []Group
	Roles      []Role
	// the calls changing something, as "METHOD path body"
	Calls []string
	// when set, every call fails
	Fail bool

	server *httptest.Server
}

// BuiltInRole returns the built-in console role with key, as listed by the FakeRBAC
func BuiltInRole(key string) Role {
	return Role{ID: "role-" + key, Name: builtInRolePrefix + key}
}

func NewFakeRBAC(t *testing.T, companyID string) *FakeRBAC {
	t.Helper()
	fake := &FakeRBAC{}
	for _, key := range roleHierarchy {
		fake.Roles = append(fake.Roles, BuiltInRole(key))
	}
	fake.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if fake.Fail || r.URL.Query().Get(tenantIDKey) != companyID {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"message":"error"}`))
			return
		}
		fake.handle(t, w, r)
	}))
	t.Cleanup(fake.server.Close)
	return fake
}

func (f *FakeRBAC) Client(t *testing.T) *client.APIClient {
	t.Helper()
	c, err := client.APIClientForConfig(&client.Config{Host: f.server.URL})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func (f *FakeRBAC) handle(t *testing.T, w http.ResponseWriter, r *http.Request) {
	t.Helper()
	query := r.URL.Query()
	path := r.URL.Path
	body, _ := io.ReadAll(r.Body)

	if r.Method == http.MethodGet {
		f.handleGet(t, w, path, query)
		return
	}

	switch {
	case r.Method == http.MethodPost && path == serviceAccountsPath+"/register":
		f.Calls = append(f.Calls, r.Method+" "+path+" "+string(body))
		f.Principals = append(f.Principals, Principal{ID: "principal-new", ClientID: "new-client-id"})
		writeJSON(t, w, http.StatusCreated, map[string]string{"client_id": "new-client-id", "client_secret": "secret"})
	case r.Method == http.MethodPost || r.Method == http.MethodDelete:
		f.Calls = append(f.Calls, strings.TrimSpace(r.Method+" "+path+" "+string(body)))
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (f *FakeRBAC) handleGet(t *testing.T, w http.ResponseWriter, path string, query url.Values) {
	t.Helper()
	switch {
	case path == principalsPath:
		items := slices.DeleteFunc(slices.Clone(f.Principals), func(p Principal) bool {
			isServiceAccount := len(p.ClientID) > 0
			return isServiceAccount != (query.Get("type") == principalTypeServiceAccount) ||
				(query.Has("clientId") && p.ClientID != query.Get("clientId"))
		})
		writePage(t, w, items, query)
	case strings.HasPrefix(path, principalsPath+"/"):
		id := strings.TrimPrefix(path, principalsPath+"/")
		index := slices.IndexFunc(f.Principals, func(p Principal) bool { return p.ID == id })
		writeItem(t, w, f.Principals, index)
	case path == groupsPath:
		writePage(t, w, f.Groups, query)
	case strings.HasPrefix(path, groupsPath+"/"):
		id := strings.TrimPrefix(path, groupsPath+"/")
		index := slices.IndexFunc(f.Groups, func(g Group) bool { return g.ID == id })
		writeItem(t, w, f.Groups, index)
	case path == rolesPath:
		writePage(t, w, f.Roles, query)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

// writePage pages the items by limit, the continue token being the offset of the next page
func writePage[T any](t *testing.T, w http.ResponseWriter, items []T, query url.Values) {
	t.Helper()
	offset, _ := strconv.Atoi(firstOf(query["continue"]))
	limit, err := strconv.Atoi(firstOf(query["limit"]))
	if err != nil || limit <= 0 {
		limit = len(items)
	}
	offset = min(offset, len(items))
	end := min(offset+limit, len(items))
	page := Page[T]{Items: items[offset:end]}
	if end < len(items) {
		page.Continue = strconv.Itoa(end)
	}
	writeJSON(t, w, http.StatusOK, page)
}

func writeItem[T any](t *testing.T, w http.ResponseWriter, items []T, index int) {
	t.Helper()
	if index < 0 {
		writeJSON(t, w, http.StatusNotFound, map[string]string{"message": "not found"})
		return
	}
	writeJSON(t, w, http.StatusOK, items[index])
}

func writeJSON(t *testing.T, w http.ResponseWriter, status int, data any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		t.Fatal(err)
	}
}

func firstOf(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return values[0]
}
