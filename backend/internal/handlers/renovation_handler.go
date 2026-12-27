package handlers

import (
	"io"
	"net/http"

	"github.com/clustercare/backend/internal/middlewares"
	"github.com/clustercare/backend/internal/models"
	"github.com/clustercare/backend/internal/security"
	"github.com/clustercare/backend/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

type RenovationHandler struct {
	svc *services.RenovationService
	log zerolog.Logger
}

func NewRenovationHandler(svc *services.RenovationService, log zerolog.Logger) *RenovationHandler {
	return &RenovationHandler{svc: svc, log: log}
}

func (h *RenovationHandler) ListFeeCatalogAdmin(c *gin.Context) {
	items, err := h.svc.ListFeeCatalog(c.Request.Context(), c.Query("renovation_type"), false)
	if err != nil {
		writeError(c, h.log, err)
		return
	}
	writeData(c, http.StatusOK, items)
}

func (h *RenovationHandler) CreateFeeCatalog(c *gin.Context) {
	pic, _ := middlewares.GetAuthUser(c)
	var req models.CreateFeeCatalogRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeValidationError(c, "Data master tarif tidak valid. Periksa jenis renovasi, tingkat kompleksitas, nama item, dan nominal.")
		return
	}
	item, err := h.svc.CreateFeeCatalog(c.Request.Context(), pic, req)
	if err != nil {
		writeError(c, h.log, err)
		return
	}
	writeData(c, http.StatusCreated, item)
}

func (h *RenovationHandler) UpdateFeeCatalog(c *gin.Context) {
	pic, _ := middlewares.GetAuthUser(c)
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		writeValidationError(c, "ID tarif tidak valid.")
		return
	}
	var req models.UpdateFeeCatalogRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeValidationError(c, "Data perubahan tarif tidak valid.")
		return
	}
	item, err := h.svc.UpdateFeeCatalog(c.Request.Context(), pic, id, req)
	if err != nil {
		writeError(c, h.log, err)
		return
	}
	writeData(c, http.StatusOK, item)
}

func (h *RenovationHandler) IssueInvoice(c *gin.Context) {
	pic, _ := middlewares.GetAuthUser(c)
	ticketID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		writeValidationError(c, "ID tiket tidak valid.")
		return
	}
	var req models.IssueInvoiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeValidationError(c, "Pilih minimal satu komponen tarif renovasi dengan kuantitas valid (1–100).")
		return
	}
	inv, err := h.svc.IssueInvoice(c.Request.Context(), pic, ticketID, req)
	if err != nil {
		writeError(c, h.log, err)
		return
	}
	writeData(c, http.StatusCreated, inv)
}

func (h *RenovationHandler) ListInvoices(c *gin.Context) {
	user, _ := middlewares.GetAuthUser(c)
	page, limit := parsePagination(c)
	items, meta, err := h.svc.ListInvoices(c.Request.Context(), user, c.Query("status"), page, limit)
	if err != nil {
		writeError(c, h.log, err)
		return
	}
	writeList(c, items, meta)
}

func (h *RenovationHandler) UploadPaymentProof(c *gin.Context) {
	resident, _ := middlewares.GetAuthUser(c)
	invoiceID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		writeValidationError(c, "ID tagihan tidak valid.")
		return
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, security.MaxPhotoSizeBytes+1024*1024)
	senderName := c.PostForm("sender_name")
	transferDate := c.PostForm("transfer_date")
	if len(senderName) < 2 || len(transferDate) != 10 {
		writeValidationError(c, "Nama pengirim dan tanggal transfer (YYYY-MM-DD) wajib diisi.")
		return
	}

	fh, err := c.FormFile("file")
	if err != nil {
		writeValidationError(c, "Bukti transfer wajib diunggah (maks 5 MB, JPEG/PNG/WebP/PDF).")
		return
	}
	f, err := fh.Open()
	if err != nil {
		writeValidationError(c, "Gagal membuka file bukti transfer.")
		return
	}
	defer func() { _ = f.Close() }()

	data, err := io.ReadAll(io.LimitReader(f, security.MaxPhotoSizeBytes+1))
	if err != nil {
		writeValidationError(c, "Gagal membaca file bukti transfer.")
		return
	}

	proof, err := h.svc.UploadPaymentProof(c.Request.Context(), resident, invoiceID, senderName, transferDate, data)
	if err != nil {
		writeError(c, h.log, err)
		return
	}
	writeData(c, http.StatusCreated, proof)
}

func (h *RenovationHandler) VerifyPayment(c *gin.Context) {
	pic, _ := middlewares.GetAuthUser(c)
	invoiceID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		writeValidationError(c, "ID tagihan tidak valid.")
		return
	}
	var req models.VerifyPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeValidationError(c, "Format verifikasi pembayaran tidak valid.")
		return
	}
	if err := h.svc.VerifyPayment(c.Request.Context(), pic, invoiceID, req); err != nil {
		writeError(c, h.log, err)
		return
	}
	msg := "Bukti pembayaran diverifikasi lunas."
	if !req.Approved {
		msg = "Bukti pembayaran ditolak dan dikembalikan kepada penghuni."
	}
	writeData(c, http.StatusOK, gin.H{"message": msg})
}

func (h *RenovationHandler) GetPaymentProofURL(c *gin.Context) {
	user, _ := middlewares.GetAuthUser(c)
	invoiceID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		writeValidationError(c, "ID tagihan tidak valid.")
		return
	}
	proofID, err := uuid.Parse(c.Param("proofId"))
	if err != nil {
		writeValidationError(c, "ID bukti transfer tidak valid.")
		return
	}
	u, err := h.svc.GetPaymentProofPresignedURL(c.Request.Context(), user, invoiceID, proofID)
	if err != nil {
		writeError(c, h.log, err)
		return
	}
	writeData(c, http.StatusOK, gin.H{"url": u})
}
