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

package service

import (
	"strings"
	"testing"

	"github.com/wso2/api-platform/platform-api/internal/model"
	"github.com/wso2/api-platform/platform-api/internal/repository"
)

type stubTemplateRepo struct {
	repository.LLMProviderTemplateRepository
	tpl *model.LLMProviderTemplate
}

func (r stubTemplateRepo) GetByID(handle, _ string) (*model.LLMProviderTemplate, error) {
	if r.tpl != nil && r.tpl.ID == handle {
		return r.tpl, nil
	}
	return nil, nil
}

const providerWithTemplate = `apiVersion: gateway.api-platform.wso2.com/v1
kind: LlmProvider
metadata:
  name: my-llama
spec:
  displayName: my-llama
  version: v1.0
  template: llama-v1-0
`

func TestGetCustomTemplateForLLMProvider(t *testing.T) {
	custom := &model.LLMProviderTemplate{ID: "llama-v1-0", Name: "Llama", ManagedBy: "organization"}
	builtIn := &model.LLMProviderTemplate{ID: "llama-v1-0", Name: "Llama", ManagedBy: "wso2"}

	cases := []struct {
		name     string
		tpl      *model.LLMProviderTemplate
		wantFile bool
	}{
		{"custom template is shipped", custom, true},
		{"built-in template is left out", builtIn, false},
		{"unknown template is left out", nil, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := &GatewayInternalAPIService{}
			svc.SetLLMProviderTemplateRepo(stubTemplateRepo{tpl: tc.tpl})
			got, err := svc.GetCustomTemplateForLLMProvider(providerWithTemplate, "org-1")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			yaml, ok := got["llama-v1-0"]
			if ok != tc.wantFile {
				t.Fatalf("template shipped = %v, want %v", ok, tc.wantFile)
			}
			if ok && !strings.Contains(yaml, "kind: LlmProviderTemplate") {
				t.Errorf("not a template resource:\n%s", yaml)
			}
		})
	}
}

// Only LLM providers bring templates, and a template two providers share is sent once.
func TestGetCustomTemplatesForBatch(t *testing.T) {
	svc := &GatewayInternalAPIService{}
	svc.SetLLMProviderTemplateRepo(stubTemplateRepo{tpl: &model.LLMProviderTemplate{ID: "llama-v1-0", Name: "Llama", ManagedBy: "organization"}})
	got, err := svc.GetCustomTemplatesForBatch(map[string]*model.DeploymentContent{
		"dep-1": {DeploymentID: "dep-1", Type: "LlmProvider", Content: []byte(providerWithTemplate)},
		"dep-2": {DeploymentID: "dep-2", Type: "LlmProvider", Content: []byte(providerWithTemplate)},
		"dep-3": {DeploymentID: "dep-3", Type: "RestApi", Content: []byte(providerWithTemplate)},
	}, "org-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got["llama-v1-0"] == "" {
		t.Errorf("expected only llama-v1-0, got %v", got)
	}
}
