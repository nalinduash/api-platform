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

import "testing"

// No Model Hub is configured by default, and an empty section is valid.
func TestModelHubIsUnconfiguredByDefault(t *testing.T) {
	cfg := defaultConfig()
	if cfg.ModelHub.Configured() {
		t.Fatal("no Model Hub address may be configured by default")
	}
	if err := validateModelHubConfig(&cfg.ModelHub); err != nil {
		t.Fatalf("the empty default was rejected: %v", err)
	}
}

func TestValidateModelHubConfig(t *testing.T) {
	for _, ok := range []string{
		"http://localhost:8080/api/v1",
		"https://model-hub.example.com/api/v1",
		"  http://model-hub:8080  ",
	} {
		c := ModelHub{APIURL: ok}
		if !c.Configured() {
			t.Errorf("%q: not reported as configured", ok)
		}
		if err := validateModelHubConfig(&c); err != nil {
			t.Errorf("%q: rejected: %v", ok, err)
		}
	}

	for name, bad := range map[string]string{
		"not a URL":  "http://%zz",
		"no scheme":  "localhost:8080/api/v1",
		"ftp scheme": "ftp://model-hub/api/v1",
		"no host":    "http:///api/v1",
		"user info":  "http://user:pass@model-hub/api/v1",
		"a query":    "http://model-hub/api/v1?x=1",
		"a fragment": "http://model-hub/api/v1#top",
	} {
		c := ModelHub{APIURL: bad}
		if err := validateModelHubConfig(&c); err == nil {
			t.Errorf("%s: %q was accepted", name, bad)
		}
	}
}
