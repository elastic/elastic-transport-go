// Licensed to Elasticsearch B.V. under one or more contributor
// license agreements. See the NOTICE file distributed with
// this work for additional information regarding copyright
// ownership. Elasticsearch B.V. licenses this file to you under
// the Apache License, Version 2.0 (the "License"); you may
// not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.

package elastictransport

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestPerformKeepsEscapedPathWithURLPrefix(t *testing.T) {
	u, err := url.Parse("http://localhost:9200/proxy")
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	client, err := New(Config{URLs: []*url.URL{u}, Transport: &mockTransp{
		RoundTripFunc: func(req *http.Request) (*http.Response, error) {
			paths = append(paths, req.URL.EscapedPath())
			return &http.Response{StatusCode: http.StatusServiceUnavailable, Body: io.NopCloser(strings.NewReader(""))}, nil
		},
	}, MaxRetries: 1})
	if err != nil {
		t.Fatal(err)
	}

	req, err := http.NewRequest(http.MethodGet, "/index/_doc/a%2Fb", nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := client.Perform(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()

	if want := "/proxy/index/_doc/a%2Fb"; len(paths) != 2 || paths[0] != want || paths[1] != want {
		t.Errorf("paths = %q, want %q twice", paths, want)
	}
}
