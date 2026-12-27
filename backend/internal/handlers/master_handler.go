package handlers

import (
	"net/http"

	"github.com/clustercare/backend/internal/repositories"
	"github.com/clustercare/backend/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

type MasterHandler struct {
	master *repositories.MasterRepository
	reno   *services.RenovationService
	log    zerolog.Logger
}

func NewMasterHandler(master *repositories.MasterRepository, reno *services.RenovationService, log zerolog.Logger) *MasterHandler {
	return &MasterHandler{master: master, reno: reno, log: log}
}

func (h *MasterHandler) ListClusters(c *gin.Context) {
	clusters, err := h.master.ListClusters(c.Request.Context())
	if err != nil {
		writeError(c, h.log, err)
		return
	}
	writeData(c, http.StatusOK, clusters)
}

func (h *MasterHandler) ListDepartments(c *gin.Context) {
	depts, err := h.master.ListDepartments(c.Request.Context())
	if err != nil {
		writeError(c, h.log, err)
		return
	}
	writeData(c, http.StatusOK, depts)
}

func (h *MasterHandler) ListActiveFeeCatalog(c *gin.Context) {
	renoType := c.Query("renovation_type")
	items, err := h.reno.ListFeeCatalog(c.Request.Context(), renoType, true)
	if err != nil {
		writeError(c, h.log, err)
		return
	}
	writeData(c, http.StatusOK, items)
}
