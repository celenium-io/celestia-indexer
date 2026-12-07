// SPDX-FileCopyrightText: 2025 Bb Strategy Pte. Ltd. <celenium@baking-bad.org>
// SPDX-License-Identifier: MIT

package main

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/getsentry/sentry-go"
	"github.com/labstack/echo/v4"
)

const sdkIdentifier = "sentry.go.http"

func SentryMiddleware() echo.MiddlewareFunc {
	return handleSentry
}

func handleSentry(next echo.HandlerFunc) echo.HandlerFunc {
	return func(ctx echo.Context) error {
		hub := sentry.GetHubFromContext(ctx.Request().Context())
		if hub == nil {
			hub = sentry.CurrentHub().Clone()
		}

		if client := hub.Client(); client != nil {
			client.SetSDKIdentifier(sdkIdentifier)
		}
		ctx.Set("sentry", hub)

		req := ctx.Request()
		options := []sentry.SpanOption{
			sentry.WithOpName("http.server"),
			sentry.ContinueFromRequest(req),
			sentry.WithTransactionSource(sentry.SourceURL),
		}

		reqCtx := ctx.Request().Context()
		if !sentry.HasHubOnContext(reqCtx) {
			reqCtx = sentry.SetHubOnContext(reqCtx, hub)
		}
		transaction := sentry.StartTransaction(reqCtx,
			fmt.Sprintf("%s %s", req.Method, req.URL.Path),
			options...,
		)
		defer func() {
			transaction.Status = sentry.HTTPtoSpanStatus(ctx.Response().Status)
			transaction.Finish()
		}()

		req = req.WithContext(transaction.Context())
		// Configure the request's own hub: the global scope is shared by all requests.
		hub.ConfigureScope(func(scope *sentry.Scope) {
			scope.SetUser(sentry.User{
				IPAddress: ctx.RealIP(),
			})
			scope.SetRequest(req)
		})

		defer recoverWithSentry(hub, req)

		ctx.SetRequest(req)
		return next(ctx)
	}
}

func recoverWithSentry(hub *sentry.Hub, r *http.Request) {
	if err := recover(); err != nil {
		eventID := hub.RecoverWithContext(
			context.WithValue(r.Context(), sentry.RequestContextKey, r),
			err,
		)
		if eventID != nil {
			hub.Flush(time.Second * 10)
		}
	}
}
