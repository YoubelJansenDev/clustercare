package handlers

import (
	"io"
	"net/http"
	"strconv"

	"github.com/clustercare/backend/internal/middlewares"
	"github.com/clustercare/backend/internal/models"
	"github.com/clustercare/backend/internal/security"
	"github.com/clustercare/backend/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

type TicketHandler struct {
	svc *services.TicketService
	log zerolog.Logger
}

func NewTicketHandler(svc *services.TicketService, log zerolog.Logger) *TicketHandler {
	return &TicketHandler{svc: svc, log: log}
}

func parsePagination(c *gin.Context) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	return page, limit
}

func (h *TicketHandler) Create(c *gin.Context) {
	user, _ := middlewares.GetAuthUser(c)
	var req models.CreateTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeValidationError(c, "Data tiket tidak valid. Pastikan kategori, judul (min. 5 karakter), dan deskripsi (min. 10 karakter) terisi.")
		return
	}
	ticket, err := h.svc.CreateTicket(c.Request.Context(), user, req)
	if err != nil {
		writeError(c, h.log, err)
		return
	}
	writeData(c, http.StatusCreated, ticket)
}

func (h *TicketHandler) ListResident(c *gin.Context) {
	user, _ := middlewares.GetAuthUser(c)
	page, limit := parsePagination(c)
	items, meta, err := h.svc.ListTickets(c.Request.Context(), models.TicketFilter{
		ResidentID: &user.ID,
		Category:   c.Query("category"),
		Status:     c.Query("status"),
		Search:     c.Query("search"),
		Page:       page,
		Limit:      limit,
	})
	if err != nil {
		writeError(c, h.log, err)
		return
	}
	writeList(c, items, meta)
}

func (h *TicketHandler) ListAdmin(c *gin.Context) {
	page, limit := parsePagination(c)
	var clusterID, deptID *uuid.UUID
	if v := c.Query("cluster_id"); v != "" {
		if id, err := uuid.Parse(v); err == nil {
			clusterID = &id
		}
	}
	if v := c.Query("department_id"); v != "" {
		if id, err := uuid.Parse(v); err == nil {
			deptID = &id
		}
	}
	items, meta, err := h.svc.ListTickets(c.Request.Context(), models.TicketFilter{
		ClusterID:    clusterID,
		DepartmentID: deptID,
		Category:     c.Query("category"),
		Status:       c.Query("status"),
		Search:       c.Query("search"),
		Page:         page,
		Limit:        limit,
	})
	if err != nil {
		writeError(c, h.log, err)
		return
	}
	writeList(c, items, meta)
}

func (h *TicketHandler) ListDepartment(c *gin.Context) {
	user, _ := middlewares.GetAuthUser(c)
	if user.DepartmentID == nil {
		writeList(c, []models.Ticket{}, models.BuildPaginationMeta(1, 20, 0))
		return
	}
	page, limit := parsePagination(c)
	items, meta, err := h.svc.ListTickets(c.Request.Context(), models.TicketFilter{
		DepartmentID: user.DepartmentID,
		Category:     c.Query("category"),
		Status:       c.Query("status"),
		Search:       c.Query("search"),
		Page:         page,
		Limit:        limit,
	})
	if err != nil {
		writeError(c, h.log, err)
		return
	}
	writeList(c, items, meta)
}

func (h *TicketHandler) GetDetail(c *gin.Context) {
	user, _ := middlewares.GetAuthUser(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		writeValidationError(c, "ID tiket tidak valid.")
		return
	}
	detail, err := h.svc.GetTicketDetail(c.Request.Context(), user, id)
	if err != nil {
		writeError(c, h.log, err)
		return
	}
	writeData(c, http.StatusOK, detail)
}

func (h *TicketHandler) Review(c *gin.Context) {
	pic, _ := middlewares.GetAuthUser(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		writeValidationError(c, "ID tiket tidak valid.")
		return
	}
	var req models.ReviewTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeValidationError(c, "Input catatan review tidak valid.")
		return
	}
	if err := h.svc.ReviewTicket(c.Request.Context(), pic, id, req); err != nil {
		writeError(c, h.log, err)
		return
	}
	writeData(c, http.StatusOK, gin.H{"message": "Status tiket berhasil diperbarui menjadi Sedang Direview."})
}

func (h *TicketHandler) Dispatch(c *gin.Context) {
	pic, _ := middlewares.GetAuthUser(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		writeValidationError(c, "ID tiket tidak valid.")
		return
	}
	var req models.DispatchTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeValidationError(c, "Departemen tujuan wajib dipilih.")
		return
	}
	if err := h.svc.DispatchTicket(c.Request.Context(), pic, id, req); err != nil {
		writeError(c, h.log, err)
		return
	}
	writeData(c, http.StatusOK, gin.H{"message": "Tiket berhasil diteruskan ke departemen terkait."})
}

func (h *TicketHandler) Complete(c *gin.Context) {
	pic, _ := middlewares.GetAuthUser(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		writeValidationError(c, "ID tiket tidak valid.")
		return
	}
	var req models.CompleteTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeValidationError(c, "Catatan penyelesaian tidak valid.")
		return
	}
	if err := h.svc.CompleteTicket(c.Request.Context(), pic, id, req); err != nil {
		writeError(c, h.log, err)
		return
	}
	writeData(c, http.StatusOK, gin.H{"message": "Pekerjaan ditandai selesai dan menunggu konfirmasi penghuni."})
}

func (h *TicketHandler) Reject(c *gin.Context) {
	pic, _ := middlewares.GetAuthUser(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		writeValidationError(c, "ID tiket tidak valid.")
		return
	}
	var req models.RejectTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeValidationError(c, "Alasan penolakan wajib diisi minimal 5 karakter.")
		return
	}
	if err := h.svc.RejectTicket(c.Request.Context(), pic, id, req); err != nil {
		writeError(c, h.log, err)
		return
	}
	writeData(c, http.StatusOK, gin.H{"message": "Tiket berhasil ditolak."})
}

func (h *TicketHandler) Confirm(c *gin.Context) {
	resident, _ := middlewares.GetAuthUser(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		writeValidationError(c, "ID tiket tidak valid.")
		return
	}
	var req models.ConfirmResolutionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeValidationError(c, "Format konfirmasi tidak valid.")
		return
	}
	if err := h.svc.ConfirmResolution(c.Request.Context(), resident, id, req); err != nil {
		writeError(c, h.log, err)
		return
	}
	msg := "Terima kasih! Tiket telah ditutup sebagai Selesai."
	if !req.IsResolved {
		msg = "Laporan telah dibuka ulang dan dikembalikan ke PIC untuk perbaikan."
	}
	writeData(c, http.StatusOK, gin.H{"message": msg})
}

func (h *TicketHandler) UpdateDepartmentProgress(c *gin.Context) {
	staff, _ := middlewares.GetAuthUser(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		writeValidationError(c, "ID tiket tidak valid.")
		return
	}
	var req models.DepartmentProgressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeValidationError(c, "Catatan progres wajib diisi minimal 3 karakter.")
		return
	}
	if err := h.svc.UpdateDepartmentProgress(c.Request.Context(), staff, id, req); err != nil {
		writeError(c, h.log, err)
		return
	}
	writeData(c, http.StatusOK, gin.H{"message": "Progres pengerjaan berhasil diperbarui."})
}

func (h *TicketHandler) UploadAttachment(c *gin.Context) {
	user, _ := middlewares.GetAuthUser(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		writeValidationError(c, "ID tiket tidak valid.")
		return
	}
	attType := c.DefaultPostForm("attachment_type", models.AttachmentComplaintPhoto)
	h.handleAttachmentUpload(c, user, id, attType)
}

func (h *TicketHandler) UploadWorkProof(c *gin.Context) {
	staff, _ := middlewares.GetAuthUser(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		writeValidationError(c, "ID tiket tidak valid.")
		return
	}
	h.handleAttachmentUpload(c, staff, id, models.AttachmentWorkProof)
}

func (h *TicketHandler) handleAttachmentUpload(c *gin.Context, user middlewares.AuthUser, ticketID uuid.UUID, attType string) {
	maxRead := security.MaxRenovationPlanSizeBytes + 1
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxRead+1024*1024)

	fh, err := c.FormFile("file")
	if err != nil {
		writeValidationError(c, "File lampiran wajib diunggah atau ukuran melebihi batas.")
		return
	}
	f, err := fh.Open()
	if err != nil {
		writeValidationError(c, "Gagal membaca file yang diunggah.")
		return
	}
	defer func() { _ = f.Close() }()

	data, err := io.ReadAll(io.LimitReader(f, maxRead))
	if err != nil {
		writeValidationError(c, "Gagal membaca isi file.")
		return
	}

	att, err := h.svc.UploadAttachment(c.Request.Context(), user, ticketID, attType, data)
	if err != nil {
		writeError(c, h.log, err)
		return
	}
	writeData(c, http.StatusCreated, att)
}

func (h *TicketHandler) GetAttachmentURL(c *gin.Context) {
	user, _ := middlewares.GetAuthUser(c)
	ticketID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		writeValidationError(c, "ID tiket tidak valid.")
		return
	}
	attID, err := uuid.Parse(c.Param("attachmentId"))
	if err != nil {
		writeValidationError(c, "ID lampiran tidak valid.")
		return
	}
	u, err := h.svc.GetAttachmentPresignedURL(c.Request.Context(), user, ticketID, attID)
	if err != nil {
		writeError(c, h.log, err)
		return
	}
	writeData(c, http.StatusOK, gin.H{"url": u})
}

func (h *TicketHandler) Summary(c *gin.Context) {
	user, _ := middlewares.GetAuthUser(c)
	summary, err := h.svc.GetSummary(c.Request.Context(), user)
	if err != nil {
		writeError(c, h.log, err)
		return
	}
	writeData(c, http.StatusOK, summary)
}
