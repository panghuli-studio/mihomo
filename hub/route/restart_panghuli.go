package route

import (
	"github.com/metacubex/chi/render"
	"github.com/metacubex/http"
)

// Replaces restart: on Windows it exits 0, so the service wrapper stops the service
// and kills the child that was meant to take over.
func rejectRestart(w http.ResponseWriter, r *http.Request) {
	render.Status(r, http.StatusForbidden)
	render.JSON(w, r, newError("restart is disabled in this build: run `mihctl stop` and then `mihctl start` on the node"))
}
