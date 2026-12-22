package controllers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/beego/beego/v2/server/web"
	"property-api/services"
)

func init() {
	web.Router("/v1/category/details/:location", &CategoryController{}, "get:GetDetails")
}

func withServiceStub(t *testing.T, fn func(context.Context, string, map[string]any) (json.RawMessage, error)) {
	t.Helper()
	old := serviceGetCategoryDetails
	serviceGetCategoryDetails = fn
	t.Cleanup(func() { serviceGetCategoryDetails = old })
}

func request(t *testing.T, target string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, target, nil)
	web.BeeApp.Handlers.ServeHTTP(w, r)
	return w
}

func TestCategoryValidationReturns400WithoutCallingService(t *testing.T) {
	withServiceStub(t, func(context.Context, string, map[string]any) (json.RawMessage, error) {
		t.Fatal("service should not be called")
		return nil, nil
	})
	cases := []string{
		"?limit=101", "?guests=0", "?pet_friendly=1", "?eco_friendly=False",
		"?min_price=-1", "?min_price=500&max_price=100", "?random=1", "?items=maybe",
	}
	for _, q := range cases {
		w := request(t, "/v1/category/details/usa:california"+q)
		if w.Code != 400 {
			t.Errorf("%s: got %d body=%s", q, w.Code, w.Body.String())
		}
	}
}

func TestCategorySuccess(t *testing.T) {
	withServiceStub(t, func(_ context.Context, location string, filters map[string]any) (json.RawMessage, error) {
		if location != "usa:california" {
			t.Fatalf("location=%q", location)
		}
		if filters["items"] != true || filters["limit"] != 5 {
			t.Fatalf("filters=%#v", filters)
		}
		return json.RawMessage(`{"GeoInfo":{"Name":"California"},"Result":{"Count":35,"Items":[]}}`), nil
	})
	w := request(t, "/v1/category/details/usa:california?items=1&limit=5")
	if w.Code != 200 {
		t.Fatalf("got %d body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"Count":35`) {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}
}

func TestCategoryServiceErrorsMapToHTTP(t *testing.T) {
	cases := []struct {
		name   string
		err    error
		status int
		body   string
	}{
		{"invalid", services.ErrInvalidLocation, 400, "Invalid location"},
		{"not-found", services.ErrLocationNotFound, 404, "Location not found"},
		{"timeout", context.DeadlineExceeded, 504, "Request timeout"},
		{"internal", errors.New("boom"), 500, "Internal server error"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			withServiceStub(t, func(context.Context, string, map[string]any) (json.RawMessage, error) { return nil, tc.err })
			w := request(t, "/v1/category/details/usa?items=0")
			if w.Code != tc.status {
				t.Fatalf("got %d want %d body=%s", w.Code, tc.status, w.Body.String())
			}
			if !strings.Contains(w.Body.String(), tc.body) {
				t.Fatalf("body=%s", w.Body.String())
			}
		})
	}
}
