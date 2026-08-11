// Package apperror defines the API error type and the single JSON shape used
// for every error returned by the HTTP layer.
package apperror

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"gorm.io/gorm"
)

// Code is a stable, machine readable identifier for a class of error.
// Clients should switch on this instead of on the message.
type Code string

const (
	CodeBadRequest       Code = "BAD_REQUEST"
	CodeMethodNotAllowed Code = "METHOD_NOT_ALLOWED"

	CodeUnauthorized Code = "UNAUTHORIZED"
	CodeForbidden    Code = "FORBIDDEN"
	CodeNotFound     Code = "NOT_FOUND"
	CodeConflict     Code = "CONFLICT"
	CodeValidation   Code = "VALIDATION_ERROR"
	CodeInternal     Code = "INTERNAL_ERROR"
)

// AppError is an error carrying everything the HTTP layer needs to answer a
// request. Message and Details are client facing, so they must never contain
// database output, stack traces or other internal information; the underlying
// cause is kept separately for logging only.
type AppError struct {
	Status  int    `json:"-"`
	Code    Code   `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`

	cause error
}

func (e *AppError) Error() string {
	if e.cause != nil {
		return e.Message + ": " + e.cause.Error()
	}
	return e.Message
}

// Unwrap exposes the internal cause to errors.Is / errors.As and to logging.
func (e *AppError) Unwrap() error { return e.cause }

// WithDetails attaches extra client-safe context (e.g. per-field validation
// messages) and returns the error for chaining.
func (e *AppError) WithDetails(details any) *AppError {
	e.Details = details
	return e
}

// WithCause attaches the internal error for logging. It is never serialised.
func (e *AppError) WithCause(err error) *AppError {
	e.cause = err
	return e
}

// New builds an AppError with an explicit status and code.
func New(status int, code Code, message string) *AppError {
	return &AppError{Status: status, Code: code, Message: message}
}

func BadRequest(message string) *AppError {
	return New(http.StatusBadRequest, CodeBadRequest, message)
}

func Unauthorized(message string) *AppError {
	return New(http.StatusUnauthorized, CodeUnauthorized, message)
}

func Forbidden(message string) *AppError {
	return New(http.StatusForbidden, CodeForbidden, message)
}

func NotFound(message string) *AppError {
	return New(http.StatusNotFound, CodeNotFound, message)
}

func Conflict(message string) *AppError {
	return New(http.StatusConflict, CodeConflict, message)
}

// Unprocessable reports a syntactically valid request that failed validation.
func Unprocessable(message string) *AppError {
	return New(http.StatusUnprocessableEntity, CodeValidation, message)
}

// Internal wraps an unexpected failure. The cause is kept for the logs and the
// client only ever sees a generic message.
func Internal(cause error) *AppError {
	return New(http.StatusInternalServerError, CodeInternal, "An unexpected error occurred").WithCause(cause)
}

// From converts any error into an *AppError. Errors it does not recognise
// become a generic 500 so that internal details are never exposed.
func From(err error) *AppError {
	if err == nil {
		return nil
	}

	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr
	}

	var validationErrs validator.ValidationErrors
	if errors.As(err, &validationErrs) {
		return Unprocessable("Request validation failed").
			WithDetails(validationDetails(validationErrs)).
			WithCause(err)
	}

	// Empty body: the decoder reports a plain EOF before reading any value.
	if errors.Is(err, io.EOF) {
		return BadRequest("Request body is required").WithCause(err)
	}

	// Malformed JSON body / wrong field types. A body that stops mid-value
	// surfaces as io.ErrUnexpectedEOF rather than a *json.SyntaxError.
	var typeErr *json.UnmarshalTypeError
	var syntaxErr *json.SyntaxError
	if errors.As(err, &typeErr) || errors.As(err, &syntaxErr) || errors.Is(err, io.ErrUnexpectedEOF) {
		return BadRequest("Request body is not valid JSON").WithCause(err)
	}

	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return NotFound("Resource not found").WithCause(err)
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return Conflict("Resource already exists").WithCause(err)
	}

	return Internal(err)
}

// validationDetails turns binding failures into a field -> reason map.
func validationDetails(errs validator.ValidationErrors) map[string]string {
	details := make(map[string]string, len(errs))
	for _, fieldErr := range errs {
		details[fieldErr.Field()] = "failed on the '" + fieldErr.Tag() + "' rule"
	}
	return details
}

// Response is the envelope every failing endpoint returns.
type Response struct {
	Success bool      `json:"success"`
	Error   *AppError `json:"error"`
}

// Respond writes err as the standard JSON envelope and aborts the chain.
// Handlers normally call ctx.Error(err) and let the ErrorHandler middleware
// do this, but it is exported for the cases that need to answer directly.
func Respond(ctx *gin.Context, err error) {
	appErr := From(err)
	if appErr == nil {
		return
	}
	ctx.AbortWithStatusJSON(appErr.Status, Response{Success: false, Error: appErr})
}
