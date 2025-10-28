package handlers

import (
	"fmt"
	"net/http"
	"nbf-api/internal/models"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ECMSHandler struct {
	db *gorm.DB
}

func NewECMSHandler(db *gorm.DB) *ECMSHandler {
	return &ECMSHandler{db: db}
}

type BundleRequest struct {
	OfficeCode string `json:"officeCode" binding:"required"`
	BundleDate string `json:"bundleDate" binding:"required"`
	PacketNo   string `json:"packetNo" binding:"required"`
	Proposals  []struct {
		ProposalNo   string `json:"proposalNo"`
		CustomerName string `json:"customerName"`
		ProductType  string `json:"productType"`
	} `json:"proposals" binding:"required"`
}

type BundleResponse struct {
	BundleID   string    `json:"bundleId"`
	OfficeCode string    `json:"officeCode"`
	ReceivedAt time.Time `json:"receivedAt"`
	Status     string    `json:"status"`
}

// RegisterBundle godoc
// @Summary Register a new bundle received from Post Office
// @Description Register a new bundle for document processing
// @Tags Bundle
// @Accept json
// @Produce json
// @Param request body BundleRequest true "Bundle registration request"
// @Success 201 {object} BundleResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.InternalErrorResponse
// @Router /bundles [post]
// @Security BearerAuth
func (h *ECMSHandler) RegisterBundle(c *gin.Context) {
	var req BundleRequest
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			ErrorCode: "VALIDATION_ERROR",
			Message:   "Invalid request parameters",
			Details:   []interface{}{err.Error()},
		})
		return
	}

	// Parse bundle date
	bundleDate, err := time.Parse("2006-01-02", req.BundleDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			ErrorCode: "INVALID_DATE_FORMAT",
			Message:   "Bundle date must be in YYYY-MM-DD format",
		})
		return
	}

	// Generate bundle ID
	bundleID := fmt.Sprintf("BUN%s%03d", time.Now().Format("20060102"), time.Now().Unix()%1000)

	// Create bundle
	bundle := models.Bundle{
		BundleID:   bundleID,
		OfficeCode: req.OfficeCode,
		BundleDate: bundleDate,
		PacketNo:   req.PacketNo,
		ReceivedAt: time.Now(),
		Status:     "Pending",
	}

	if err := h.db.Create(&bundle).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.InternalErrorResponse{
			ErrorCode: "INTERNAL_ERROR",
			Message:   "Failed to register bundle",
		})
		return
	}

	response := BundleResponse{
		BundleID:   bundleID,
		OfficeCode: req.OfficeCode,
		ReceivedAt: bundle.ReceivedAt,
		Status:     bundle.Status,
	}

	c.JSON(http.StatusCreated, response)
}

// GetBundle godoc
// @Summary Retrieve bundle metadata and status
// @Description Get bundle details by bundle ID
// @Tags Bundle
// @Accept json
// @Produce json
// @Param bundleId path string true "Bundle ID"
// @Success 200 {object} BundleResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.InternalErrorResponse
// @Router /bundles/{bundleId} [get]
// @Security BearerAuth
func (h *ECMSHandler) GetBundle(c *gin.Context) {
	bundleID := c.Param("bundleId")
	
	var bundle models.Bundle
	if err := h.db.Where("bundle_id = ?", bundleID).First(&bundle).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			ErrorCode: "BUNDLE_NOT_FOUND",
			Message:   "Bundle not found",
		})
		return
	}

	response := BundleResponse{
		BundleID:   bundle.BundleID,
		OfficeCode: bundle.OfficeCode,
		ReceivedAt: bundle.ReceivedAt,
		Status:     bundle.Status,
	}

	c.JSON(http.StatusOK, response)
}

type DocumentUploadResponse struct {
	DocID        string    `json:"docId"`
	BundleID     string    `json:"bundleId"`
	DocumentType string    `json:"documentType"`
	Status       string    `json:"status"`
	OCRStatus    string    `json:"ocrStatus"`
	UploadedBy   string    `json:"uploadedBy"`
	UploadedAt   time.Time `json:"uploadedAt"`
}

// UploadDocument godoc
// @Summary Upload a scanned document under a bundle
// @Description Upload document file and metadata
// @Tags Document
// @Accept multipart/form-data
// @Produce json
// @Param bundleId path string true "Bundle ID"
// @Param file formData file true "Document file"
// @Param documentType formData string true "Document type"
// @Param separatorSheetId formData string false "Separator sheet ID"
// @Success 201 {object} DocumentUploadResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.InternalErrorResponse
// @Router /bundles/{bundleId}/documents [post]
// @Security BearerAuth
func (h *ECMSHandler) UploadDocument(c *gin.Context) {
	bundleID := c.Param("bundleId")
	
	// Check if bundle exists
	var bundle models.Bundle
	if err := h.db.Where("bundle_id = ?", bundleID).First(&bundle).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			ErrorCode: "BUNDLE_NOT_FOUND",
			Message:   "Bundle not found",
		})
		return
	}

	// Get form data
	documentType := c.PostForm("documentType")
	if documentType == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			ErrorCode: "MISSING_DOCUMENT_TYPE",
			Message:   "Document type is required",
		})
		return
	}

	// Handle file upload (in real implementation, save to storage)
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			ErrorCode: "MISSING_FILE",
			Message:   "Document file is required",
		})
		return
	}

	// Generate document ID
	docID := fmt.Sprintf("DOC%s%03d", time.Now().Format("20060102"), time.Now().Unix()%1000)

	// Get user from context (would be set by auth middleware)
	uploadedBy := "SCANNER001" // Default value

	// Create document metadata
	document := models.DocumentMetadata{
		DocID:        docID,
		BundleID:     bundleID,
		DocumentType: documentType,
		Status:       "Scanned",
		OCRStatus:    "Pending",
		UploadedBy:   uploadedBy,
		UploadedAt:   time.Now(),
	}

	if err := h.db.Create(&document).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.InternalErrorResponse{
			ErrorCode: "INTERNAL_ERROR",
			Message:   "Failed to save document metadata",
		})
		return
	}

	// In real implementation, save file to storage system
	_ = file // Use the file

	response := DocumentUploadResponse{
		DocID:        docID,
		BundleID:     bundleID,
		DocumentType: documentType,
		Status:       document.Status,
		OCRStatus:    document.OCRStatus,
		UploadedBy:   uploadedBy,
		UploadedAt:   document.UploadedAt,
	}

	c.JSON(http.StatusCreated, response)
}

type OCRDataRequest struct {
	Fields []struct {
		Name       string  `json:"name"`
		Value      string  `json:"value"`
		Confidence float64 `json:"confidence"`
	} `json:"fields" binding:"required"`
}

// SubmitOCRData godoc
// @Summary Submit OCR extracted data for verification
// @Description Submit OCR data extracted from document
// @Tags Document
// @Accept json
// @Produce json
// @Param docId path string true "Document ID"
// @Param request body OCRDataRequest true "OCR data"
// @Success 200 {object} DocumentUploadResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.InternalErrorResponse
// @Router /documents/{docId}/ocr [post]
// @Security BearerAuth
func (h *ECMSHandler) SubmitOCRData(c *gin.Context) {
	docID := c.Param("docId")
	
	var req OCRDataRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			ErrorCode: "VALIDATION_ERROR",
			Message:   "Invalid OCR data",
			Details:   []interface{}{err.Error()},
		})
		return
	}

	// Find document
	var document models.DocumentMetadata
	if err := h.db.Where("doc_id = ?", docID).First(&document).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			ErrorCode: "DOCUMENT_NOT_FOUND",
			Message:   "Document not found",
		})
		return
	}

	// Update OCR status
	document.OCRStatus = "Verified"
	// In real implementation, store OCR data in separate table

	if err := h.db.Save(&document).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.InternalErrorResponse{
			ErrorCode: "INTERNAL_ERROR",
			Message:   "Failed to save OCR data",
		})
		return
	}

	response := DocumentUploadResponse{
		DocID:        document.DocID,
		BundleID:     document.BundleID,
		DocumentType: document.DocumentType,
		Status:       document.Status,
		OCRStatus:    document.OCRStatus,
		UploadedBy:   document.UploadedBy,
		UploadedAt:   document.UploadedAt,
	}

	c.JSON(http.StatusOK, response)
}

type TagDocumentRequest struct {
	ProposalNo  string `json:"proposalNo" binding:"required"`
	RequestType string `json:"requestType,omitempty"`
}

// TagDocument godoc
// @Summary Tag a document with proposal or request ID
// @Description Associate document with a proposal
// @Tags Document
// @Accept json
// @Produce json
// @Param docId path string true "Document ID"
// @Param request body TagDocumentRequest true "Tag request"
// @Success 200 {object} DocumentUploadResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.InternalErrorResponse
// @Router /documents/{docId}/tag [post]
// @Security BearerAuth
func (h *ECMSHandler) TagDocument(c *gin.Context) {
	docID := c.Param("docId")
	
	var req TagDocumentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			ErrorCode: "VALIDATION_ERROR",
			Message:   "Invalid tag request",
			Details:   []interface{}{err.Error()},
		})
		return
	}

	// Find document
	var document models.DocumentMetadata
	if err := h.db.Where("doc_id = ?", docID).First(&document).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			ErrorCode: "DOCUMENT_NOT_FOUND",
			Message:   "Document not found",
		})
		return
	}

	// Update document with proposal number
	document.ProposalNo = &req.ProposalNo
	document.Status = "Tagged"

	if err := h.db.Save(&document).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.InternalErrorResponse{
			ErrorCode: "INTERNAL_ERROR",
			Message:   "Failed to tag document",
		})
		return
	}

	response := DocumentUploadResponse{
		DocID:        document.DocID,
		BundleID:     document.BundleID,
		DocumentType: document.DocumentType,
		Status:       document.Status,
		OCRStatus:    document.OCRStatus,
		UploadedBy:   document.UploadedBy,
		UploadedAt:   document.UploadedAt,
	}

	c.JSON(http.StatusOK, response)
}

// GetProposalDocuments godoc
// @Summary Get all documents linked to a proposal
// @Description Retrieve all documents associated with a proposal number
// @Tags Proposal
// @Accept json
// @Produce json
// @Param proposalNo path string true "Proposal number"
// @Success 200 {array} DocumentUploadResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.InternalErrorResponse
// @Router /proposals/{proposalNo}/documents [get]
// @Security BearerAuth
func (h *ECMSHandler) GetProposalDocuments(c *gin.Context) {
	proposalNo := c.Param("proposalNo")
	
	var documents []models.DocumentMetadata
	if err := h.db.Where("proposal_no = ?", proposalNo).Find(&documents).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.InternalErrorResponse{
			ErrorCode: "INTERNAL_ERROR",
			Message:   "Failed to fetch documents",
		})
		return
	}

	if len(documents) == 0 {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			ErrorCode: "NO_DOCUMENTS_FOUND",
			Message:   "No documents found for this proposal",
		})
		return
	}

	// Transform to response format
	response := make([]DocumentUploadResponse, len(documents))
	for i, doc := range documents {
		response[i] = DocumentUploadResponse{
			DocID:        doc.DocID,
			BundleID:     doc.BundleID,
			DocumentType: doc.DocumentType,
			Status:       doc.Status,
			OCRStatus:    doc.OCRStatus,
			UploadedBy:   doc.UploadedBy,
			UploadedAt:   doc.UploadedAt,
		}
	}

	c.JSON(http.StatusOK, response)
}