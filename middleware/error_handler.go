// Package middleware holds the router-wide Gin middleware.
package middleware

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/syeali-bp/go-practice/utils/apperror"
)

// ErrorHandler turns anything a handler reports into the standard JSON error
// envelope. Handlers stay free of response plumbing: they just call
// ctx.Error(err) and return.
//
// It also recovers panics so an unexpected crash answers with a generic 500
// instead of an empty connection or a stack trace.
func ErrorHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		defer func() {
			if recovered := recover(); recovered != nil {
				log.Printf("[panic] %s %s: %v", ctx.Request.Method, ctx.Request.URL.Path, recovered)
				respond(ctx, apperror.Internal(nil))
			}
		}()

		ctx.Next()

		if len(ctx.Errors) == 0 {
			return
		}

		appErr := apperror.From(ctx.Errors.Last().Err)
		if appErr.Status >= http.StatusInternalServerError {
			// Full detail goes to the log, never to the client.
			log.Printf("[error] %s %s: %v", ctx.Request.Method, ctx.Request.URL.Path, appErr.Error())
		}
		respond(ctx, appErr)
	}
}

// NotFoundHandler answers unknown routes with the same envelope.
func NotFoundHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		apperror.Respond(ctx, apperror.NotFound("The requested endpoint does not exist"))
	}
}

// MethodNotAllowedHandler answers known paths called with the wrong method.
// It requires router.HandleMethodNotAllowed = true.
func MethodNotAllowedHandler() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		apperror.Respond(ctx, apperror.New(
			http.StatusMethodNotAllowed,
			apperror.CodeMethodNotAllowed,
			"This method is not allowed for the requested endpoint",
		))
	}
}

// respond writes the envelope unless the handler already produced a body.
func respond(ctx *gin.Context, appErr *apperror.AppError) {
	if ctx.Writer.Written() {
		ctx.Abort()
		return
	}
	apperror.Respond(ctx, appErr)
}
