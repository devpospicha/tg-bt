package utils

import (
	"fmt"
	"net/http" // For http status codes
	"strconv"

	"github.com/sirupsen/logrus" // For log levels
)

// ServiceError represents a custom error type used to convey more specific
// information from the service layer to the HTTP handler.
type ServiceError struct {
	Message    string       // Client-facing error message
	StatusCode int          // HTTP status code to return
	LogLevel   logrus.Level // Log level for internal logging (e.g., Info for 404, Error for 500)
	Err        error        // The underlying original error (for internal logging/debugging)
}

// Error implements the error interface for ServiceError.
func (se *ServiceError) Error() string {
	if se.Err != nil {
		return fmt.Sprintf("%s: %v", se.Message, se.Err)
	}
	return se.Message
}

// Unwrap allows errors.Is and errors.As to work with ServiceError.
func (se *ServiceError) Unwrap() error {
	return se.Err
}

// NewServiceError is a constructor for ServiceError.
func NewServiceError(msg string, statusCode int, logLevel logrus.Level, err error) *ServiceError {
	return &ServiceError{
		Message:    msg,
		StatusCode: statusCode,
		LogLevel:   logLevel,
		Err:        err,
	}
}

// Common ServiceError constructors for convenience
func NewNotFoundError(message string, err error) *ServiceError {
	return NewServiceError(message, http.StatusNotFound, logrus.InfoLevel, err)
}

func NewBadRequestError(message string, err error) *ServiceError {
	return NewServiceError(message, http.StatusBadRequest, logrus.InfoLevel, err)
}

func NewInternalServerError(message string, err error) *ServiceError {
	return NewServiceError(message, http.StatusInternalServerError, logrus.ErrorLevel, err)
}

// ParseUintID parses a string to a uint ID, returning an error if invalid.
func ParseUintID(idStr string) (uint, error) {
	id64, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("invalid ID format: %w", err)
	}
	return uint(id64), nil
}

// ParseIntOrDefault parses a string to an int, returning a default value if empty or invalid.
func ParseIntOrDefault(s string, def int) (int, error) {
	if s == "" {
		return def, nil
	}
	val, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("invalid integer format: %w", err)
	}
	if val <= 0 { // Optionally, ensure positive values for page/limit
		return def, nil
	}
	return val, nil
}
