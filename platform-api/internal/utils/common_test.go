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
	"archive/zip"
	"bytes"
	"testing"
)

// The provider must be the first file: older gateways read only the first YAML.
func TestCreateLLMProviderYamlZip_ProviderBeforeTemplate(t *testing.T) {
	data, err := CreateLLMProviderYamlZip(
		map[string]string{"p1": "kind: LlmProvider"},
		map[string]string{"llama-v1-0": "kind: LlmProviderTemplate"},
	)
	if err != nil {
		t.Fatalf("create zip: %v", err)
	}
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("read zip: %v", err)
	}
	if len(r.File) != 2 {
		t.Fatalf("expected 2 files, got %d", len(r.File))
	}
	if r.File[0].Name != "llm-provider-p1.yaml" || r.File[1].Name != "llm-provider-template-llama-v1-0.yaml" {
		t.Errorf("unexpected order: %s, %s", r.File[0].Name, r.File[1].Name)
	}
}
