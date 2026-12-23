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

package resources

type JWTTokenRequest struct {
	Code  string `json:"code"`
	State string `json:"state"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refreshToken"`
}

type PublicKey struct {
	Type      string `json:"kty"` //nolint: tagliatelle
	Use       string `json:"use"` //nolint: tagliatelle
	Algorithm string `json:"alg"` //nolint: tagliatelle
	KeyID     string `json:"kid"` //nolint: tagliatelle
	Modulus   string `json:"n"`   //nolint: tagliatelle
	Exponent  string `json:"e"`   //nolint: tagliatelle
}

type IAMRole string

const (
	IAMRoleGuest        = IAMRole("guest")
	IAMRoleReporter     = IAMRole("reporter")
	IAMRoleDeveloper    = IAMRole("developer")
	IAMRoleMaintainer   = IAMRole("maintainer")
	IAMRoleProjectAdmin = IAMRole("project-admin")
	IAMRoleCompanyOwner = IAMRole("company-owner")
)

type DeployProjectRequest struct {
	Environment string `json:"environment"`
	Revision    string `json:"revision"`
	RefType     string `json:"refType"`
	Type        string `json:"deployType"`              //nolint: tagliatelle
	ForceDeploy bool   `json:"forceDeployWhenNoSemver"` //nolint: tagliatelle
}

type CreateJobRequest struct {
	From         string `json:"from"`
	ResourceName string `json:"resourceName"`
}
