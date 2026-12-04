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

package jwt

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/mia-platform/miactl/internal/client"
	"github.com/mia-platform/miactl/internal/clioptions"
	"github.com/mia-platform/miactl/internal/iam"
	"github.com/mia-platform/miactl/internal/resources"
)

const (
	rsaKeyBytes     = 4096
	defaultJSONType = "service_account"
	defaultKeyID    = "miactl"
)

func ServiceAccountCmd(options *clioptions.CLIOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "jwt SERVICEACCOUNT [flags]",
		Short: "Create a new jwt authentication service account",
		Long: `Create a new jwt authentication service account in the provided company.

You can create a service account with the same or lower role than the role that
the current authentication has. The role company-owner can be used only when the
service account is created on the company.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			serviceAccountName := args[0]
			restConfig, err := options.ToRESTConfig()
			cobra.CheckErr(err)
			client, err := client.APIClientForConfig(restConfig)
			cobra.CheckErr(err)
			credentials, err := createJWTServiceAccount(cmd.Context(), client, serviceAccountName, restConfig.CompanyID, resources.IAMRole(options.IAMRole))
			// the private key exists only here: the credentials are saved even if the role could not be assigned
			if credentials != nil {
				if saveErr := saveCredentialsIfNeeded(credentials, options.OutputPath, cmd.OutOrStdout()); saveErr != nil {
					return errors.Join(err, saveErr)
				}
			}
			return err
		},
	}

	// add cmd flags
	options.AddJWTServiceAccountFlags(cmd.Flags())
	err := cmd.RegisterFlagCompletionFunc("role", resources.IAMRoleCompletion(false))

	if err != nil {
		// we panic here because if we reach here, something nasty is happenign in flag autocomplete registration
		panic(err)
	}

	err = cmd.MarkFlagDirname("output")
	if err != nil {
		// we panic here because if we reach here, something nasty is happenign in flag autocomplete registration
		panic(err)
	}

	return cmd
}

func createJWTServiceAccount(ctx context.Context, client *client.APIClient, name, companyID string, role resources.IAMRole) (*resources.JWTServiceAccountJSON, error) {
	if !resources.IsValidIAMRole(role, false) {
		return nil, fmt.Errorf("invalid service account role %s", role)
	}

	if len(companyID) == 0 {
		return nil, errors.New("company id is required, please set it via flag or context")
	}

	key, err := generateRSAKey()
	if err != nil {
		return nil, err
	}

	jwks := map[string][]*resources.PublicKey{"keys": {publicKeyFromKey(key)}}
	clientID, err := iam.RegisterServiceAccount(ctx, client, companyID, name, jwks)
	if err != nil {
		return nil, err
	}

	pkcs8, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return nil, err
	}

	pemData := pem.EncodeToMemory(
		&pem.Block{
			Type:  "PRIVATE KEY",
			Bytes: pkcs8,
		},
	)

	credentials := &resources.JWTServiceAccountJSON{
		Type:           defaultJSONType,
		KeyID:          defaultKeyID,
		PrivateKeyData: base64.StdEncoding.EncodeToString(pemData),
		ClientID:       clientID,
	}

	if err := iam.EditRole(ctx, client, iam.Context{CompanyID: companyID}, iam.ServiceAccountsEntityName, clientID, iam.CompanyScope, string(role)); err != nil {
		return credentials, fmt.Errorf("service account %s created, but its role could not be assigned: %w", clientID, err)
	}
	return credentials, nil
}

func saveCredentialsIfNeeded(credentials *resources.JWTServiceAccountJSON, outputPath string, stdout io.Writer) error {
	var encoder *json.Encoder
	var fileDest *os.File
	if len(outputPath) > 0 {
		var err error
		fileDest, err = os.OpenFile(outputPath, os.O_CREATE|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		fmt.Fprintf(stdout, "Service account created, credentials saved in %s\n", outputPath)
		encoder = json.NewEncoder(fileDest)
	} else {
		fmt.Fprintln(stdout, "Service account created, save the following json for later uses:")
		encoder = json.NewEncoder(stdout)
	}

	defer func() {
		if fileDest != nil {
			fileDest.Close()
		}
	}()

	encoder.SetIndent("", "	")
	return encoder.Encode(credentials)
}

func generateRSAKey() (*rsa.PrivateKey, error) {
	return rsa.GenerateKey(rand.Reader, rsaKeyBytes)
}

func publicKeyFromKey(key *rsa.PrivateKey) *resources.PublicKey {
	encoder := base64.RawURLEncoding
	modulus, exponent := rsaPublicKeyToBytes(&key.PublicKey)
	return &resources.PublicKey{
		Use:       "sig",
		Type:      "RSA",
		Algorithm: "RS256",
		KeyID:     defaultKeyID,
		Modulus:   encoder.EncodeToString(modulus),
		Exponent:  encoder.EncodeToString(exponent),
	}
}

func rsaPublicKeyToBytes(key *rsa.PublicKey) ([]byte, []byte) {
	modulus := key.N.Bytes()

	// convert exponent in 8 byte and then truncate until the first byte set to 1
	exponentData := make([]byte, 8)
	//nolint:gosec
	binary.BigEndian.PutUint64(exponentData, uint64(key.E)) // avoid warning for casting int in uint64
	i := 0
	var emptyByte byte = 0x0
	for ; i < len(exponentData); i++ {
		if exponentData[i] != emptyByte {
			break
		}
	}
	return modulus, exponentData[i:]
}
