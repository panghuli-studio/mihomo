package route

import (
	"strings"
	"testing"

	"github.com/metacubex/http"
	"github.com/metacubex/http/httptest"
)

func TestCoreUpgradeIsDisabled(t *testing.T) {
	handler := router(false, "", "", Cors{})
	for _, target := range []string{"/upgrade", "/upgrade/?channel=release&force=true"} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodPost, target, nil))
		if w.Code != http.StatusForbidden || !strings.Contains(w.Body.String(), "mihctl upgrade") {
			t.Fatalf("POST %s: got %d %s, want 403 pointing to mihctl upgrade", target, w.Code, w.Body.String())
		}
	}
}
