package route

import (
	"github.com/metacubex/chi/render"
	"github.com/metacubex/http"
)

// Replaces upgradeCore, which downloads MetaCubeX/mihomo builds over this fork.
func rejectCoreUpgrade(w http.ResponseWriter, r *http.Request) {
	render.Status(r, http.StatusForbidden)
	render.JSON(w, r, newError("core upgrade is disabled in this build: the core version is managed by mihctl, run `mihctl upgrade` on the node"))
}
