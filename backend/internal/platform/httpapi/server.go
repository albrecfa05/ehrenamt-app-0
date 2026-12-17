package httpapi

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	oapimw "github.com/oapi-codegen/echo-middleware"

	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/api"
	"github.com/albrecfa05/ehrenamt-app-0/backend/internal/apperr"
)

type Options struct {
	Logger *slog.Logger
	Server api.StrictServerInterface
	// Session resolves the caller before validation; Authenticate enforces the spec's security requirements.
	Session      echo.MiddlewareFunc
	Authenticate openapi3filter.AuthenticationFunc
}

func New(opts Options) (*echo.Echo, error) {
	spec, err := api.GetSwagger()
	if err != nil {
		return nil, fmt.Errorf("load openapi spec: %w", err)
	}
	spec.Servers = nil

	e := echo.New()
	e.HideBanner = true
	e.HidePort = true
	// Ignore X-Forwarded-For until a trusted reverse proxy is configured, so clients cannot spoof their IP.
	e.IPExtractor = echo.ExtractIPDirect()
	e.HTTPErrorHandler = errorHandler(opts.Logger)

	e.Use(middleware.Recover())
	e.Use(middleware.RequestID())
	e.Use(requestLogger(opts.Logger))
	e.Use(middleware.BodyLimit("1M"))
	e.Use(opts.Session)
	e.Use(oapimw.OapiRequestValidatorWithOptions(spec, &oapimw.Options{
		Options:      openapi3filter.Options{AuthenticationFunc: opts.Authenticate},
		ErrorHandler: func(_ echo.Context, err *echo.HTTPError) error { return err },
	}))

	api.RegisterHandlers(e, api.NewStrictHandler(opts.Server, nil))
	return e, nil
}

var statusByCode = map[apperr.Code]int{
	apperr.CodeInvalid:                http.StatusBadRequest,
	apperr.CodeUnauthenticated:        http.StatusUnauthorized,
	apperr.CodeForbidden:              http.StatusForbidden,
	apperr.CodeNotFound:               http.StatusNotFound,
	apperr.CodeConflict:               http.StatusConflict,
	apperr.CodeRateLimited:            http.StatusTooManyRequests,
	apperr.CodePasswordChangeRequired: http.StatusForbidden,
}

func errorHandler(logger *slog.Logger) echo.HTTPErrorHandler {
	return func(err error, c echo.Context) {
		if c.Response().Committed {
			return
		}
		status, body := toResponse(err)
		if status >= http.StatusInternalServerError {
			logger.ErrorContext(c.Request().Context(), "request failed", "error", err, "route", c.Path())
		}
		if writeErr := c.JSON(status, body); writeErr != nil {
			logger.ErrorContext(c.Request().Context(), "write error response", "error", writeErr)
		}
	}
}

func toResponse(err error) (int, api.Error) {
	if appErr, ok := apperr.As(err); ok {
		return statusByCode[appErr.Code], api.Error{Code: string(appErr.Code), Message: appErr.Message}
	}

	var httpErr *echo.HTTPError
	if errors.As(err, &httpErr) {
		switch {
		case httpErr.Code == http.StatusNotFound:
			return http.StatusNotFound, api.Error{Code: string(apperr.CodeNotFound), Message: "Nicht gefunden."}
		case httpErr.Code == http.StatusMethodNotAllowed:
			return http.StatusMethodNotAllowed, api.Error{Code: "method_not_allowed", Message: "Methode nicht erlaubt."}
		case httpErr.Code == http.StatusRequestEntityTooLarge:
			return httpErr.Code, api.Error{Code: string(apperr.CodeInvalid), Message: "Die Anfrage ist zu groß."}
		case httpErr.Code < http.StatusInternalServerError:
			return http.StatusBadRequest, api.Error{Code: string(apperr.CodeInvalid), Message: fmt.Sprintf("Ungültige Anfrage: %v", httpErr.Message)}
		}
	}

	return http.StatusInternalServerError, api.Error{Code: "internal", Message: "Interner Fehler. Bitte später erneut versuchen."}
}

func requestLogger(logger *slog.Logger) echo.MiddlewareFunc {
	return middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogMethod:    true,
		LogStatus:    true,
		LogLatency:   true,
		LogRequestID: true,
		LogError:     true,
		HandleError:  true,
		LogValuesFunc: func(c echo.Context, v middleware.RequestLoggerValues) error {
			logger.LogAttrs(c.Request().Context(), slog.LevelInfo, "request",
				slog.String("method", v.Method),
				slog.String("route", c.Path()),
				slog.Int("status", v.Status),
				slog.Duration("latency", v.Latency),
				slog.String("request_id", v.RequestID),
			)
			return nil
		},
	})
}
