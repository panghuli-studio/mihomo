package route

import (
	"strings"
	"testing"

	"github.com/metacubex/http"
	"github.com/metacubex/http/httptest"
)

func TestAPIRestartIsDisabled(t *testing.T) {
	handler := router(false, "", "", Cors{})
	for _, target := range []string{"/restart", "/restart/"} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodPost, target, nil))
		if w.Code != http.StatusForbidden || !strings.Contains(w.Body.String(), "mihctl stop") {
			t.Fatalf("POST %s: got %d %s, want 403 pointing to mihctl stop/start", target, w.Code, w.Body.String())
		}
	}
}

// mihctl reloads a running core through this endpoint.
func TestConfigReloadStaysAvailable(t *testing.T) {
	w := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPut, "/configs?force=true", strings.NewReader("not json"))
	router(false, "", "", Cors{}).ServeHTTP(w, request)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("PUT /configs: got %d %s, want the reload handler to reject the body with 400", w.Code, w.Body.String())
	}
}
