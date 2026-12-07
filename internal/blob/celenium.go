// SPDX-FileCopyrightText: 2025 Bb Strategy Pte. Ltd. <celenium@baking-bad.org>
// SPDX-License-Identifier: MIT

package blob

import (
	context "context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/celenium-io/celestia-indexer/pkg/node/types"
	pkgTypes "github.com/celenium-io/celestia-indexer/pkg/types"
	"github.com/dipdup-io/go-lib/config"
	fastshot "github.com/opus-domini/fast-shot"
	"github.com/opus-domini/fast-shot/constant/mime"
	"github.com/pkg/errors"
)

type Celenium struct {
	client fastshot.ClientHttpMethods
}

func NewCelenium(datasource config.DataSource) *Celenium {
	timeout := time.Second * 30
	if datasource.Timeout > 0 {
		timeout = time.Duration(datasource.Timeout) * time.Second
	}
	return &Celenium{
		client: fastshot.NewClient(datasource.URL).
			Config().SetTimeout(timeout).
			Build(),
	}
}

func (c *Celenium) Blobs(ctx context.Context, height pkgTypes.Level, hash ...string) ([]types.Blob, error) {
	body := map[string]string{
		"height": strconv.FormatInt(int64(height), 10),
	}
	if len(hash) > 0 {
		body["namespaces"] = strings.Join(hash, ",")
	}
	response, err := c.client.
		GET("/v1/blob").
		Context().Set(ctx).
		Header().AddContentType(mime.JSON).
		Query().AddParams(body).
		Send()
	if err != nil {
		return nil, err
	}
	if response.Status().IsError() {
		return nil, responseError(response)
	}
	var blobs []types.Blob
	err = response.Body().AsJSON(&blobs)
	return blobs, err
}

func (c *Celenium) Blob(ctx context.Context, height pkgTypes.Level, hash, commitment string) (types.Blob, error) {
	body := map[string]any{
		"commitment": commitment,
		"hash":       hash,
		"height":     height,
	}
	response, err := c.client.
		POST("/v1/blob").
		Context().Set(ctx).
		Header().AddContentType(mime.JSON).
		Body().AsJSON(body).
		Send()
	if err != nil {
		return types.Blob{}, err
	}
	if response.Status().IsError() {
		return types.Blob{}, responseError(response)
	}
	var blob types.Blob
	err = response.Body().AsJSON(&blob)
	return blob, err
}

// celenium-blobs reports a missing blob as an error with the SQL "no rows" message.
func responseError(response *fastshot.Response) error {
	code := response.Status().Code()
	str, err := response.Body().AsString()
	if err != nil {
		return errors.Wrapf(err, "celenium blobs: status %d: reading error message", code)
	}

	var body struct {
		Message string `json:"message"`
	}
	msg := strings.TrimSpace(str)
	if err := json.Unmarshal([]byte(msg), &body); err == nil && body.Message != "" {
		msg = body.Message
	}

	if response.Status().IsNotFound() || strings.Contains(msg, "no rows in result set") {
		return errors.Wrap(types.ErrBlobNotFound, msg)
	}
	return errors.Errorf("celenium blobs: status %d: %s", code, msg)
}
