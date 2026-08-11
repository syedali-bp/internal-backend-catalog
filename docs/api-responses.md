# API Response Standard

Every JSON response carries a top-level `success` flag, so a client can branch on that
alone. Success bodies come from `utils/response`, failures from `utils/apperror` via the
`middleware.ErrorHandler()` registered in `cmd/go-practice/main.go`.

## Success format

```json
{ "success": true, "data": <object | array> }
```

`data` is always present. Nil slices and maps are normalised to `[]` and `{}`, never
`null` — GORM leaves the destination slice nil when a query matches no rows.

## Error format

```json
{
  "success": false,
  "error": {
    "code": "NOT_FOUND",
    "message": "Vertical not found",
    "details": { "Name": "failed on the 'required' rule" }
  }
}
```

`details` is omitted unless set. `message` and `details` are client-safe: database text,
stack traces and panic values are logged server-side and never serialised.

## Pagination / meta

`meta` is omitted unless supplied. `response.NewPagination(page, perPage, total)` fills it:

```json
{
  "success": true,
  "data": [ ... ],
  "meta": { "page": 2, "per_page": 20, "total": 45, "total_pages": 3 }
}
```

Any other value may be passed as `meta` when an endpoint needs different context.

## Status codes and error codes

| Status | `code` | Produced by |
| --- | --- | --- |
| 400 | `BAD_REQUEST` | `apperror.BadRequest(msg)`; automatic for malformed JSON, empty body |
| 401 | `UNAUTHORIZED` | `apperror.Unauthorized(msg)` |
| 403 | `FORBIDDEN` | `apperror.Forbidden(msg)` |
| 404 | `NOT_FOUND` | `apperror.NotFound(msg)`; automatic for `gorm.ErrRecordNotFound` and unknown routes |
| 405 | `METHOD_NOT_ALLOWED` | automatic, via `middleware.MethodNotAllowedHandler()` |
| 409 | `CONFLICT` | `apperror.Conflict(msg)`; automatic for `gorm.ErrDuplicatedKey` |
| 422 | `VALIDATION_ERROR` | `apperror.Unprocessable(msg)`; automatic for binding failures |
| 500 | `INTERNAL_ERROR` | any unrecognised error, and recovered panics |

Anything `apperror.From` does not recognise becomes a generic 500 — internal detail cannot
leak by accident.

## Controller usage

Controllers never build response bodies by hand.

| Call | Result |
| --- | --- |
| `response.OK(ctx, data)` | 200 |
| `response.Created(ctx, data)` | 201 |
| `response.WithMeta(ctx, data, meta)` | 200 with `meta` |
| `response.NoContent(ctx)` | 204, empty body |
| `response.JSON(ctx, status, data)` | any other success status |
| `ctx.Error(err); return` | hands `err` to the middleware, which picks status and code |

Always `return` immediately after `ctx.Error`. Pass raw service errors straight through —
`From` maps the known ones and hides the rest. Wrap only to be more specific:

```go
if err != nil {
    ctx.Error(apperror.NotFound("Vertical not found").WithCause(err))
    return
}
```

## Examples

**Single resource** — `response.OK(ctx, vertical)`

```json
{ "success": true, "data": { "code": "mart", "name": "Grocery & FMCG" } }
```

**List** — `response.OK(ctx, verticals)`; empty results give `"data": []`

```json
{ "success": true, "data": [ { "code": "mart" }, { "code": "pharma" } ] }
```

**Paginated list** — `response.WithMeta(ctx, verticals, response.NewPagination(1, 20, 45))`

```json
{ "success": true, "data": [ ... ], "meta": { "page": 1, "per_page": 20, "total": 45, "total_pages": 3 } }
```

**Validation error** — `ctx.Error(err)` after `ShouldBindJSON` → 422. Keys in `details` are
Go struct field names.

```json
{ "success": false, "error": { "code": "VALIDATION_ERROR", "message": "Request validation failed",
  "details": { "Name": "failed on the 'required' rule", "Email": "failed on the 'email' rule" } } }
```

**Not found** — `ctx.Error(apperror.NotFound("Vertical not found"))` → 404

```json
{ "success": false, "error": { "code": "NOT_FOUND", "message": "Vertical not found" } }
```

**Internal error** — `ctx.Error(err)` with an unmapped error, or a panic → 500. The client
sees only the generic message; the cause goes to the log as
`[error] GET /api/catalog/brands: ...` or `[panic] ...`.

```json
{ "success": false, "error": { "code": "INTERNAL_ERROR", "message": "An unexpected error occurred" } }
```

## When not to use the envelope

- **`/ping`** and other health/liveness checks — probes want a fixed minimal body, so it
  stays `{"message":"pong"}`.
- **204 responses** — `response.NoContent(ctx)` writes no body at all.
- **Non-JSON payloads** — file downloads, redirects, metrics endpoints.

Everything served under `/api/` uses the envelope.
