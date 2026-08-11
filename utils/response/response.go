// Package response writes the success envelope used by every endpoint. It is
// the counterpart of utils/apperror, which owns the failure envelope, so both
// halves of the API share the same top-level "success" discriminator.
package response

import (
	"net/http"
	"reflect"

	"github.com/gin-gonic/gin"
)

// Envelope is the shape every succeeding endpoint returns.
//
//	{"success": true, "data": {...}}
//	{"success": true, "data": [...], "meta": {...}}
type Envelope struct {
	Success bool `json:"success"`
	Data    any  `json:"data"`
	Meta    any  `json:"meta,omitempty"`
}

// Pagination is the standard meta payload for list endpoints. Any other value
// may be passed to WithMeta when an endpoint needs different context.
type Pagination struct {
	Page       int   `json:"page"`
	PerPage    int   `json:"per_page"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// NewPagination derives the page count from the total and page size.
func NewPagination(page, perPage int, total int64) Pagination {
	totalPages := 0
	if perPage > 0 {
		totalPages = int((total + int64(perPage) - 1) / int64(perPage))
	}
	return Pagination{Page: page, PerPage: perPage, Total: total, TotalPages: totalPages}
}

// OK writes data with 200.
func OK(ctx *gin.Context, data any) {
	JSON(ctx, http.StatusOK, data)
}

// Created writes data with 201, for handlers that add a resource.
func Created(ctx *gin.Context, data any) {
	JSON(ctx, http.StatusCreated, data)
}

// NoContent answers 204 with an empty body, where an envelope is not allowed.
func NoContent(ctx *gin.Context) {
	ctx.Status(http.StatusNoContent)
}

// WithMeta writes data plus meta (typically a Pagination) with 200.
func WithMeta(ctx *gin.Context, data any, meta any) {
	ctx.JSON(http.StatusOK, Envelope{Success: true, Data: normalize(data), Meta: meta})
}

// JSON writes data under an explicit status code, for the less common cases.
func JSON(ctx *gin.Context, status int, data any) {
	ctx.JSON(status, Envelope{Success: true, Data: normalize(data)})
}

// normalize keeps list endpoints honest: a nil slice or map would marshal to
// null, so an empty collection is returned instead. GORM leaves the
// destination slice nil when a query matches no rows, which makes this the
// common case rather than the exception.
func normalize(data any) any {
	if data == nil {
		return nil
	}
	value := reflect.ValueOf(data)
	switch value.Kind() {
	case reflect.Slice:
		if value.IsNil() {
			return reflect.MakeSlice(value.Type(), 0, 0).Interface()
		}
	case reflect.Map:
		if value.IsNil() {
			return reflect.MakeMap(value.Type()).Interface()
		}
	}
	return data
}
