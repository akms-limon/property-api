package controllers_test

import (
	"github.com/beego/beego/v2/server/web"
	"net/http/httptest"
	_ "property-api/routers"
	"testing"
)

func TestPublicValidation(t *testing.T) {
	for _, tt := range []struct {
		q      string
		status int
	}{
		{"?items=1&limit=101", 400},
		{"?items=1&pet_friendly=1", 400},
	} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "/v1/category/details/usa:california"+tt.q, nil)
		web.BeeApp.Handlers.ServeHTTP(w, r)
		if w.Code != tt.status {
			t.Fatalf("got %d want %d", w.Code, tt.status)
		}
	}
}
