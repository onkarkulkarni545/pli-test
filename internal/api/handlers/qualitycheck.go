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

type QualityCheckHandler struct {
	db *gorm.DB
}

func NewQualityCheckHandler(db *gorm.DB) *QualityCheckHandler {
	return &QualityCheckHandler{db: db}
}

// GetPendingQualityChecks godoc
// @Summary Get proposals for quality check
// @Description Returns proposals ready for quality verification
// @Tags Quality Check
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(20)
// @Param assignedTo query string false "Filter by assigned quality checker"
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.InternalErrorResponse
// @Router /quality-check/pending [get]
// @Security BearerAuth
func (h *QualityCheckHandler) GetPendingQualityChecks(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
	assignedTo := c.Query("assignedTo")
	
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize

	query := h.db.Model(&models.Application{}).Where("status = ?", "DATA_ENTRY_COMPLETED")
	
	if assignedTo != "" {
		query = query.Where("allocated_to = ?", assignedTo)
	}

	var applications []models.Application
	var totalCount int64

	query.Count(&totalCount)
	
	if err := query.Offset(offset).Limit(pageSize).Find(&applications).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.InternalErrorResponse{
			ErrorCode: "INTERNAL_ERROR",
			Message:   "Failed to fetch pending quality checks",
		})
		return
	}

	if len(applications) == 0 {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			ErrorCode: "NO_PENDING_QC",
			Message:   "No proposals available for quality check",
		})
		return
	}

	// Transform to response format
	proposals := make([]map[string]interface{}, len(applications))
	for i, app := range applications {
		proposals[i] = map[string]interface{}{
			"applicationId":       app.ApplicationID,
			"firstName":           app.FirstName,
			"lastName":            app.LastName,
			"productName":         app.ProductName,
			"sumAssured":          app.SumAssured,
			"dataEntryCompleted":  app.DataEntryCompletionTime,
			"assignedTo":          app.AllocatedTo,
			"priority":            "MEDIUM",
		}
	}

	response := map[string]interface{}{
		"totalCount": totalCount,
		"page":       page,
		"pageSize":   pageSize,
		"proposals":  proposals,
	}

	c.JSON(http.StatusOK, response)
}

type VerifyProposalRequest struct {
	VerifiedBy               string   `json:"verifiedBy" binding:"required"`
	VerificationStatus       string   `json:"verificationStatus" binding:"required,oneof=PASSED FAILED"`
	VerificationNotes        *string  `json:"verificationNotes,omitempty"`
	IssuesFound              []string `json:"issuesFound,omitempty"`
	DataAccuracyScore        *int     `json:"dataAccuracyScore,omitempty"`
	DocumentVerificationScore *int    `json:"documentVerificationScore,omitempty"`
	OverallScore             *int     `json:"overallScore,omitempty"`
}

type VerificationResponse struct {
	ApplicationID      string    `json:"applicationId"`
	VerificationStatus string    `json:"verificationStatus"`
	VerifiedBy         string    `json:"verifiedBy"`
	VerificationDate   time.Time `json:"verificationDate"`
	Message            string    `json:"message"`
	NextSteps          []string  `json:"nextSteps"`
}

// VerifyProposal godoc
// @Summary Verify proposal details
// @Description Quality checker verifies proposal information
// @Tags Quality Check
// @Accept json
// @Produce json
// @Param applicationId path string true "Application ID"
// @Param request body VerifyProposalRequest true "Verification request"
// @Success 200 {object} VerificationResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.InternalErrorResponse
// @Router /quality-check/application/{applicationId}/verify [post]
// @Security BearerAuth
func (h *QualityCheckHandler) VerifyProposal(c *gin.Context) {
	applicationID := c.Param("applicationId")
	
	var req VerifyProposalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			ErrorCode: "VALIDATION_ERROR",
			Message:   "Invalid request parameters",
			Details:   []interface{}{err.Error()},
		})
		return
	}

	// Find application
	var application models.Application
	if err := h.db.Where("application_id = ?", applicationID).First(&application).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			ErrorCode: "APPLICATION_NOT_FOUND",
			Message:   "Application not found for verification",
		})
		return
	}

	// Update verification details
	now := time.Now()
	application.QualityVerifiedBy = &req.VerifiedBy
	application.QualityVerificationTime = &now
	
	if req.VerificationStatus == "PASSED" {
		application.Status = "QUALITY_CHECK_PASSED"
	} else {
		application.Status = "QUALITY_CHECK_FAILED"
	}

	if err := h.db.Save(&application).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.InternalErrorResponse{
			ErrorCode: "INTERNAL_ERROR",
			Message:   "Failed to save verification details",
		})
		return
	}

	nextSteps := []string{"Proceed to certification"}
	if req.VerificationStatus == "FAILED" {
		nextSteps = []string{"Resolve quality issues", "Re-verify"}
	}

	response := VerificationResponse{
		ApplicationID:      applicationID,
		VerificationStatus: req.VerificationStatus,
		VerifiedBy:         req.VerifiedBy,
		VerificationDate:   now,
		Message:            "Quality verification completed",
		NextSteps:          nextSteps,
	}

	c.JSON(http.StatusOK, response)
}

type AddNIGORequest struct {
	NIGOType    string  `json:"nigoType" binding:"required"`
	Description string  `json:"description" binding:"required,max=1000"`
	RaisedBy    string  `json:"raisedBy" binding:"required"`
	Priority    *string `json:"priority,omitempty"`
	DueDate     *string `json:"dueDate,omitempty"`
	AssignedTo  *string `json:"assignedTo,omitempty"`
	Category    *string `json:"category,omitempty"`
	Severity    *string `json:"severity,omitempty"`
}

type NIGOResponse struct {
	NIGOId        string    `json:"nigoId"`
	ApplicationID string    `json:"applicationId"`
	NIGOType      string    `json:"nigoType"`
	Status        string    `json:"status"`
	CreatedDate   time.Time `json:"createdDate"`
	Message       string    `json:"message"`
}

// AddNIGO godoc
// @Summary Add NIGO (Not In Good Order) items
// @Description Add NIGO items for resolution
// @Tags Quality Check
// @Accept json
// @Produce json
// @Param applicationId path string true "Application ID"
// @Param request body AddNIGORequest true "NIGO request"
// @Success 201 {object} NIGOResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 409 {object} models.ErrorResponse
// @Failure 500 {object} models.InternalErrorResponse
// @Router /quality-check/application/{applicationId}/nigos [post]
// @Security BearerAuth
func (h *QualityCheckHandler) AddNIGO(c *gin.Context) {
	applicationID := c.Param("applicationId")
	
	var req AddNIGORequest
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
			Message:   "Application not found for NIGO creation",
		})
		return
	}

	// Check for duplicate NIGO
	var existingNIGO models.NIGOItem
	if err := h.db.Where("application_id = ? AND nigo_type = ? AND status = ?", 
		applicationID, req.NIGOType, "OPEN").First(&existingNIGO).Error; err == nil {
		c.JSON(http.StatusConflict, models.ErrorResponse{
			ErrorCode: "DUPLICATE_NIGO",
			Message:   "Similar NIGO already exists for this application",
		})
		return
	}

	// Generate NIGO ID
	nigoID := fmt.Sprintf("NIGO%s%03d", time.Now().Format("20060102"), time.Now().Unix()%1000)

	// Set defaults
	priority := "MEDIUM"
	if req.Priority != nil {
		priority = *req.Priority
	}
	
	category := "DATA_QUALITY"
	if req.Category != nil {
		category = *req.Category
	}
	
	severity := "MODERATE"
	if req.Severity != nil {
		severity = *req.Severity
	}

	// Create NIGO item
	nigo := models.NIGOItem{
		NIGOId:        nigoID,
		ApplicationID: applicationID,
		NIGOType:      req.NIGOType,
		Description:   req.Description,
		RaisedBy:      req.RaisedBy,
		Priority:      priority,
		DueDate:       req.DueDate,
		AssignedTo:    req.AssignedTo,
		Category:      category,
		Severity:      severity,
		Status:        "OPEN",
	}

	if err := h.db.Create(&nigo).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.InternalErrorResponse{
			ErrorCode: "INTERNAL_ERROR",
			Message:   "Failed to create NIGO item",
		})
		return
	}

	response := NIGOResponse{
		NIGOId:        nigoID,
		ApplicationID: applicationID,
		NIGOType:      req.NIGOType,
		Status:        "OPEN",
		CreatedDate:   time.Now(),
		Message:       "NIGO item added successfully",
	}

	c.JSON(http.StatusCreated, response)
}

type ResolveNIGORequest struct {
	ResolvedBy         string  `json:"resolvedBy" binding:"required"`
	ResolutionStatus   string  `json:"resolutionStatus" binding:"required,oneof=RESOLVED REJECTED DUPLICATE WONT_FIX"`
	ResolutionNotes    *string `json:"resolutionNotes,omitempty"`
	ResolutionDate     *string `json:"resolutionDate,omitempty"`
	AttachedDocuments  []string `json:"attachedDocuments,omitempty"`
}

type NIGOResolutionResponse struct {
	NIGOId           string    `json:"nigoId"`
	ApplicationID    string    `json:"applicationId"`
	ResolutionStatus string    `json:"resolutionStatus"`
	ResolvedBy       string    `json:"resolvedBy"`
	ResolutionDate   time.Time `json:"resolutionDate"`
	Message          string    `json:"message"`
}

// ResolveNIGO godoc
// @Summary Resolve a NIGO item
// @Description Mark a NIGO item as resolved
// @Tags Quality Check
// @Accept json
// @Produce json
// @Param applicationId path string true "Application ID"
// @Param nigoId path string true "NIGO ID"
// @Param request body ResolveNIGORequest true "Resolution request"
// @Success 200 {object} NIGOResolutionResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.InternalErrorResponse
// @Router /quality-check/application/{applicationId}/nigos/{nigoId}/resolve [put]
// @Security BearerAuth
func (h *QualityCheckHandler) ResolveNIGO(c *gin.Context) {
	applicationID := c.Param("applicationId")
	nigoID := c.Param("nigoId")
	
	var req ResolveNIGORequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			ErrorCode: "VALIDATION_ERROR",
			Message:   "Invalid request parameters",
			Details:   []interface{}{err.Error()},
		})
		return
	}

	// Find NIGO item
	var nigo models.NIGOItem
	if err := h.db.Where("nigo_id = ? AND application_id = ?", nigoID, applicationID).First(&nigo).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			ErrorCode: "NIGO_NOT_FOUND",
			Message:   "NIGO item not found",
		})
		return
	}

	if nigo.Status != "OPEN" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			ErrorCode: "INVALID_RESOLUTION",
			Message:   "NIGO resolution is not valid",
		})
		return
	}

	// Update NIGO resolution
	now := time.Now()
	resolutionDate := now.Format("2006-01-02")
	
	nigo.ResolvedBy = &req.ResolvedBy
	nigo.ResolutionStatus = &req.ResolutionStatus
	nigo.ResolutionNotes = req.ResolutionNotes
	nigo.ResolutionDate = &resolutionDate
	nigo.Status = "CLOSED"

	if err := h.db.Save(&nigo).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.InternalErrorResponse{
			ErrorCode: "INTERNAL_ERROR",
			Message:   "Failed to resolve NIGO item",
		})
		return
	}

	response := NIGOResolutionResponse{
		NIGOId:           nigoID,
		ApplicationID:    applicationID,
		ResolutionStatus: req.ResolutionStatus,
		ResolvedBy:       req.ResolvedBy,
		ResolutionDate:   now,
		Message:          "NIGO item resolved successfully",
	}

	c.JSON(http.StatusOK, response)
}

// GetOpenNIGOs godoc
// @Summary Get open NIGO items for an application
// @Description Retrieve all open NIGO items for a specific application
// @Tags Quality Check
// @Accept json
// @Produce json
// @Param applicationId path string true "Application ID"
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.InternalErrorResponse
// @Router /quality-check/application/{applicationId}/nigos/open [get]
// @Security BearerAuth
func (h *QualityCheckHandler) GetOpenNIGOs(c *gin.Context) {
	applicationID := c.Param("applicationId")
	
	// Check if application exists
	var application models.Application
	if err := h.db.Where("application_id = ?", applicationID).First(&application).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			ErrorCode: "APPLICATION_NOT_FOUND",
			Message:   "Application not found",
		})
		return
	}

	var nigos []models.NIGOItem
	if err := h.db.Where("application_id = ? AND status = ?", applicationID, "OPEN").Find(&nigos).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.InternalErrorResponse{
			ErrorCode: "INTERNAL_ERROR",
			Message:   "Failed to fetch NIGO items",
		})
		return
	}

	// Transform to response format
	nigoItems := make([]map[string]interface{}, len(nigos))
	for i, nigo := range nigos {
		nigoItems[i] = map[string]interface{}{
			"nigoId":      nigo.NIGOId,
			"nigoType":    nigo.NIGOType,
			"description": nigo.Description,
			"priority":    nigo.Priority,
			"severity":    nigo.Severity,
			"createdDate": nigo.CreatedAt,
			"dueDate":     nigo.DueDate,
			"assignedTo":  nigo.AssignedTo,
		}
	}

	response := map[string]interface{}{
		"applicationId":   applicationID,
		"totalOpenNigos":  len(nigos),
		"nigos":          nigoItems,
	}

	c.JSON(http.StatusOK, response)
}

type CertifyProposalRequest struct {
	CertifiedBy         string  `json:"certifiedBy" binding:"required"`
	CertificationStatus string  `json:"certificationStatus" binding:"required,oneof=CERTIFIED REJECTED"`
	CertificationNotes  *string `json:"certificationNotes,omitempty"`
	NextAction          *string `json:"nextAction,omitempty"`
	QualityScore        *int    `json:"qualityScore,omitempty"`
	AuditTrailRequired  *bool   `json:"auditTrailRequired,omitempty"`
}

type CertificationResponse struct {
	ApplicationID        string    `json:"applicationId"`
	CertificationStatus  string    `json:"certificationStatus"`
	CertifiedBy          string    `json:"certifiedBy"`
	CertificationDate    time.Time `json:"certificationDate"`
	Message              string    `json:"message"`
	NextQueue            string    `json:"nextQueue"`
}

// CertifyProposal godoc
// @Summary Certify proposal quality
// @Description Certify proposal as quality checked
// @Tags Quality Check
// @Accept json
// @Produce json
// @Param applicationId path string true "Application ID"
// @Param request body CertifyProposalRequest true "Certification request"
// @Success 200 {object} CertificationResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.InternalErrorResponse
// @Router /quality-check/application/{applicationId}/certify [post]
// @Security BearerAuth
func (h *QualityCheckHandler) CertifyProposal(c *gin.Context) {
	applicationID := c.Param("applicationId")
	
	var req CertifyProposalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			ErrorCode: "VALIDATION_ERROR",
			Message:   "Invalid request parameters",
			Details:   []interface{}{err.Error()},
		})
		return
	}

	// Find application
	var application models.Application
	if err := h.db.Where("application_id = ?", applicationID).First(&application).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			ErrorCode: "APPLICATION_NOT_FOUND",
			Message:   "Application not found for certification",
		})
		return
	}

	// Check for pending NIGOs
	var openNIGOCount int64
	h.db.Model(&models.NIGOItem{}).Where("application_id = ? AND status = ?", applicationID, "OPEN").Count(&openNIGOCount)
	
	if openNIGOCount > 0 {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			ErrorCode: "PENDING_NIGOS",
			Message:   "Cannot certify - pending NIGO items exist",
		})
		return
	}

	// Update certification details
	now := time.Now()
	application.QualityCertifiedBy = &req.CertifiedBy
	application.QualityCertificationTime = &now
	
	if req.CertificationStatus == "CERTIFIED" {
		application.Status = "QUALITY_CERTIFIED"
	} else {
		application.Status = "QUALITY_REJECTED"
	}

	if err := h.db.Save(&application).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.InternalErrorResponse{
			ErrorCode: "INTERNAL_ERROR",
			Message:   "Failed to save certification details",
		})
		return
	}

	nextQueue := "APPROVAL_QUEUE"
	if req.CertificationStatus == "REJECTED" {
		nextQueue = "DATA_ENTRY_QUEUE"
	}

	response := CertificationResponse{
		ApplicationID:       applicationID,
		CertificationStatus: req.CertificationStatus,
		CertifiedBy:         req.CertifiedBy,
		CertificationDate:   now,
		Message:             "Proposal quality certified successfully",
		NextQueue:           nextQueue,
	}

	c.JSON(http.StatusOK, response)
}