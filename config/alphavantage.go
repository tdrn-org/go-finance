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

package config

import (
	"net/http"
	"net/url"

	"github.com/tdrn-org/go-config-toml"
	"github.com/tdrn-org/go-finance/alphavantage"
)

type AlphaVantageConfig struct {
	BaseURL config.URLSpec                                     `toml:"base_url"`
	APIKey  string                                             `toml:"api_key"`
	factory apiFactory[*alphavantage.API, alphavantage.Config] `toml:"-"`
}

func (c *AlphaVantageConfig) GetBaseURL() (*url.URL, error) {
	return c.BaseURL.URL, nil
}

func (c *AlphaVantageConfig) GetAPIKey() (string, error) {
	return c.APIKey, nil
}

func (c *AlphaVantageConfig) GetHttpClient() (*http.Client, error) {
	return nil, nil
}

func (c *AlphaVantageConfig) NewAPI() (*alphavantage.API, error) {
	return c.factory.NewAPI(alphavantage.NewAPI, c)
}
