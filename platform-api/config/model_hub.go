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

package config

import (
	"fmt"
	"net/url"
	"strings"
)

// ModelHub configures the Model Hub that LLM provider templates are imported
// from. A template imported from the Hub records the provider version it came
// from; Platform API fetches that version's gateway template from APIURL, so
// the gateway gets the Hub's own copy of it.
//
// APIURL has no default. Left empty, a template that names a Model Hub source
// cannot be created.
type ModelHub struct {
	// APIURL is the Hub's API base URL, e.g. http://localhost:8080/api/v1.
	APIURL string `koanf:"api_url"`
}

// Configured reports whether a Model Hub address is set.
func (c *ModelHub) Configured() bool {
	return strings.TrimSpace(c.APIURL) != ""
}

// validateModelHubConfig accepts an empty section, or an absolute http(s) URL
// with a host and no user info, query or fragment. Plain http is allowed
// because the Hub is usually an in-cluster or local service.
func validateModelHubConfig(c *ModelHub) error {
	raw := strings.TrimSpace(c.APIURL)
	if raw == "" {
		return nil
	}
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("model_hub.api_url is not a valid URL")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("model_hub.api_url must use http or https")
	}
	if u.Host == "" {
		return fmt.Errorf("model_hub.api_url must include a host")
	}
	if u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return fmt.Errorf("model_hub.api_url must not contain user info, a query or a fragment")
	}
	return nil
}
