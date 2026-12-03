// Copyright 2026 Versity Software
// This file is licensed under the Apache License, Version 2.0
// (the "License"); you may not use this file except in compliance
// with the License.  You may obtain a copy of the License at
//
//   http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.

package utils

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestParseHTTPDate(t *testing.T) {
	date := time.Date(2026, time.December, 3, 9, 25, 13, 0, time.UTC)
	future := time.Now().Add(time.Hour).UTC()

	tests := []struct {
		name  string
		value string
		want  *time.Time
	}{
		{"empty", "", nil},
		{"IMF-fixdate", "Thu, 03 Dec 2026 09:25:13 GMT", &date},
		{"IMF-fixdate single-digit day", "Thu, 3 Dec 2026 09:25:13 GMT", &date},
		{"IMF-fixdate wrong weekday", "Fri, 03 Dec 2026 09:25:13 GMT", &date},
		{"IMF-fixdate UTC zone", "Thu, 03 Dec 2026 09:25:13 UTC", &date},
		{"IMF-fixdate zero offset", "Thu, 03 Dec 2026 09:25:13 +0000", &date},
		{"IMF-fixdate positive offset", "Thu, 03 Dec 2026 10:25:13 +0100", &date},
		{"IMF-fixdate negative offset", "Thu, 03 Dec 2026 01:25:13 -0800", &date},
		{"RFC 850", "Thursday, 03-Dec-26 09:25:13 GMT", &date},
		{"asctime", "Thu Dec  3 09:25:13 2026", &date},
		{"asctime zero-padded day", "Thu Dec 03 09:25:13 2026", &date},
		{"RFC 3339", "2026-12-03T09:25:13Z", nil},
		{"RFC 3339 with offset", "2026-12-03T09:25:13+00:00", nil},
		{"RFC 3339 with fraction", "2026-12-03T09:25:13.000Z", nil},
		{"two-digit year", "Thu, 03 Dec 26 09:25:13 GMT", nil},
		{"no zone", "Thu, 03 Dec 2026 09:25:13", nil},
		{"no weekday", "03 Dec 2026 09:25:13 GMT", nil},
		{"trailing text", "Thu, 03 Dec 2026 09:25:13 GMT x", nil},
		{"not a date", "not-a-date", nil},
		{"future IMF-fixdate", future.Format("Mon, 02 Jan 2006 15:04:05 GMT"), nil},
		{"future RFC 850", future.Format("Monday, 02-Jan-06 15:04:05 GMT"), nil},
		{"future asctime", future.Format(time.ANSIC), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseHTTPDate(tt.value)
			if tt.want == nil {
				assert.Nil(t, got)
				return
			}
			if assert.NotNil(t, got) {
				assert.True(t, tt.want.Equal(*got), "expected %v, got %v", tt.want, got)
			}
		})
	}
}
