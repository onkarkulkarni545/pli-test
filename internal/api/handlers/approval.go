package handlers

import (
	"net/http"
	"nbf-api/internal/models"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ApprovalHandler struct {
	db *gorm.DB
}

func NewApprovalHandler(db *gorm.DB) *ApprovalHandler {
	return &ApprovalHandler{db: db}
}

// GetPendingApprovals godoc
// @Summary Get proposals for approval
// @Description Returns proposals ready for approval
// @Tags Approval
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(20)
// @Param approvalLevel query string false "Filter by approval level"
// @Param assignedTo query string false "Filter by assigned approver"
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.InternalErrorResponse
// @Router /approval/pending [get]
// @Security BearerAuth
func (h *ApprovalHandler) GetPendingApprovals(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
	approvalLevel := c.Query("approvalLevel")
	assignedTo := c.Query("assignedTo")
	
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize

	query := h.db.Model(&models.Application{}).Where("status = ?", "QUALITY_CERTIFIED")
	
	if approvalLevel != "" {
		// In real implementation, this would check against approval level requirements
		query = query.Where("sum_assured <= ?", getApprovalLimit(approvalLevel))
	}
	
	if assignedTo != "" {
		query = query.Where("allocated_to = ?", assignedTo)
	}

	var applications []models.Application
	var totalCount int64

	query.Count(&totalCount)
	
	if err := query.Offset(offset).Limit(pageSize).Find(&applications).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.InternalErrorResponse{
			ErrorCode: "INTERNAL_ERROR",
			Message:   "Failed to fetch pending approvals",
		})
		return
	}

	if len(applications) == 0 {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			ErrorCode: "NO_PENDING_APPROVALS",
			Message:   "No proposals available for approval",
		})
		return
	}

	// Transform to response format
	proposals := make([]map[string]interface{}, len(applications))
	for i, app := range applications {
		proposals[i] = map[string]interface{}{
			"applicationId":         app.ApplicationID,
			"firstName":             app.FirstName,
			"lastName":              app.LastName,
			"productName":           app.ProductName,
			"sumAssured":            app.SumAssured,
			"qualityCertifiedDate":  app.QualityCertificationTime,
			"approvalLevel":         determineApprovalLevel(app.SumAssured),
			"priority":              "MEDIUM",
			"riskCategory":          "LOW",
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

// GetApprovalLevels godoc
// @Summary Get approval levels information
// @Description Returns available approval levels and limits
// @Tags Approval
// @Accept json
// @Produce json
// @Success 200 {array} models.ApprovalLevel
// @Failure 500 {object} models.InternalErrorResponse
// @Router /approval/levels [get]
// @Security BearerAuth
func (h *ApprovalHandler) GetApprovalLevels(c *gin.Context) {
	var approvalLevels []models.ApprovalLevel
	
	if err := h.db.Find(&approvalLevels).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.InternalErrorResponse{
			ErrorCode: "INTERNAL_ERROR",
			Message:   "Failed to fetch approval levels",
		})
		return
	}

	c.JSON(http.StatusOK, approvalLevels)
}

type ApproveRequest struct {
	ApprovedBy          string    `json:"approvedBy" binding:"required"`
	ApprovalLevel       string    `json:"approvalLevel" binding:"required"`
	ApprovalNotes       *string   `json:"approvalNotes,omitempty"`
	NextLevel           *string   `json:"nextLevel,omitempty"`
	RiskAssessment      *string   `json:"riskAssessment,omitempty"`
	SpecialConditions   []string  `json:"specialConditions,omitempty"`
	PolicyEffectiveDate *time.Time `json:"policyEffectiveDate,omitempty"`
}

type ApprovalResponse struct {
	ApplicationID string    `json:"applicationId"`
	ApprovalStatus string   `json:"approvalStatus"`
	ApprovedBy     string   `json:"approvedBy"`
	ApprovalDate   time.Time `json:"approvalDate"`
	PolicyNumber   string   `json:"policyNumber"`
	Message        string   `json:"message"`
	NextSteps      []string `json:"nextSteps"`
}

// ApproveProposal godoc
// @Summary Approve a proposal
// @Description Approve the proposal and update application status
// @Tags Approval
// @Accept json
// @Produce json
// @Param applicationId path string true "Application ID"
// @Param request body ApproveRequest true "Approval request"
// @Success 200 {object} ApprovalResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 403 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 409 {object} models.ErrorResponse
// @Failure 500 {object} models.InternalErrorResponse
// @Router /approval/application/{applicationId}/approve [post]
// @Security BearerAuth
func (h *ApprovalHandler) ApproveProposal(c *gin.Context) {
	applicationID := c.Param("applicationId")
	
	var req ApproveRequest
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
			Message:   "Application not found for approval",
		})
		return
	}

	// Check if already approved
	if application.Status == "APPROVED" {
		c.JSON(http.StatusConflict, models.ErrorResponse{
			ErrorCode: "ALREADY_APPROVED",
			Message:   "Application already approved",
		})
		return
	}

	// Check approval limits
	approvalLimit := getApprovalLimit(req.ApprovalLevel)
	if application.SumAssured > approvalLimit {
		c.JSON(http.StatusForbidden, models.ErrorResponse{
			ErrorCode: "APPROVAL_LIMIT_EXCEEDED",
			Message:   "Sum assured exceeds your approval limit",
		})
		return
	}

	// Update approval details
	now := time.Now()
	policyNumber := "POL" + applicationID[3:] // Generate policy number from application ID
	
	application.ApprovedBy = &req.ApprovedBy
	application.ApprovalTime = &now
	application.Status = "APPROVED"

	if err := h.db.Save(&application).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.InternalErrorResponse{
			ErrorCode: "INTERNAL_ERROR",
			Message:   "Failed to save approval details",
		})
		return
	}

	response := ApprovalResponse{
		ApplicationID:  applicationID,
		ApprovalStatus: "APPROVED",
		ApprovedBy:     req.ApprovedBy,
		ApprovalDate:   now,
		PolicyNumber:   policyNumber,
		Message:        "Proposal approved successfully",
		NextSteps:      []string{"Policy issuance", "Customer notification"},
	}

	c.JSON(http.StatusOK, response)
}

type RejectRequest struct {
	RejectedBy           string   `json:"rejectedBy" binding:"required"`
	RejectionReason      string   `json:"rejectionReason" binding:"required"`
	RejectionDetails     *string  `json:"rejectionDetails,omitempty"`
	CanReapply           *bool    `json:"canReapply,omitempty"`
	ReapplyAfterDays     *int     `json:"reapplyAfterDays,omitempty"`
	RejectionCategory    *string  `json:"rejectionCategory,omitempty"`
	SupportingDocuments  []string `json:"supportingDocuments,omitempty"`
}

type RejectionResponse struct {
	ApplicationID                string    `json:"applicationId"`
	RejectionStatus              string    `json:"rejectionStatus"`
	RejectedBy                   string    `json:"rejectedBy"`
	RejectionDate                time.Time `json:"rejectionDate"`
	Message                      string    `json:"message"`
	CustomerNotificationRequired bool      `json:"customerNotificationRequired"`
}

// RejectProposal godoc
// @Summary Reject a proposal
// @Description Reject the proposal with reasons
// @Tags Approval
// @Accept json
// @Produce json
// @Param applicationId path string true "Application ID"
// @Param request body RejectRequest true "Rejection request"
// @Success 200 {object} RejectionResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 409 {object} models.ErrorResponse
// @Failure 422 {object} models.ErrorResponse
// @Failure 500 {object} models.InternalErrorResponse
// @Router /approval/application/{applicationId}/reject [post]
// @Security BearerAuth
func (h *ApprovalHandler) RejectProposal(c *gin.Context) {
	applicationID := c.Param("applicationId")
	
	var req RejectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			ErrorCode: "VALIDATION_ERROR",
			Message:   "Invalid request parameters",
			Details:   []interface{}{err.Error()},
		})
		return
	}

	// Validate rejection reason
	validReasons := []string{
		"INCOMPLETE_DOCUMENTATION", "DATA_INCONSISTENCIES", "UNDERWRITING_DECLINE",
		"MEDICAL_DECLINE", "FINANCIAL_DECLINE", "POLICY_RULES_VIOLATION", "OTHER",
	}
	
	isValidReason := false
	for _, reason := range validReasons {
		if req.RejectionReason == reason {
			isValidReason = true
			break
		}
	}
	
	if !isValidReason {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			ErrorCode: "INVALID_REJECTION_REASON",
			Message:   "Rejection reason is not valid",
		})
		return
	}

	// Find application
	var application models.Application
	if err := h.db.Where("application_id = ?", applicationID).First(&application).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			ErrorCode: "APPLICATION_NOT_FOUND",
			Message:   "Application not found for rejection",
		})
		return
	}

	// Check if already processed
	if application.Status == "APPROVED" || application.Status == "REJECTED" {
		c.JSON(http.StatusConflict, models.ErrorResponse{
			ErrorCode: "ALREADY_PROCESSED",
			Message:   "Application already processed",
		})
		return
	}

	// Update rejection details
	now := time.Now()
	application.Status = "REJECTED"
	// In a real implementation, you'd store rejection details in a separate table

	if err := h.db.Save(&application).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.InternalErrorResponse{
			ErrorCode: "INTERNAL_ERROR",
			Message:   "Failed to save rejection details",
		})
		return
	}

	response := RejectionResponse{
		ApplicationID:                applicationID,
		RejectionStatus:              "REJECTED",
		RejectedBy:                   req.RejectedBy,
		RejectionDate:                now,
		Message:                      "Proposal rejected successfully",
		CustomerNotificationRequired: true,
	}

	c.JSON(http.StatusOK, response)
}

// Helper functions
func getApprovalLimit(level string) float64 {
	limits := map[string]float64{
		"LEVEL_1": 100000,
		"LEVEL_2": 500000,
		"LEVEL_3": 1000000,
		"LEVEL_4": 5000000,
	}
	
	if limit, exists := limits[level]; exists {
		return limit
	}
	return 100000 // Default to LEVEL_1
}

func determineApprovalLevel(sumAssured float64) string {
	if sumAssured <= 100000 {
		return "LEVEL_1"
	} else if sumAssured <= 500000 {
		return "LEVEL_2"
	} else if sumAssured <= 1000000 {
		return "LEVEL_3"
	}
	return "LEVEL_4"
}