package response_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/syeali-bp/go-practice/utils/apperror"
	"github.com/syeali-bp/go-practice/utils/response"
)

type vertical struct {
	Code string `json:"code"`
}

// run mounts handler on GET /test and returns the recorded response.
func run(t *testing.T, handler gin.HandlerFunc) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/test", handler)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/test", nil))
	return rec
}

func TestOKWrapsSingleObject(t *testing.T) {
	rec := run(t, func(ctx *gin.Context) {
		response.OK(ctx, vertical{Code: "mart"})
	})

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
	if want := `{"success":true,"data":{"code":"mart"}}`; rec.Body.String() != want {
		t.Errorf("body = %s, want %s", rec.Body.String(), want)
	}
}

func TestOKWrapsList(t *testing.T) {
	rec := run(t, func(ctx *gin.Context) {
		response.OK(ctx, []vertical{{Code: "mart"}, {Code: "pharma"}})
	})

	if want := `{"success":true,"data":[{"code":"mart"},{"code":"pharma"}]}`; rec.Body.String() != want {
		t.Errorf("body = %s, want %s", rec.Body.String(), want)
	}
}

// GORM leaves the destination slice nil when nothing matches; clients must
// still receive [] rather than null.
func TestOKRendersNilCollectionsAsEmpty(t *testing.T) {
	t.Run("slice", func(t *testing.T) {
		rec := run(t, func(ctx *gin.Context) {
			var verticals []vertical
			response.OK(ctx, verticals)
		})
		if want := `{"success":true,"data":[]}`; rec.Body.String() != want {
			t.Errorf("body = %s, want %s", rec.Body.String(), want)
		}
	})

	t.Run("map", func(t *testing.T) {
		rec := run(t, func(ctx *gin.Context) {
			var counts map[string]int
			response.OK(ctx, counts)
		})
		if want := `{"success":true,"data":{}}`; rec.Body.String() != want {
			t.Errorf("body = %s, want %s", rec.Body.String(), want)
		}
	})
}

func TestWithMetaAddsPagination(t *testing.T) {
	rec := run(t, func(ctx *gin.Context) {
		response.WithMeta(ctx, []vertical{{Code: "mart"}}, response.NewPagination(2, 20, 45))
	})

	var got struct {
		Success bool                `json:"success"`
		Data    []vertical          `json:"data"`
		Meta    response.Pagination `json:"meta"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v (body=%s)", err, rec.Body.String())
	}

	if !got.Success || len(got.Data) != 1 {
		t.Errorf("envelope = %+v, want success with 1 item", got)
	}
	want := response.Pagination{Page: 2, PerPage: 20, Total: 45, TotalPages: 3}
	if got.Meta != want {
		t.Errorf("meta = %+v, want %+v", got.Meta, want)
	}
}

// meta is optional: it must be absent, not null, when no meta is supplied.
func TestMetaOmittedWhenAbsent(t *testing.T) {
	rec := run(t, func(ctx *gin.Context) { response.OK(ctx, vertical{Code: "mart"}) })

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if _, present := raw["meta"]; present {
		t.Errorf("meta key present without meta: %s", rec.Body.String())
	}
}

func TestStatusHelpers(t *testing.T) {
	rec := run(t, func(ctx *gin.Context) { response.Created(ctx, vertical{Code: "mart"}) })
	if rec.Code != http.StatusCreated {
		t.Errorf("Created status = %d, want 201", rec.Code)
	}
	if want := `{"success":true,"data":{"code":"mart"}}`; rec.Body.String() != want {
		t.Errorf("Created body = %s, want %s", rec.Body.String(), want)
	}

	rec = run(t, func(ctx *gin.Context) { response.NoContent(ctx) })
	if rec.Code != http.StatusNoContent {
		t.Errorf("NoContent status = %d, want 204", rec.Code)
	}
	if rec.Body.Len() != 0 {
		t.Errorf("NoContent body = %q, want empty", rec.Body.String())
	}

	rec = run(t, func(ctx *gin.Context) { response.JSON(ctx, http.StatusAccepted, vertical{Code: "mart"}) })
	if rec.Code != http.StatusAccepted {
		t.Errorf("JSON status = %d, want 202", rec.Code)
	}
}

// Both envelopes must carry the same discriminator so a client can branch on
// "success" alone, whatever the outcome.
func TestSuccessAndErrorEnvelopesAgree(t *testing.T) {
	okBody := run(t, func(ctx *gin.Context) { response.OK(ctx, vertical{Code: "mart"}) }).Body.Bytes()
	errBody := run(t, func(ctx *gin.Context) {
		apperror.Respond(ctx, apperror.NotFound("vertical not found"))
	}).Body.Bytes()

	for name, body := range map[string][]byte{"success": okBody, "error": errBody} {
		var raw struct {
			Success *bool `json:"success"`
		}
		if err := json.Unmarshal(body, &raw); err != nil {
			t.Fatalf("%s envelope unmarshal: %v", name, err)
		}
		if raw.Success == nil {
			t.Fatalf("%s envelope has no success field: %s", name, body)
		}
		if want := name == "success"; *raw.Success != want {
			t.Errorf("%s envelope success = %v, want %v", name, *raw.Success, want)
		}
	}
}
