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
	"slices"
	"strings"
	"testing"
	"time"
)

func TestPerformDoesNotBackOffAfterLastAttempt(t *testing.T) {
	u, err := url.Parse("http://localhost:9200")
	if err != nil {
		t.Fatal(err)
	}
	var backoffs []int
	client, err := New(Config{
		URLs: []*url.URL{u},
		Transport: &mockTransp{RoundTripFunc: func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusServiceUnavailable, Body: io.NopCloser(strings.NewReader(""))}, nil
		}},
		MaxRetries: 2,
		RetryBackoff: func(attempt int) time.Duration {
			backoffs = append(backoffs, attempt)
			return time.Millisecond
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	req, err := http.NewRequest(http.MethodGet, "/", nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := client.Perform(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()

	if want := []int{1, 2}; !slices.Equal(backoffs, want) {
		t.Errorf("backoff called for attempts %v, want %v", backoffs, want)
	}
}
