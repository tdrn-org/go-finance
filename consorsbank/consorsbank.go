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

// Package consorsbank provides access to the [Consorsbank TAPI].
//
// [Consorsbank TAPI]: https://www.consorsbank.de/web/Wertpapierhandel/Trading-Software/ActiveTrader#API
package consorsbank

import (
	"context"
	"crypto/tls"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/tdrn-org/go-finance"
	"github.com/tdrn-org/go-finance/consorsbank/proto"
	tracehelper "github.com/tdrn-org/go-trace"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// Name of the Consorsbank Provider.
const Name string = "consorsbank"

var (
	ErrSessionClosed error = errors.New("session closed")
)

var idKeys []finance.ListingAttributeKey = []finance.ListingAttributeKey{
	finance.ListingAttributeKeyISIN,
	finance.ListingAttributeKeyExchange,
}

var defaultLogger func() *slog.Logger = sync.OnceValue(func() *slog.Logger {
	return slog.With(slog.String("provider", Name))
})

// API provides access to the [Consorsbank TAPI] and implements
//   - [finance.FX]
//   - [finance.ListingProvider]
//
// [Consorsbank TAPI]: https://www.consorsbank.de/web/Wertpapierhandel/Trading-Software/ActiveTrader#API
type API struct {
	address                   string
	tlsConfig                 *tls.Config
	secret                    string
	includeExchanges          []string
	preferredCurrency         finance.Currency
	subscriptionTimeout       time.Duration
	session                   *apiSession
	exchangeRateSubscriptions map[string]*streamSubscription[proto.CurrencyRateReply, finance.ExchangeRate]
	quoteSubscriptions        map[string]*streamSubscription[proto.SecurityMarketDataReply, finance.Quote]
	logger                    *slog.Logger
	tracer                    *tracehelper.TracePoint
	mutex                     sync.Mutex
	stoppedWG                 sync.WaitGroup
}

// NewAPI creates a new Consorsbank provider instance using the given [Config].
func NewAPI(config Config) (*API, error) {
	address, err := config.GetAddress()
	if err != nil {
		return nil, err
	}
	if address == "" {
		address = DefaultAddress
	}
	tlsConfig, err := config.GetTLSConfig()
	if err != nil {
		return nil, err
	}
	secret, err := config.GetSecret()
	if err != nil {
		return nil, err
	}
	includeExchanges, err := config.GetIncludeExchanges()
	if err != nil {
		return nil, err
	}
	preferredCurrency, err := config.GetPreferredCurrency()
	if err != nil {
		return nil, err
	}
	subscriptionTimeout, err := config.GetSubscriptionTimeout()
	if err != nil {
		return nil, err
	}
	api := &API{
		address:                   address,
		tlsConfig:                 tlsConfig,
		secret:                    secret,
		includeExchanges:          includeExchanges,
		preferredCurrency:         preferredCurrency,
		subscriptionTimeout:       subscriptionTimeout,
		exchangeRateSubscriptions: make(map[string]*streamSubscription[proto.CurrencyRateReply, finance.ExchangeRate]),
		quoteSubscriptions:        make(map[string]*streamSubscription[proto.SecurityMarketDataReply, finance.Quote]),
		logger:                    defaultLogger().With(slog.String("address", address)),
		tracer:                    tracehelper.NewTracePoint[API]("", trace.WithInstrumentationAttributes(attribute.String("provider", Name))),
	}
	api.logger.Info("provider enabled")
	return api, nil
}

// See [finance.APIProvider.ProviderName]
func (api *API) ProviderName() string {
	return Name
}

// See [finance.APIProvider.Shutdown]
func (api *API) Shutdown(ctx context.Context) error {
	api.mutex.Lock()
	defer api.mutex.Unlock()

	api.logger.Info("shutting down...")
	return errors.Join(api.shutdownSessionLocked(ctx), api.closeSessionLocked())
}

// See [finance.APIProvider.Close]
func (api *API) Close() error {
	api.mutex.Lock()
	defer api.mutex.Unlock()

	api.logger.Info("closing...")
	return api.closeSessionLocked()
}
