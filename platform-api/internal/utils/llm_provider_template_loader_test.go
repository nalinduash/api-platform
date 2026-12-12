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
	"os"
	"path/filepath"
	"testing"

	"github.com/wso2/api-platform/platform-api/internal/model"
	"gopkg.in/yaml.v3"
)

// The loader must take groupId from the YAML's spec.groupId, independent of the
// handle (metadata.name).
func TestLoadLLMProviderTemplates_UsesGroupIdFromYAML(t *testing.T) {
	dir := t.TempDir()
	yaml := `apiVersion: gateway.api-platform.wso2.com/v1
kind: LlmProviderTemplate
metadata:
  name: foo-handle
spec:
  groupId: foo-group
  displayName: Foo
`
	if err := os.WriteFile(filepath.Join(dir, "foo.yaml"), []byte(yaml), 0o600); err != nil {
		t.Fatalf("write yaml: %v", err)
	}

	got, err := LoadLLMProviderTemplatesFromDirectory(dir)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("expected 1 template, got %d", len(got))
	}
	if got[0].ID != "foo-handle" {
		t.Errorf("handle: got %q, want foo-handle", got[0].ID)
	}
	if got[0].GroupID != "foo-group" {
		t.Errorf("groupId: got %q, want foo-group (must come from spec.groupId, not the handle)", got[0].GroupID)
	}
}

// When spec.groupId is omitted, the loader falls back to the handle so older
// templates keep working.
func TestLoadLLMProviderTemplates_GroupIdFallsBackToHandle(t *testing.T) {
	dir := t.TempDir()
	yaml := `apiVersion: gateway.api-platform.wso2.com/v1
kind: LlmProviderTemplate
metadata:
  name: bar
spec:
  displayName: Bar
`
	if err := os.WriteFile(filepath.Join(dir, "bar.yaml"), []byte(yaml), 0o600); err != nil {
		t.Fatalf("write yaml: %v", err)
	}

	got, err := LoadLLMProviderTemplatesFromDirectory(dir)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(got) != 1 || got[0].GroupID != "bar" {
		t.Fatalf("expected groupId fallback to handle 'bar', got %+v", got)
	}
}

// The shipped built-in templates must all declare a groupId.
func TestLoadLLMProviderTemplates_BuiltInsHaveGroupId(t *testing.T) {
	dir := filepath.Join("..", "..", "resources", "default-llm-provider-templates")
	got, err := LoadLLMProviderTemplatesFromDirectory(dir)
	if err != nil {
		t.Fatalf("load built-ins: %v", err)
	}
	if len(got) == 0 {
		t.Fatal("expected built-in templates to load")
	}
	for _, tpl := range got {
		if tpl.GroupID == "" {
			t.Errorf("built-in %q has empty groupId", tpl.ID)
		}
	}
}

// A template marshalled for the gateway must keep its handle and token paths.
func TestMarshalLLMProviderTemplateYAML(t *testing.T) {
	in := &model.LLMProviderTemplate{
		ID:           "llama-v1-0",
		GroupID:      "llama",
		Name:         "Llama",
		ManagedBy:    "organization",
		Version:      "v1.0",
		PromptTokens: &model.ExtractionIdentifier{Location: "payload", Identifier: "$.usage.prompt_tokens"},
		ResourceMappings: &model.LLMProviderTemplateResourceMappings{Resources: []model.LLMProviderTemplateResourceMapping{{
			Resource: "/chat/completions",
			LLMProviderTemplateExtractionFields: model.LLMProviderTemplateExtractionFields{
				TotalTokens: &model.ExtractionIdentifier{Location: "payload", Identifier: "$.usage.total_tokens"},
			},
		}}},
	}
	out, err := MarshalLLMProviderTemplateYAML(in)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var doc llmProviderTemplateYAML
	if err := yaml.Unmarshal(out, &doc); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if doc.Kind != "LlmProviderTemplate" || doc.Metadata.Name != "llama-v1-0" || doc.Spec.GroupID != "llama" {
		t.Fatalf("unexpected identity: %+v", doc)
	}
	if doc.Spec.PromptTokens == nil || doc.Spec.PromptTokens.Identifier != "$.usage.prompt_tokens" {
		t.Errorf("promptTokens not kept: %+v", doc.Spec.PromptTokens)
	}
	if r := doc.Spec.ResourceMappings; r == nil || len(r.Resources) != 1 || r.Resources[0].TotalTokens == nil {
		t.Errorf("resource mappings not kept: %+v", r)
	}
}
