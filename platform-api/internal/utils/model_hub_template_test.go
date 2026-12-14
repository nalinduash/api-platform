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
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/wso2/api-platform/platform-api/internal/model"
	"gopkg.in/yaml.v3"
)

// hubGatewayTemplate is a Model Hub gateway template as the Hub serves it:
// named after the provider, managed by wso2, with fields Platform API's own
// template record does not keep (fallbacks, cached tokens, provider fields).
const hubGatewayTemplate = `apiVersion: gateway.api-platform.wso2.com/v1
kind: LlmProviderTemplate
metadata:
  name: llamacpp
spec:
  displayName: LLaMA CPP
  groupId: wso2-llamacpp
  managedBy: wso2
  version: v1.0
  promptTokens:
    location: payload
    identifier: $.usage.prompt_tokens
    fallbackIdentifiers:
      - $.timings.prompt_n
  cachedTokens:
    location: payload
    identifier: $.usage.prompt_tokens_details.cached_tokens
  providerFields:
    speed:
      location: payload
      identifier: $.speed
`

func modelHubServer(t *testing.T, status int, body string) (*httptest.Server, *string) {
	t.Helper()
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv, &gotPath
}

func TestFetchModelHubGatewayTemplate(t *testing.T) {
	srv, gotPath := modelHubServer(t, http.StatusOK, hubGatewayTemplate)

	got, err := FetchModelHubGatewayTemplate(context.Background(), srv.URL+"/api/v1/", "llamacpp", "1.0")
	if err != nil {
		t.Fatalf("fetch failed: %v", err)
	}
	if want := "/api/v1/providers/llamacpp/versions/1.0/templates/gateway"; *gotPath != want {
		t.Errorf("requested %q, want %q", *gotPath, want)
	}
	if got != hubGatewayTemplate {
		t.Errorf("the template was changed on fetch:\n%s", got)
	}
}

func TestFetchModelHubGatewayTemplateNotFound(t *testing.T) {
	srv, _ := modelHubServer(t, http.StatusNotFound, `{"error":"not found"}`)

	_, err := FetchModelHubGatewayTemplate(context.Background(), srv.URL, "llamacpp", "9.9")
	if !errors.Is(err, ErrModelHubTemplateNotFound) {
		t.Fatalf("got %v, want ErrModelHubTemplateNotFound", err)
	}
}

func TestFetchModelHubGatewayTemplateRejects(t *testing.T) {
	for name, tc := range map[string]struct {
		status int
		body   string
	}{
		"server error":       {http.StatusInternalServerError, "boom"},
		"not YAML":           {http.StatusOK, "{{{"},
		"a list":             {http.StatusOK, "- a\n- b\n"},
		"another kind":       {http.StatusOK, strings.Replace(hubGatewayTemplate, "kind: LlmProviderTemplate", "kind: LlmProvider", 1)},
		"another apiVersion": {http.StatusOK, strings.Replace(hubGatewayTemplate, "gateway.api-platform.wso2.com/v1", "example.com/v9", 1)},
		"no spec":            {http.StatusOK, "apiVersion: gateway.api-platform.wso2.com/v1\nkind: LlmProviderTemplate\nmetadata:\n  name: x\n"},
		"too large":          {http.StatusOK, hubGatewayTemplate + "# " + strings.Repeat("x", int(modelHubTemplateMaxBytes)) + "\n"},
	} {
		srv, _ := modelHubServer(t, tc.status, tc.body)
		if _, err := FetchModelHubGatewayTemplate(context.Background(), srv.URL, "llamacpp", "1.0"); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}

	if _, err := FetchModelHubGatewayTemplate(context.Background(), "not a url", "llamacpp", "1.0"); err == nil {
		t.Error("an address without a host was accepted")
	}
}

func TestRenameGatewayTemplate(t *testing.T) {
	tpl := &model.LLMProviderTemplate{
		ID:        "llama-cpp-v1.0",
		GroupID:   "llama-cpp",
		Name:      "LLaMA CPP",
		Version:   "v1.0",
		ManagedBy: "model-hub",
	}
	out, err := RenameGatewayTemplate(hubGatewayTemplate, tpl)
	if err != nil {
		t.Fatalf("rename failed: %v", err)
	}

	var doc map[string]any
	if err := yaml.Unmarshal(out, &doc); err != nil {
		t.Fatalf("output is not YAML: %v", err)
	}
	if name := doc["metadata"].(map[string]any)["name"]; name != "llama-cpp-v1.0" {
		t.Errorf("metadata.name = %v, want the template's handle", name)
	}
	spec := doc["spec"].(map[string]any)
	for key, want := range map[string]string{
		"displayName": "LLaMA CPP",
		"groupId":     "llama-cpp",
		"version":     "v1.0",
		"managedBy":   "model-hub",
	} {
		if spec[key] != want {
			t.Errorf("spec.%s = %v, want %q", key, spec[key], want)
		}
	}
	// Everything else is kept as the Hub wrote it.
	if _, ok := spec["cachedTokens"]; !ok {
		t.Error("spec.cachedTokens was dropped")
	}
	if _, ok := spec["providerFields"].(map[string]any)["speed"]; !ok {
		t.Error("spec.providerFields.speed was dropped")
	}
	prompt := spec["promptTokens"].(map[string]any)
	if fb, _ := prompt["fallbackIdentifiers"].([]any); len(fb) != 1 || fb[0] != "$.timings.prompt_n" {
		t.Errorf("spec.promptTokens.fallbackIdentifiers = %v", prompt["fallbackIdentifiers"])
	}
}

// A key the Hub left out is added, not skipped.
func TestRenameGatewayTemplateAddsMissingKeys(t *testing.T) {
	content := "apiVersion: gateway.api-platform.wso2.com/v1\nkind: LlmProviderTemplate\nmetadata: {}\nspec:\n  displayName: X\n"
	out, err := RenameGatewayTemplate(content, &model.LLMProviderTemplate{
		ID: "x-v1.0", GroupID: "x", Name: "X", Version: "v1.0", ManagedBy: "model-hub",
	})
	if err != nil {
		t.Fatalf("rename failed: %v", err)
	}
	for _, want := range []string{"name: x-v1.0", "groupId: x", "version: v1.0", "managedBy: model-hub"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
}
