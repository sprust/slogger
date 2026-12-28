package router

import (
	"context"
	"net/http"
	"reflect"

	"slogger/pkg/foundation/httpserver"
	"slogger/pkg/foundation/httpserver/resource"
)

// EmptyRequest is used as the request type for handlers that accept no path, query, or body input.
type EmptyRequest struct{}

// JSON adapts a typed handler returning a JSON resource into an httpserver.HandlerFunc.
// A non-nil resource is written as 200 {"data": ...}; returning nil, nil writes an empty 200.
func JSON[Req any, R resource.Resource](
	fn func(ctx context.Context, req *Req) (R, error),
) httpserver.HandlerFunc {
	return func(r *http.Request) (httpserver.Responder, error) {
		var req Req
		if err := DecodeRequest(r, &req); err != nil {
			return nil, err
		}

		res, err := fn(r.Context(), &req)
		if err != nil {
			return nil, err
		}

		if isNilResource(res) {
			return httpserver.Empty(http.StatusOK), nil
		}

		return httpserver.OK(res), nil
	}
}

// Response adapts a typed handler returning a custom httpserver.Responder (e.g. 204 No Content,
// 201 Created, streamed JSON, or file download) into an httpserver.HandlerFunc.
// Returning nil, nil writes an empty 200.
func Response[Req any](
	fn func(ctx context.Context, req *Req) (httpserver.Responder, error),
) httpserver.HandlerFunc {
	return func(r *http.Request) (httpserver.Responder, error) {
		var req Req
		if err := DecodeRequest(r, &req); err != nil {
			return nil, err
		}

		resp, err := fn(r.Context(), &req)
		if err != nil {
			return nil, err
		}

		if resp == nil {
			return httpserver.Empty(http.StatusOK), nil
		}

		return resp, nil
	}
}

func isNilResource(res resource.Resource) bool {
	if res == nil {
		return true
	}

	val := reflect.ValueOf(res)

	return val.Kind() == reflect.Pointer && val.IsNil()
}
