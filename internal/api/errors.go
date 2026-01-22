package api

import (
	"errors"
	"fmt"
)

// APIError represents a generic API error with status code
type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("API error (status %d): %s", e.StatusCode, e.Message)
}

// AuthenticationError represents a 401 Unauthorized error
type AuthenticationError struct {
	Message string
}

func (e *AuthenticationError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("authentication failed: %s", e.Message)
	}
	return "authentication failed: invalid or expired token"
}

// NotFoundError represents a 404 Not Found error
type NotFoundError struct {
	Resource string
	Message  string
}

func (e *NotFoundError) Error() string {
	if e.Resource != "" {
		return fmt.Sprintf("not found: %s", e.Resource)
	}
	if e.Message != "" {
		return fmt.Sprintf("not found: %s", e.Message)
	}
	return "resource not found"
}

// ServiceUnavailableError represents a 503 Service Unavailable error
type ServiceUnavailableError struct {
	Message string
}

func (e *ServiceUnavailableError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("service unavailable: %s", e.Message)
	}
	return "Home Assistant is unavailable"
}

// ConnectionError represents a connection failure
type ConnectionError struct {
	Err error
}

func (e *ConnectionError) Error() string {
	return fmt.Sprintf("connection failed: %v", e.Err)
}

func (e *ConnectionError) Unwrap() error {
	return e.Err
}

// newAPIError creates the appropriate error type based on status code
func newAPIError(statusCode int, body string) error {
	switch statusCode {
	case 401:
		return &AuthenticationError{Message: body}
	case 403:
		return &AuthenticationError{Message: "forbidden - check token permissions"}
	case 404:
		return &NotFoundError{Message: body}
	case 503:
		return &ServiceUnavailableError{Message: body}
	default:
		return &APIError{StatusCode: statusCode, Message: body}
	}
}

// IsAuthError returns true if the error is an authentication error.
// Uses errors.As to properly handle wrapped errors.
func IsAuthError(err error) bool {
	var authErr *AuthenticationError
	return errors.As(err, &authErr)
}

// IsNotFoundError returns true if the error is a not found error.
// Uses errors.As to properly handle wrapped errors.
func IsNotFoundError(err error) bool {
	var notFoundErr *NotFoundError
	return errors.As(err, &notFoundErr)
}

// IsUnavailableError returns true if the error is a service unavailable error.
// Uses errors.As to properly handle wrapped errors.
func IsUnavailableError(err error) bool {
	var unavailErr *ServiceUnavailableError
	return errors.As(err, &unavailErr)
}

// IsConnectionError returns true if the error is a connection error.
// Uses errors.As to properly handle wrapped errors.
func IsConnectionError(err error) bool {
	var connErr *ConnectionError
	return errors.As(err, &connErr)
}

// IsAPIError returns true if the error is a generic API error.
// Uses errors.As to properly handle wrapped errors.
func IsAPIError(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr)
}
