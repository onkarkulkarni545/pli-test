package handlers

import (
	"fmt"
	"net/http"
	"nbf-api/internal/models"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type IndexingHandler struct {
	db *gorm.DB
}

func NewIndexingHandler(db *gorm.DB) *IndexingHandler {
	return &IndexingHandler{db: db}
}

// GetCircles godoc
// @Summary Get list of Circles
// @Description Fetches postal circles
// @Tags Indexing
// @Accept json
// @Produce json
// @Success 200 {array} models.Circle
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.InternalErrorResponse
// @Router /indexing/offices/circles [get]
// @Security BearerAuth
func (h *IndexingHandler) GetCircles(c *gin.Context) {
	var circles []models.Circle
	
	if err := h.db.Where("status = ?", "ACTIVE").Find(&circles).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.InternalErrorResponse{
			ErrorCode: "INTERNAL_ERROR",
			Message:   "Failed to fetch circles",
		})
		return
	}

	if len(circles) == 0 {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			ErrorCode: "NO_CIRCLES_FOUND",
			Message:   "No active postal circles available",
		})
		return
	}

	c.JSON(http.StatusOK, circles)
}

// GetHeadOffices godoc
// @Summary Get Head Offices for a Circle
// @Description Fetches Head Offices under the selected Circle
// @Tags Indexing
// @Accept json
// @Produce json
// @Param circleCode path string true "Circle code"
// @Success 200 {array} models.HeadOffice
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.InternalErrorResponse
// @Router /indexing/offices/circles/{circleCode}/hos [get]
// @Security BearerAuth
func (h *IndexingHandler) GetHeadOffices(c *gin.Context) {
	circleCode := c.Param("circleCode")
	
	var headOffices []models.HeadOffice
	
	if err := h.db.Where("circle_code = ? AND status = ?", circleCode, "ACTIVE").Find(&headOffices).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.InternalErrorResponse{
			ErrorCode: "INTERNAL_ERROR",
			Message:   "Failed to fetch head offices",
		})
		return
	}

	if len(headOffices) == 0 {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			ErrorCode: "CIRCLE_NOT_FOUND",
			Message:   fmt.Sprintf("Circle code '%s' not found or no head offices available", circleCode),
		})
		return
	}

	c.JSON(http.StatusOK, headOffices)
}

// GetPostOffices godoc
// @Summary Get Post Offices for a Head Office
// @Description Fetches Post Offices under the selected Head Office
// @Tags Indexing
// @Accept json
// @Produce json
// @Param hoCode path string true "Head Office code"
// @Success 200 {array} models.PostOffice
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.InternalErrorResponse
// @Router /indexing/offices/hos/{hoCode}/pos [get]
// @Security BearerAuth
func (h *IndexingHandler) GetPostOffices(c *gin.Context) {
	hoCode := c.Param("hoCode")
	
	var postOffices []models.PostOffice
	
	if err := h.db.Where("ho_code = ? AND status = ?", hoCode, "ACTIVE").Find(&postOffices).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.InternalErrorResponse{
			ErrorCode: "INTERNAL_ERROR",
			Message:   "Failed to fetch post offices",
		})
		return
	}

	if len(postOffices) == 0 {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			ErrorCode: "HO_NOT_FOUND",
			Message:   fmt.Sprintf("Head office code '%s' not found or no post offices available", hoCode),
		})
		return
	}

	c.JSON(http.StatusOK, postOffices)
}

type CreateApplicationRequest struct {
	ProductType             string    `json:"productType" binding:"required"`
	ProductName             string    `json:"productName" binding:"required"`
	ApplicationReceiptDate  time.Time `json:"applicationReceiptDate" binding:"required"`
	DateOfProposal          time.Time `json:"dateOfProposal" binding:"required"`
	DateOfDeclaration       *time.Time `json:"dateOfDeclaration,omitempty"`
	DateOfIndexing          *time.Time `json:"dateOfIndexing,omitempty"`
	POCode                  string    `json:"poCode" binding:"required"`
	FirstName               string    `json:"firstName" binding:"required,min=1,max=50"`
	LastName                string    `json:"lastName" binding:"required,min=1,max=50"`
	Gender                  *string   `json:"gender,omitempty"`
	IssueCircle             *string   `json:"issueCircle,omitempty"`
	IssueHO                 *string   `json:"issueHo,omitempty"`
	IssuePostOffice         *string   `json:"issuePostOffice,omitempty"`
	SumAssured              float64   `json:"sumAssured" binding:"required,min=10000"`
	PremiumCeasingAge       *int      `json:"premiumCeasingAge,omitempty"`
	PremiumFrequency        string    `json:"premiumFrequency" binding:"required,oneof=M Q H Y"`
}

type ApplicationCreationResponse struct {
	ApplicationID    string `json:"applicationId"`
	ServiceRequestID string `json:"serviceRequestId"`
	QueueName        string `json:"queueName"`
	AssignedTo       string `json:"assignedTo"`
	Message          string `json:"message"`
}

// CreateApplication godoc
// @Summary Create new application record
// @Description Inserts a new application and initiates workflow queueing
// @Tags Indexing
// @Accept json
// @Produce json
// @Param request body CreateApplicationRequest true "Application creation request"
// @Success 201 {object} ApplicationCreationResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 409 {object} models.ErrorResponse
// @Failure 422 {object} models.ErrorResponse
// @Failure 500 {object} models.InternalErrorResponse
// @Router /indexing/application [post]
// @Security BearerAuth
func (h *IndexingHandler) CreateApplication(c *gin.Context) {
	var req CreateApplicationRequest
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			ErrorCode: "VALIDATION_ERROR",
			Message:   "One or more validation errors occurred",
			Details:   []interface{}{err.Error()},
		})
		return
	}

	// Date validation
	if req.DateOfIndexing != nil && req.DateOfProposal.After(*req.DateOfIndexing) {
		c.JSON(http.StatusUnprocessableEntity, models.ErrorResponse{
			ErrorCode: "DATE_VALIDATION_ERROR",
			Message:   "Date of Proposal cannot be later than Date of Indexing",
		})
		return
	}

	// Generate application ID
	applicationID := fmt.Sprintf("APL%s%03d", time.Now().Format("20060102"), time.Now().Unix()%1000)

	// Check for duplicate
	var existingApp models.Application
	if err := h.db.Where("first_name = ? AND last_name = ? AND po_code = ?", 
		req.FirstName, req.LastName, req.POCode).First(&existingApp).Error; err == nil {
		c.JSON(http.StatusConflict, models.ErrorResponse{
			ErrorCode: "DUPLICATE_APPLICATION",
			Message:   "Application with similar details already exists",
		})
		return
	}

	// Create application
	application := models.Application{
		ApplicationID:          applicationID,
		ProductType:            req.ProductType,
		ProductName:            req.ProductName,
		ApplicationReceiptDate: req.ApplicationReceiptDate,
		DateOfProposal:         req.DateOfProposal,
		DateOfDeclaration:      req.DateOfDeclaration,
		DateOfIndexing:         req.DateOfIndexing,
		POCode:                 req.POCode,
		FirstName:              req.FirstName,
		LastName:               req.LastName,
		Gender:                 req.Gender,
		IssueCircle:            req.IssueCircle,
		IssueHO:                req.IssueHO,
		IssuePostOffice:        req.IssuePostOffice,
		SumAssured:             req.SumAssured,
		PremiumCeasingAge:      req.PremiumCeasingAge,
		PremiumFrequency:       req.PremiumFrequency,
		Status:                 "INDEXED",
	}

	if err := h.db.Create(&application).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.InternalErrorResponse{
			ErrorCode: "INTERNAL_ERROR",
			Message:   "Failed to create application",
		})
		return
	}

	response := ApplicationCreationResponse{
		ApplicationID:    applicationID,
		ServiceRequestID: fmt.Sprintf("SR%s", applicationID[3:]),
		QueueName:        "DATA_ENTRY_QUEUE",
		AssignedTo:       "DEO001",
		Message:          "Application created and queued for Data Entry",
	}

	c.JSON(http.StatusCreated, response)
}

// SearchApplications godoc
// @Summary Search existing applications
// @Description Search applications by various criteria
// @Tags Indexing
// @Accept json
// @Produce json
// @Param applicationId query string false "Application ID"
// @Param firstName query string false "First name"
// @Param lastName query string false "Last name"
// @Param poCode query string false "Post Office code"
// @Param status query string false "Application status"
// @Param fromDate query string false "From date"
// @Param toDate query string false "To date"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.InternalErrorResponse
// @Router /indexing/applications/search [get]
// @Security BearerAuth
func (h *IndexingHandler) SearchApplications(c *gin.Context) {
	query := h.db.Model(&models.Application{})

	// Apply filters
	if appID := c.Query("applicationId"); appID != "" {
		query = query.Where("application_id ILIKE ?", "%"+appID+"%")
	}
	if firstName := c.Query("firstName"); firstName != "" {
		query = query.Where("first_name ILIKE ?", "%"+firstName+"%")
	}
	if lastName := c.Query("lastName"); lastName != "" {
		query = query.Where("last_name ILIKE ?", "%"+lastName+"%")
	}
	if poCode := c.Query("poCode"); poCode != "" {
		query = query.Where("po_code = ?", poCode)
	}
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}
	if fromDate := c.Query("fromDate"); fromDate != "" {
		if date, err := time.Parse("2006-01-02", fromDate); err == nil {
			query = query.Where("created_at >= ?", date)
		}
	}
	if toDate := c.Query("toDate"); toDate != "" {
		if date, err := time.Parse("2006-01-02", toDate); err == nil {
			query = query.Where("created_at <= ?", date.Add(24*time.Hour))
		}
	}

	var applications []models.Application
	if err := query.Find(&applications).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.InternalErrorResponse{
			ErrorCode: "INTERNAL_ERROR",
			Message:   "Failed to search applications",
		})
		return
	}

	response := map[string]interface{}{
		"totalCount":   len(applications),
		"applications": applications,
	}

	c.JSON(http.StatusOK, response)
}

// GetDocumentTypes godoc
// @Summary Get list of document types for requirements
// @Description Fetches document types that can be marked as missing
// @Tags Indexing
// @Accept json
// @Produce json
// @Success 200 {array} models.DocumentType
// @Failure 500 {object} models.InternalErrorResponse
// @Router /indexing/requirements/types [get]
// @Security BearerAuth
func (h *IndexingHandler) GetDocumentTypes(c *gin.Context) {
	var docTypes []models.DocumentType
	
	if err := h.db.Find(&docTypes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.InternalErrorResponse{
			ErrorCode: "INTERNAL_ERROR",
			Message:   "Failed to fetch document types",
		})
		return
	}

	c.JSON(http.StatusOK, docTypes)
}

type AddRequirementRequest struct {
	DocTypeCode string     `json:"docTypeCode" binding:"required"`
	Reason      string     `json:"reason" binding:"required"`
	DueDate     *time.Time `json:"dueDate,omitempty"`
}

type RequirementResponse struct {
	RequirementID string `json:"requirementId"`
	ApplicationID string `json:"applicationId"`
	Message       string `json:"message"`
	Status        string `json:"status"`
}

// AddRequirement godoc
// @Summary Add missing requirement for an application
// @Description Mark a document as missing for an application
// @Tags Indexing
// @Accept json
// @Produce json
// @Param applicationId path string true "Application ID"
// @Param request body AddRequirementRequest true "Requirement request"
// @Success 201 {object} RequirementResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.InternalErrorResponse
// @Router /indexing/applications/{applicationId}/requirements [post]
// @Security BearerAuth
func (h *IndexingHandler) AddRequirement(c *gin.Context) {
	applicationID := c.Param("applicationId")
	
	var req AddRequirementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			ErrorCode: "VALIDATION_ERROR",
			Message:   "Invalid request parameters",
			Details:   []interface{}{err.Error()},
		})
		return
	}

	// Check if application exists
	var application models.Application
	if err := h.db.Where("application_id = ?", applicationID).First(&application).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			ErrorCode: "APPLICATION_NOT_FOUND",
			Message:   "Application not found",
		})
		return
	}

	// Check if document type exists
	var docType models.DocumentType
	if err := h.db.Where("doc_type_code = ?", req.DocTypeCode).First(&docType).Error; err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			ErrorCode: "INVALID_DOCUMENT_TYPE",
			Message:   "Document type code is invalid",
		})
		return
	}

	// Create requirement
	requirement := models.ApplicationRequirement{
		ApplicationID: applicationID,
		DocTypeCode:   req.DocTypeCode,
		Reason:        req.Reason,
		DueDate:       req.DueDate,
		Status:        "PENDING",
	}

	if err := h.db.Create(&requirement).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.InternalErrorResponse{
			ErrorCode: "INTERNAL_ERROR",
			Message:   "Failed to add requirement",
		})
		return
	}

	response := RequirementResponse{
		RequirementID: strconv.Itoa(int(requirement.ID)),
		ApplicationID: applicationID,
		Message:       "Missing requirement recorded",
		Status:        "PENDING",
	}

	c.JSON(http.StatusCreated, response)
}