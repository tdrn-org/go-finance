/*
 * Copyright (c) 2026-2027 Holger de Carne
 * SPDX-License-Identifier: Apache-2.0
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package finance_test

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tdrn-org/go-finance"
	"github.com/tdrn-org/go-finance/alphavantage"
	"github.com/tdrn-org/go-finance/consorsbank"
	"github.com/tdrn-org/go-finance/demo"
	"github.com/tdrn-org/go-finance/frankfurter"
	"github.com/tdrn-org/go-finance/twelvedata"

	"gopkg.in/dnaeon/go-vcr.v4/pkg/cassette"
	"gopkg.in/dnaeon/go-vcr.v4/pkg/recorder"
)

var testMICs []string = []string{"XNYS", "XNGS", "XFRA", "XGAT"}

func TestDemoProvider(t *testing.T) {
	api := newDemoAPI(t)

	providerName := api.ProviderName()
	require.Equal(t, "demo", providerName)
}

func newDemoAPI(t *testing.T) *demo.API {
	config := &demo.StaticConfig{
		Enabled: true,
	}
	api, err := demo.NewAPI(config)
	require.NoError(t, err)
	return api
}

func TestAlphaVantageProvider(t *testing.T) {
	api := newAlphaVantageAPI(t)

	providerName := api.ProviderName()
	require.Equal(t, "alphavantage", providerName)
}

func newAlphaVantageAPI(t *testing.T) *alphavantage.API {
	// Enable HTTP recording
	maskedAPIKey := "<masked>"
	maskAPIKey := func(url *url.URL) *url.URL {
		values := url.Query()
		if values.Get("apikey") != "" {
			values.Set("apikey", maskedAPIKey)
		}
		url.RawQuery = values.Encode()
		return url
	}
	maskAPIKeyQuery := func(i *cassette.Interaction) error {
		url, err := url.Parse(i.Request.URL)
		if err != nil {
			return err
		}
		url = maskAPIKey(url)
		i.Request.URL = maskAPIKey(url).String()
		i.Request.Form = url.Query()
		return nil
	}
	normalizedAPIKeyMatcher := func(r *http.Request, i cassette.Request) bool {
		r.URL = maskAPIKey(r.URL)
		return cassette.DefaultMatcher(r, i)
	}
	vcr := newHTTPRecorder(t, "alphavantage", recorder.WithHook(maskAPIKeyQuery, recorder.AfterCaptureHook), recorder.WithMatcher(normalizedAPIKeyMatcher))

	// Setup API key
	apiKey := os.Getenv("ALPHAVANTAGE_API_KEY")
	if !vcr.IsRecording() {
		apiKey = maskedAPIKey
	}

	// Create API
	config := &alphavantage.StaticConfig{
		BaseURL:    alphavantage.DefaultBaseURL,
		APIKey:     apiKey,
		HttpClient: vcr.GetDefaultClient(),
	}
	if config.APIKey == "" {
		t.Skip("No Alpha Vantage API key set; skipping tests")
	}
	api, err := alphavantage.NewAPI(config)
	require.NoError(t, err)
	return api
}

func TestConsorsbankProvider(t *testing.T) {
	api := newConsorsbankAPI(t)

	providerName := api.ProviderName()
	require.Equal(t, "consorsbank", providerName)
}

func newConsorsbankAPI(t *testing.T) *consorsbank.API {
	address := os.Getenv("CONSORSBANK_ADDRESS")
	root := os.Getenv("CONSORSBANK_ROOT")
	if root == "" {
		t.Skip("No Consorsbank root cert set; skipping now")
	}
	tlsConfig, err := consorsbank.TLSCAFromFile(root)
	require.NoError(t, err)
	config := &consorsbank.StaticConfig{
		Address:          address,
		TLSConfig:        tlsConfig,
		Secret:           os.Getenv("CONSORSBANK_SECRET"),
		IncludeExchanges: []string{"TRG"},
	}
	if config.Secret == "" {
		t.Skip("No Consorsbank secret set; skipping now")
	}
	api, err := consorsbank.NewAPI(config)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, api.Shutdown(context.Background()))
		require.NoError(t, api.Close())
	})
	return api
}

func TestFrankfurterProvider(t *testing.T) {
	api := newFrankfurterAPI(t)

	providerName := api.ProviderName()
	require.Equal(t, "frankfurter", providerName)
}

func newFrankfurterAPI(t *testing.T) *frankfurter.API {
	// Enable HTTP recording
	vcr := newHTTPRecorder(t, "frankfurter")

	// Create API
	config := &frankfurter.StaticConfig{
		BaseURL:    frankfurter.DefaultBaseURL,
		HttpClient: vcr.GetDefaultClient(),
	}
	api, err := frankfurter.NewAPI(config)
	require.NoError(t, err)
	return api
}

func TestTwelveDataProvider(t *testing.T) {
	api := newTwelveDataAPI(t)

	providerName := api.ProviderName()
	require.Equal(t, "twelvedata", providerName)
}

func newTwelveDataAPI(t *testing.T) *twelvedata.API {
	// Enable HTTP recording
	maskedAPIKey := "<masked>"
	maskAuthorizationHeader := func(i *cassette.Interaction) error {
		i.Request.Headers["Authorization"] = []string{"apikey " + maskedAPIKey}
		return nil
	}
	normalizeStartEndDate := func(url *url.URL) *url.URL {
		values := url.Query()
		if values.Get("start_date") != "" {
			values.Set("start_date", "2026-10-01")
		}
		if values.Get("end_date") != "" {
			values.Set("end_date", "2026-10-31")
		}
		url.RawQuery = values.Encode()
		return url
	}
	normalizedStartEndDateMatcher := func(r *http.Request, i cassette.Request) bool {
		r.URL = normalizeStartEndDate(r.URL)
		return cassette.DefaultMatcher(r, i)
	}
	vcr := newHTTPRecorder(t, "twelvedata", recorder.WithHook(maskAuthorizationHeader, recorder.AfterCaptureHook), recorder.WithMatcher(normalizedStartEndDateMatcher))

	// Setup API key
	apiKey := os.Getenv("TWELVEDATA_API_KEY")
	if !vcr.IsRecording() {
		apiKey = maskedAPIKey
	}

	// Create API
	config := &twelvedata.StaticConfig{
		APIKey:      apiKey,
		HttpClient:  vcr.GetDefaultClient(),
		IncludeMICs: testMICs,
	}
	if config.APIKey == "" {
		t.Skip("No Twelve Data API key set; skipping tests")
	}
	api, err := twelvedata.NewAPI(config)
	require.NoError(t, err)
	return api
}

func newHTTPRecorder(t *testing.T, provider string, opts ...recorder.Option) *recorder.Recorder {
	vcr, err := recorder.New(filepath.Join("testdata", provider, strings.ReplaceAll(t.Name(), "/", "_")), opts...)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, vcr.Stop())
	})
	return vcr
}

func retryRequestPending(f func() error) error {
	retries := 3
	retrySleep := 500 * time.Millisecond
	for {
		err := f()
		if errors.Is(err, finance.ErrRequestPending) {
			retries--
			if retries > 0 {
				time.Sleep(retrySleep)
				continue
			}
		}
		return err
	}
}
