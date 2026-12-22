package api

import (
	"net/http"

	"github.com/chalupabatman07/holdshelf/internal/api/gen"
)

func (h *Handler) healthz(w http.ResponseWriter, r *http.Request) {
	resp := gen.Health{Status: gen.HealthStatusOk, Version: h.version, Db: gen.HealthDbOk}
	status := http.StatusOK

	if err := h.db.Ping(r.Context()); err != nil {
		h.logger.Error("healthz: database ping failed", "err", err)
		resp.Status, resp.Db = gen.HealthStatusDegraded, gen.HealthDbError
		status = http.StatusServiceUnavailable
	}

	h.writeJSON(w, status, resp)
}
