/*
 * Copyright (c) 2026, WSO2 LLC. (https://www.wso2.com).
 *
 * WSO2 LLC. licenses this file to you under the Apache License,
 * Version 2.0 (the "License"); you may not use this file except
 * in compliance with the License.
 * You may obtain a copy of the License at
 *
 * http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing,
 * software distributed under the License is distributed on an
 * "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
 * KIND, either express or implied.  See the License for the
 * specific language governing permissions and limitations
 * under the License.
 */

package controlplane

import (
	"archive/zip"
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wso2/api-platform/common/eventhub"
	"github.com/wso2/api-platform/gateway/gateway-controller/pkg/utils"
)

// A provider deployed with its template while the gateway runs publishes the
// template event and the provider event under different ids. The event hub
// drops an event whose id it already holds, so a shared id left the provider
// unrouted until the controller restarted.
func TestLLMProviderDeployedWithTemplate_PublishesDistinctEventIDs(t *testing.T) {
	h := newAccessControlEventsHarness(t)

	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	// Zip order matters: the provider must be the first entry.
	for _, entry := range [][2]string{
		{"a-provider.yaml", `apiVersion: gateway.api-platform.wso2.com/v1
kind: LlmProvider
metadata:
  name: tmpl-provider
spec:
  displayName: Template Provider
  version: v1.0
  template: llama-v1-0
  upstream:
    url: http://example.com/v1
  accessControl:
    mode: allow_all
`},
		{"b-template.yaml", `apiVersion: gateway.api-platform.wso2.com/v1
kind: LlmProviderTemplate
metadata:
  name: llama-v1-0
spec:
  displayName: Llama
`},
	} {
		f, err := w.Create(entry[0])
		require.NoError(t, err)
		_, err = f.Write([]byte(entry[1]))
		require.NoError(t, err)
	}
	require.NoError(t, w.Close())
	body := buf.Bytes()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/zip")
		_, _ = w.Write(body)
	}))
	t.Cleanup(server.Close)
	h.client.apiUtilsService = utils.NewAPIUtilsService(utils.PlatformAPIConfig{
		BaseURL: server.URL + "/api/internal/v1",
		Token:   agentEvtToken,
	}, testHTTPClient(false), h.client.logger)

	h.client.handleLLMProviderDeployedEvent(acEvtEvent(t, "llmprovider.deployed", "providerId", "tmpl-provider-id"))

	ack := h.nextAck(t)
	require.Equal(t, "success", ack.Status, ack.ErrorCode)

	ids := map[eventhub.EventType]string{}
	for _, published := range h.hub.publishedEvents {
		ids[published.event.EventType] = published.event.EventID
	}
	require.Contains(t, ids, eventhub.EventTypeLLMTemplate)
	require.Contains(t, ids, eventhub.EventTypeLLMProvider)
	assert.NotEqual(t, ids[eventhub.EventTypeLLMTemplate], ids[eventhub.EventTypeLLMProvider])
}
