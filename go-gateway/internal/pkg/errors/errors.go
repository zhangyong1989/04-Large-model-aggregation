package errors

import (
	"fmt"
	"net/http"
)

type BizError struct {
	HTTPCode int    `json:"-"`
	Code     string `json:"code"`
	Message  string `json:"message"`
	Type     string `json:"type"`
}

func (e *BizError) Error() string {
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

func New(httpCode int, code, errType, msg string) *BizError {
	return &BizError{HTTPCode: httpCode, Code: code, Type: errType, Message: msg}
}

var (
	ErrUnauthorized      = New(http.StatusUnauthorized, "401", "authentication_error", "Invalid API key")
	ErrKeyExpired        = New(http.StatusUnauthorized, "401", "authentication_error", "API key has expired")
	ErrKeyDisabled       = New(http.StatusUnauthorized, "401", "authentication_error", "API key is disabled")
	ErrTenantSuspended   = New(http.StatusForbidden, "403", "permission_error", "Tenant account is suspended")
	ErrRateLimited       = New(http.StatusTooManyRequests, "429", "rate_limit_error", "Rate limit exceeded")
	ErrModelNotFound     = New(http.StatusNotFound, "404", "invalid_request_error", "Model not found")
	ErrNoProvider        = New(http.StatusServiceUnavailable, "503", "server_error", "No available provider for the requested model")
	ErrProviderFailed    = New(http.StatusBadGateway, "502", "upstream_error", "Provider request failed")
	ErrInvalidRequest    = New(http.StatusBadRequest, "400", "invalid_request_error", "Invalid request")
	ErrInternal          = New(http.StatusInternalServerError, "500", "server_error", "Internal server error")
)
