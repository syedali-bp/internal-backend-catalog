package middleware_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/syeali-bp/go-practice/middleware"
	"github.com/syeali-bp/go-practice/utils/apperror"
	"gorm.io/gorm"
)

// envelope mirrors the JSON contract clients depend on.
type envelope struct {
	Success bool `json:"success"`
	Error   struct {
		Code    string            `json:"code"`
		Message string            `json:"message"`
		Details map[string]string `json:"details"`
	} `json:"error"`
}

func newRouter(handler gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(middleware.ErrorHandler())
	router.HandleMethodNotAllowed = true
	router.NoRoute(middleware.NotFoundHandler())
	router.NoMethod(middleware.MethodNotAllowedHandler())
	if handler != nil {
		router.GET("/test", handler)
	}
	return router
}

func do(t *testing.T, router *gin.Engine, method, path, body string) (*httptest.ResponseRecorder, envelope) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	var got envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("response is not the error envelope: %v (body=%s)", err, rec.Body.String())
	}
	return rec, got
}

func TestErrorHandlerMapsStatusCodes(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{"bad request", apperror.BadRequest("missing id"), http.StatusBadRequest, "BAD_REQUEST"},
		{"unauthorized", apperror.Unauthorized("token required"), http.StatusUnauthorized, "UNAUTHORIZED"},
		{"forbidden", apperror.Forbidden("not your resource"), http.StatusForbidden, "FORBIDDEN"},
		{"not found", apperror.NotFound("vertical not found"), http.StatusNotFound, "NOT_FOUND"},
		{"conflict", apperror.Conflict("slug already used"), http.StatusConflict, "CONFLICT"},
		{"unprocessable", apperror.Unprocessable("name is required"), http.StatusUnprocessableEntity, "VALIDATION_ERROR"},
		{"internal", apperror.Internal(errors.New("boom")), http.StatusInternalServerError, "INTERNAL_ERROR"},
		{"gorm not found", gorm.ErrRecordNotFound, http.StatusNotFound, "NOT_FOUND"},
		{"gorm duplicate", gorm.ErrDuplicatedKey, http.StatusConflict, "CONFLICT"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			router := newRouter(func(ctx *gin.Context) { ctx.Error(tc.err) })
			rec, got := do(t, router, http.MethodGet, "/test", "")

			if rec.Code != tc.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tc.wantStatus)
			}
			if got.Success {
				t.Error("success = true, want false")
			}
			if got.Error.Code != tc.wantCode {
				t.Errorf("code = %q, want %q", got.Error.Code, tc.wantCode)
			}
			if got.Error.Message == "" {
				t.Error("message is empty")
			}
		})
	}
}

func TestErrorHandlerHidesInternalDetails(t *testing.T) {
	dbErr := errors.New(`pq: duplicate key value violates unique constraint "catalog_brands_slug_key"`)
	router := newRouter(func(ctx *gin.Context) { ctx.Error(dbErr) })
	rec, got := do(t, router, http.MethodGet, "/test", "")

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
	if got.Error.Code != "INTERNAL_ERROR" {
		t.Errorf("code = %q, want INTERNAL_ERROR", got.Error.Code)
	}
	if strings.Contains(rec.Body.String(), "catalog_brands_slug_key") || strings.Contains(rec.Body.String(), "pq:") {
		t.Errorf("database error leaked to client: %s", rec.Body.String())
	}
}

func TestErrorHandlerRecoversPanic(t *testing.T) {
	router := newRouter(func(ctx *gin.Context) { panic("unexpected nil map write") })
	rec, got := do(t, router, http.MethodGet, "/test", "")

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
	if got.Error.Code != "INTERNAL_ERROR" {
		t.Errorf("code = %q, want INTERNAL_ERROR", got.Error.Code)
	}
	if strings.Contains(rec.Body.String(), "nil map write") {
		t.Errorf("panic detail leaked to client: %s", rec.Body.String())
	}
}

// Binding failures from Gin's validator must become a 422 listing the fields.
func TestErrorHandlerMapsBindingValidationTo422(t *testing.T) {
	type payload struct {
		Name string `json:"name" binding:"required"`
	}

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(middleware.ErrorHandler())
	router.POST("/test", func(ctx *gin.Context) {
		var body payload
		if err := ctx.ShouldBindJSON(&body); err != nil {
			ctx.Error(err)
			return
		}
		ctx.JSON(http.StatusOK, gin.H{"data": body})
	})

	rec, got := do(t, router, http.MethodPost, "/test", `{}`)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, want 422", rec.Code)
	}
	if got.Error.Code != "VALIDATION_ERROR" {
		t.Errorf("code = %q, want VALIDATION_ERROR", got.Error.Code)
	}
	if _, ok := got.Error.Details["Name"]; !ok {
		t.Errorf("details missing the offending field: %+v", got.Error.Details)
	}
}

// A body that is not decodable is a 400, not a 500. Truncated bodies surface
// as io.ErrUnexpectedEOF and empty ones as io.EOF, so neither is a
// *json.SyntaxError.
func TestErrorHandlerMapsMalformedJSONTo400(t *testing.T) {
	type payload struct {
		Name string `json:"name" binding:"required"`
	}

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(middleware.ErrorHandler())
	router.POST("/test", func(ctx *gin.Context) {
		var body payload
		if err := ctx.ShouldBindJSON(&body); err != nil {
			ctx.Error(err)
			return
		}
		ctx.JSON(http.StatusOK, gin.H{"data": body})
	})

	bodies := map[string]string{
		"truncated":  `{"name": `,
		"empty":      ``,
		"not json":   `this is not json`,
		"wrong type": `{"name": 12345}`,
	}

	for name, body := range bodies {
		t.Run(name, func(t *testing.T) {
			rec, got := do(t, router, http.MethodPost, "/test", body)
			if rec.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want 400 (body=%q)", rec.Code, body)
			}
			if got.Error.Code != "BAD_REQUEST" {
				t.Errorf("code = %q, want BAD_REQUEST", got.Error.Code)
			}
		})
	}
}

func TestUnknownRouteAndMethod(t *testing.T) {
	router := newRouter(func(ctx *gin.Context) { ctx.JSON(http.StatusOK, gin.H{"data": "ok"}) })

	rec, got := do(t, router, http.MethodGet, "/does-not-exist", "")
	if rec.Code != http.StatusNotFound || got.Error.Code != "NOT_FOUND" {
		t.Errorf("unknown route = %d/%s, want 404/NOT_FOUND", rec.Code, got.Error.Code)
	}

	rec, got = do(t, router, http.MethodDelete, "/test", "")
	if rec.Code != http.StatusMethodNotAllowed || got.Error.Code != "METHOD_NOT_ALLOWED" {
		t.Errorf("wrong method = %d/%s, want 405/METHOD_NOT_ALLOWED", rec.Code, got.Error.Code)
	}
	if got.Success {
		t.Error("success = true, want false")
	}
}

// A handler that succeeds must be left untouched by the middleware.
func TestSuccessfulRequestUnaffected(t *testing.T) {
	router := newRouter(func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"data": []string{"electronics"}})
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
	if want := `{"data":["electronics"]}`; rec.Body.String() != want {
		t.Errorf("body = %s, want %s", rec.Body.String(), want)
	}
}
