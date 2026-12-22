package controllers_test

import (
	"github.com/beego/beego/v2/server/web"
	"net/http/httptest"
	_ "property-api/routers"
	"testing"
)

func TestAuthAndValidation(t *testing.T) {
	t.Setenv("API_KEY", "local-unit-test")
	for _, tt := range []struct {
		key, q string
		status int
	}{
		{"", "?items=1", 401}, {"other", "?items=1", 401}, {"local-unit-test", "?items=1&limit=101", 400},
		{"local-unit-test", "?items=1&pet_friendly=1", 400},
	} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "/v1/category/details/usa:california"+tt.q, nil)
		if tt.key != "" {
			r.Header.Set("x-api-key", tt.key)
		}
		web.BeeApp.Handlers.ServeHTTP(w, r)
		if w.Code != tt.status {
			t.Fatalf("got %d want %d", w.Code, tt.status)
		}
	}
}
