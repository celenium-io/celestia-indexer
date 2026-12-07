// SPDX-FileCopyrightText: 2025 Bb Strategy Pte. Ltd. <celenium@baking-bad.org>
// SPDX-License-Identifier: MIT

package blob

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/pkg/errors"

	"github.com/celenium-io/celestia-indexer/pkg/node/types"
	"github.com/dipdup-io/go-lib/config"
	"github.com/stretchr/testify/require"
)

func TestCeleniumBlobErrors(t *testing.T) {
	tests := []struct {
		name     string
		status   int
		body     string
		notFound bool
		errText  string
	}{
		{
			name:     "no rows in 500",
			status:   http.StatusInternalServerError,
			body:     "{\"message\":\"sql: no rows in result set\"}\n",
			notFound: true,
		}, {
			name:     "404",
			status:   http.StatusNotFound,
			body:     `{"message":"not found"}`,
			notFound: true,
		}, {
			name:    "other error",
			status:  http.StatusBadGateway,
			body:    `{"message":"upstream is down"}`,
			errText: "celenium blobs: status 502: upstream is down",
		}, {
			name:    "plain text error",
			status:  http.StatusInternalServerError,
			body:    "boom",
			errText: "celenium blobs: status 500: boom",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer srv.Close()

			c := NewCelenium(config.DataSource{URL: srv.URL})

			_, err := c.Blob(t.Context(), 100, "ns", "commitment")
			require.Error(t, err)
			require.Equal(t, tt.notFound, errors.Is(err, types.ErrBlobNotFound), err.Error())
			if tt.errText != "" {
				require.Equal(t, tt.errText, err.Error())
			}

			_, err = c.Blobs(t.Context(), 100, "ns")
			require.Error(t, err)
			require.Equal(t, tt.notFound, errors.Is(err, types.ErrBlobNotFound), err.Error())
		})
	}
}
