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

package alphavantage

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/tdrn-org/go-finance"
)

//go:embed typeMap.json
var typeMapData []byte

var typeMap map[string]finance.InstrumentType = func() map[string]finance.InstrumentType {
	var typeMap map[string]finance.InstrumentType
	err := json.Unmarshal(typeMapData, &typeMap)
	if err != nil {
		panic(err)
	}
	return typeMap
}()

func typeToInstrumentType(typ string) finance.InstrumentType {
	mapped, ok := typeMap[typ]
	if !ok {
		defaultLogger().Warn("missing Type mapping", slog.String("type", typ))
		return finance.InstrumentTypeUnknown
	}
	return mapped
}

func stringToTimestamp(s, name string) (time.Time, error) {
	timestamp, err := time.Parse(time.DateTime, s)
	if err != nil {
		timestamp, err = time.Parse(time.DateOnly, s)
	}
	if err != nil {
		return time.Time{}, fmt.Errorf("%s: failed to parse %s %q (cause: %w)", Name, name, s, err)
	}
	return timestamp, nil
}

func stringToFloat64(s, name string) (float64, error) {
	value, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0.0, fmt.Errorf("%s: failed to parse %s %q (cause: %w)", Name, name, s, err)
	}
	return value, nil
}

func stringToInt64(s, name string) (int64, error) {
	value, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0.0, fmt.Errorf("%s: failed to parse %s %q (cause: %w)", Name, name, s, err)
	}
	return value, nil
}
