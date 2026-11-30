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
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/mia-platform/miactl/internal/cliconfig"
)

const nextTokensFileName = "iam-next-tokens.json" //nolint: gosec // a file name, not a credential

// the next page tokens of the last lists are saved in the cache folder, by company, project and entity type
func nextTokensFilePath() string {
	return filepath.Join(cliconfig.CacheFolderPath(), nextTokensFileName)
}

func nextTokenKey(iamCtx Context, entityType string) string {
	return iamCtx.CompanyID + "/" + iamCtx.ProjectID + "/" + entityType
}

func readNextTokens() (map[string]string, error) {
	tokens := make(map[string]string)
	data, err := os.ReadFile(nextTokensFilePath())
	if errors.Is(err, fs.ErrNotExist) {
		return tokens, nil
	}
	if err != nil {
		return nil, err
	}
	return tokens, json.Unmarshal(data, &tokens)
}

func loadNextToken(key string) (string, error) {
	tokens, err := readNextTokens()
	if err != nil {
		return "", err
	}
	return tokens[key], nil
}

// saveNextToken saves the token of the next page, or removes the saved one when token is empty
func saveNextToken(key, token string) error {
	tokens, err := readNextTokens()
	if err != nil {
		// a broken file is overwritten
		tokens = make(map[string]string)
	}
	if len(token) > 0 {
		tokens[key] = token
	} else {
		delete(tokens, key)
	}

	data, err := json.Marshal(tokens)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(nextTokensFilePath()), 0o700); err != nil {
		return err
	}
	return os.WriteFile(nextTokensFilePath(), data, 0o600)
}
