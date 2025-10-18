/*
Copyright 2025 Kubotal

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package proto

import (
	"io"
)

type KubeconfigConfig struct {
	Description string `yaml:"description" json:"description"`
	Cluster     struct {
		ApiServerURL       string `yaml:"apiServerURL" json:"apiServerURL"`
		RootCaData         string `yaml:"rootCaData" json:"rootCaData"`
		InsecureSkipVerify bool   `yaml:"insecureSkipVerify" json:"insecureSkipVerify"`
	} `yaml:"cluster" json:"cluster"`
	Context struct {
		Name      string `yaml:"name" json:"name"`           // Cluster will be named <context>-cluster and user <context>-user
		Namespace string `yaml:"namespace" json:"namespace"` // Optional: Set default namespace for the user
	} `yaml:"context" json:"context"`
	Oidc struct {
		IssuerURL          string `yaml:"issuerURL" json:"issuerURL"`
		IssuerCaData       string `yaml:"issuerCaData" json:"issuerCaData"`
		IssuerCaSecretName string `yaml:"issuerCaSecretName" json:"issuerCaSecretName"` // Will be used to fulfill IssuerCaData if not set
		IssuerCaName       string `yaml:"issuerCaName" json:"issuerCaName"`             // Will be used to fulfill IssuerCaData if not set
		InsecureSkipVerify bool   `yaml:"insecureSkipVerify" json:"insecureSkipVerify"`
		ClientId           string `yaml:"clientId" json:"clientId"`
		ClientSecret       string `yaml:"clientSecret,omitempty" json:"clientSecret,omitempty"`
	} `yaml:"oidc" json:"oidc"`
}

type KubeconfigResponse struct {
	KubeconfigConfig
}

// -----------------------------------------------------

var _ ResponsePayload = &KubeconfigResponse{}

func (k *KubeconfigResponse) FromJson(r io.Reader) error {
	return fromJson(r, k)
}
