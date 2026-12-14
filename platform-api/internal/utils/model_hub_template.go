/*
 *  Copyright (c) 2026, WSO2 LLC. (http://www.wso2.org) All Rights Reserved.
 *
 *  Licensed under the Apache License, Version 2.0 (the "License");
 *  you may not use this file except in compliance with the License.
 *  You may obtain a copy of the License at
 *
 *  http://www.apache.org/licenses/LICENSE-2.0
 *
 *  Unless required by applicable law or agreed to in writing, software
 *  distributed under the License is distributed on an "AS IS" BASIS,
 *  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 *  See the License for the specific language governing permissions and
 *  limitations under the License.
 *
 */

package utils

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/wso2/api-platform/platform-api/internal/model"
	"gopkg.in/yaml.v3"
)

const (
	// modelHubTemplateMaxBytes bounds a gateway template read from the Model Hub.
	// A template is a few kilobytes; the Hub address is operator-configured.
	modelHubTemplateMaxBytes int64 = 1 << 20 // 1 MiB
	modelHubFetchTimeout           = 10 * time.Second

	gatewayTemplateAPIVersion = "gateway.api-platform.wso2.com/v1"
	gatewayTemplateKind       = "LlmProviderTemplate"
)

// ErrModelHubTemplateNotFound means the Model Hub has no gateway template for
// the requested provider version.
var ErrModelHubTemplateNotFound = errors.New("model hub has no gateway template for this provider version")

// FetchModelHubGatewayTemplate gets a Model Hub provider version's gateway
// template: GET {apiURL}/providers/{provider}/versions/{version}/templates/gateway.
// It is the gateway's LlmProviderTemplate resource as the Hub released it,
// with every field the gateway supports. apiURL comes from config.toml, so the
// request uses the shared client for configured destinations. Errors are
// sterile: no host or address detail.
func FetchModelHubGatewayTemplate(ctx context.Context, apiURL, provider, version string) (string, error) {
	base, err := url.Parse(strings.TrimSpace(apiURL))
	if err != nil || base.Host == "" {
		return "", fmt.Errorf("invalid Model Hub address")
	}
	target := base.JoinPath("providers", provider, "versions", version, "templates", "gateway")

	client, err := NewConfiguredDestinationClient()
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, modelHubFetchTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return "", fmt.Errorf("failed to build Model Hub request")
	}
	req.Header.Set("Accept", "text/yaml, application/yaml")
	req.Header.Set("User-Agent", "wso2-api-platform")

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to reach the Model Hub")
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusNotFound:
		return "", ErrModelHubTemplateNotFound
	case resp.StatusCode != http.StatusOK:
		return "", fmt.Errorf("model hub returned an unexpected status %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, modelHubTemplateMaxBytes+1))
	if err != nil {
		return "", fmt.Errorf("failed to read the Model Hub response")
	}
	if int64(len(data)) > modelHubTemplateMaxBytes {
		return "", fmt.Errorf("model hub gateway template exceeds the maximum size")
	}
	// Fail at import, not at deployment: check that this is a gateway template.
	if _, err := parseGatewayTemplate([]byte(data)); err != nil {
		return "", err
	}
	return string(data), nil
}

// RenameGatewayTemplate gives a Model Hub gateway template the identity of the
// organization's template t: its handle as metadata.name, and its display name,
// group id, version and managedBy in spec. The Hub publishes the template under
// the provider's own name, managed by "wso2"; the gateway would take that for a
// built-in. Every other field is kept as the Hub wrote it.
func RenameGatewayTemplate(content string, t *model.LLMProviderTemplate) ([]byte, error) {
	root, err := parseGatewayTemplate([]byte(content))
	if err != nil {
		return nil, err
	}
	setMappingValue(mappingValue(root, "metadata"), "name", t.ID)
	spec := mappingValue(root, "spec")
	setMappingValue(spec, "displayName", t.Name)
	setMappingValue(spec, "groupId", t.GroupID)
	setMappingValue(spec, "version", t.Version)
	setMappingValue(spec, "managedBy", t.ManagedBy)
	return yaml.Marshal(root)
}

// parseGatewayTemplate returns the template's top-level mapping, after checking
// it is an LlmProviderTemplate resource with metadata and spec mappings.
func parseGatewayTemplate(content []byte) (*yaml.Node, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(content, &doc); err != nil || len(doc.Content) != 1 {
		return nil, fmt.Errorf("model hub gateway template is not valid YAML")
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("model hub gateway template is not a YAML mapping")
	}
	apiVersion, kind := mappingValue(root, "apiVersion"), mappingValue(root, "kind")
	if apiVersion == nil || apiVersion.Value != gatewayTemplateAPIVersion || kind == nil || kind.Value != gatewayTemplateKind {
		return nil, fmt.Errorf("model hub returned a document that is not a gateway LLM provider template")
	}
	for _, key := range []string{"metadata", "spec"} {
		if v := mappingValue(root, key); v == nil || v.Kind != yaml.MappingNode {
			return nil, fmt.Errorf("model hub gateway template has no %s mapping", key)
		}
	}
	return root, nil
}

// mappingValue returns the value node for key in mapping m, or nil.
func mappingValue(m *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

// setMappingValue sets key in mapping m to a string value, adding it when absent.
func setMappingValue(m *yaml.Node, key, value string) {
	if v := mappingValue(m, key); v != nil {
		*v = yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value}
		return
	}
	m.Content = append(m.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key},
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value})
}
