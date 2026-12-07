// SPDX-FileCopyrightText: 2025 Bb Strategy Pte. Ltd. <celenium@baking-bad.org>
// SPDX-License-Identifier: MIT

package types

import "errors"

// errors
var (
	ErrRequest        = errors.New("request error")
	ErrParamsNotFound = errors.New("params not found")
	ErrBlobNotFound   = errors.New("blob not found")
)
