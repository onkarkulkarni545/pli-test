package handlers

import (
	"net/http"
	"nbf-api/internal/models"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type DataEntryHandler struct {
	db *gorm.DB
}

func NewDataEntryHandler(db *gorm.DB) *DataEntryHandler {
	return &DataEntryHandler{db: db}
}

// GetPendingProposals godoc
// @Summary Get list of indexed proposals for data entry
// @Description Returns proposals ready for data entry
// @Tags Data Entry
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(20)
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.InternalErrorResponse
// @Router /data-entry/pending [get]
// @Security BearerAuth
func (h *DataEntryHandler) GetPendingProposals(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
	
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize

	var applications []models.Application
	var totalCount int64

	// Get total count
	h.db.Model(&models.Application{}).Where("status = ?", "INDEXED").Count(&totalCount)

	// Get paginated results
	if err := h.db.Where("status = ?", "INDEXED").
		Offset(offset).Limit(pageSize).Find(&applications).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.InternalErrorResponse{
			ErrorCode: "INTERNAL_ERROR",
			Message:   "Failed to fetch pending proposals",
		})
		return
	}

	if len(applications) == 0 {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			ErrorCode: "NO_PENDING_PROPOSALS",
			Message:   "No proposals available for data entry",
		})
		return
	}

	response := map[string]interface{}{
		"totalCount": totalCount,
		"page":       page,
		"pageSize":   pageSize,
		"proposals":  applications,
	}

	c.JSON(http.StatusOK, response)
}

type ReservationRequest struct {
	ApplicationID string `json:"applicationId" binding:"required"`
	ReservedBy    string `json:"reservedBy" binding:"required"`
}

type ReservationResponse struct {
	ApplicationID   string    `json:"applicationId"`
	ReservedBy      string    `json:"reservedBy"`
	ReservationTime time.Time `json:"reservationTime"`
	ExpiryTime      time.Time `json:"expiryTime"`
	Message         string    `json:"message"`
}

// ReserveProposal godoc
// @Summary Reserve a proposal for data entry
// @Description Reserve a proposal to prevent concurrent edits
// @Tags Data Entry
// @Accept json
// @Produce json
// @Param request body ReservationRequest true "Reservation request"
// @Success 200 {object} ReservationResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 409 {object} models.ErrorResponse
// @Failure 500 {object} models.InternalErrorResponse
// @Router /data-entry/reserve [post]
// @Security BearerAuth
func (h *DataEntryHandler) ReserveProposal(c *gin.Context) {
	var req ReservationRequest
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			ErrorCode: "VALIDATION_ERROR",
			Message:   "Invalid request parameters",
			Details:   []interface{}{err.Error()},
		})
		return
	}

	// Check if application exists and is in correct status
	var application models.Application
	if err := h.db.Where("application_id = ?", req.ApplicationID).First(&application).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			ErrorCode: "APPLICATION_NOT_FOUND",
			Message:   "Application not found",
		})
		return
	}

	if application.Status != "INDEXED" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			ErrorCode: "PROPOSAL_NOT_AVAILABLE",
			Message:   "Proposal not in reservable state",
		})
		return
	}

	if application.ReservedBy != nil {
		c.JSON(http.StatusConflict, models.ErrorResponse{
			ErrorCode: "PROPOSAL_ALREADY_RESERVED",
			Message:   "Proposal is already reserved by another user",
		})
		return
	}

	// Reserve the proposal
	now := time.Now()
	expiry := now.Add(2 * time.Hour) // 2-hour reservation

	application.ReservedBy = &req.ReservedBy
	application.ReservationTime = &now
	application.ReservationExpiry = &expiry

	if err := h.db.Save(&application).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.InternalErrorResponse{
			ErrorCode: "INTERNAL_ERROR",
			Message:   "Failed to reserve proposal",
		})
		return
	}

	response := ReservationResponse{
		ApplicationID:   req.ApplicationID,
		ReservedBy:      req.ReservedBy,
		ReservationTime: now,
		ExpiryTime:      expiry,
		Message:         "Proposal reserved for data entry",
	}

	c.JSON(http.StatusOK, response)
}

type InsuredDetailsRequest struct {
	FirstName     string     `json:"firstName" binding:"required,min=1,max=50"`
	LastName      string     `json:"lastName" binding:"required,min=1,max=50"`
	MiddleName    *string    `json:"middleName,omitempty"`
	DateOfBirth   time.Time  `json:"dateOfBirth" binding:"required"`
	Gender        string     `json:"gender" binding:"required,oneof=M F O"`
	MaritalStatus *string    `json:"maritalStatus,omitempty"`
	FatherName    *string    `json:"fatherName,omitempty"`
	MotherName    *string    `json:"motherName,omitempty"`
	PANNumber     *string    `json:"panNumber,omitempty"`
	AadhaarNumber *string    `json:"aadhaarNumber,omitempty"`
}

type UpsertResponse struct {
	ApplicationID     string `json:"applicationId"`
	Operation         string `json:"operation"`
	Message           string `json:"message"`
	IsFirstSection    bool   `json:"isFirstSection"`
	CompletedSections int    `json:"completedSections"`
	TotalSections     int    `json:"totalSections"`
}

// UpdateInsuredDetails godoc
// @Summary Enter or update insured personal details
// @Description Insert or update insured personal information
// @Tags Data Entry
// @Accept json
// @Produce json
// @Param applicationId path string true "Application ID"
// @Param request body InsuredDetailsRequest true "Insured details"
// @Success 200 {object} UpsertResponse
// @Success 201 {object} UpsertResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.InternalErrorResponse
// @Router /data-entry/application/{applicationId}/insured-details [put]
// @Security BearerAuth
func (h *DataEntryHandler) UpdateInsuredDetails(c *gin.Context) {
	applicationID := c.Param("applicationId")
	
	var req InsuredDetailsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			ErrorCode: "VALIDATION_ERROR",
			Message:   "Invalid request parameters",
			Details:   []interface{}{err.Error()},
		})
		return
	}

	// Age validation
	age := time.Now().Year() - req.DateOfBirth.Year()
	if age < 18 || age > 65 {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			ErrorCode: "INVALID_DATE_OF_BIRTH",
			Message:   "Age must be between 18 and 65 years",
		})
		return
	}

	// Find application
	var application models.Application
	if err := h.db.Where("application_id = ?", applicationID).First(&application).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			ErrorCode: "APPLICATION_NOT_FOUND",
			Message:   "Application not found",
		})
		return
	}

	isFirstSection := application.FirstName == ""
	operation := "UPDATED"
	if isFirstSection {
		operation = "CREATED"
	}

	// Update insured details
	application.FirstName = req.FirstName
	application.LastName = req.LastName
	application.MiddleName = req.MiddleName
	application.DateOfBirth = &req.DateOfBirth
	application.Gender = &req.Gender
	application.MaritalStatus = req.MaritalStatus
	application.FatherName = req.FatherName
	application.MotherName = req.MotherName
	application.PANNumber = req.PANNumber
	application.AadhaarNumber = req.AadhaarNumber

	if err := h.db.Save(&application).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.InternalErrorResponse{
			ErrorCode: "INTERNAL_ERROR",
			Message:   "Failed to save insured details",
		})
		return
	}

	statusCode := http.StatusOK
	if operation == "CREATED" {
		statusCode = http.StatusCreated
	}

	response := UpsertResponse{
		ApplicationID:     applicationID,
		Operation:         operation,
		Message:           "Details saved successfully",
		IsFirstSection:    isFirstSection,
		CompletedSections: 1,
		TotalSections:     8,
	}

	c.JSON(statusCode, response)
}

type AddressDetailsRequest struct {
	AddressLine1   string  `json:"addressLine1" binding:"required,min=1,max=100"`
	AddressLine2   *string `json:"addressLine2,omitempty"`
	Landmark       *string `json:"landmark,omitempty"`
	City           string  `json:"city" binding:"required,min=1,max=50"`
	State          string  `json:"state" binding:"required,min=1,max=50"`
	Pincode        string  `json:"pincode" binding:"required,len=6"`
	AddressType    string  `json:"addressType" binding:"required,oneof=RESIDENTIAL OFFICE PERMANENT COMMUNICATION"`
	YearsAtAddress *int    `json:"yearsAtAddress,omitempty"`
}

// UpdateAddressDetails godoc
// @Summary Enter or update insured address details
// @Description Insert or update insured address information
// @Tags Data Entry
// @Accept json
// @Produce json
// @Param applicationId path string true "Application ID"
// @Param request body AddressDetailsRequest true "Address details"
// @Success 200 {object} UpsertResponse
// @Success 201 {object} UpsertResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.InternalErrorResponse
// @Router /data-entry/application/{applicationId}/address [put]
// @Security BearerAuth
func (h *DataEntryHandler) UpdateAddressDetails(c *gin.Context) {
	applicationID := c.Param("applicationId")
	
	var req AddressDetailsRequest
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
			Message:   "Application not found",
		})
		return
	}

	isFirstSection := application.AddressLine1 == nil
	operation := "UPDATED"
	if isFirstSection {
		operation = "CREATED"
	}

	// Update address details
	application.AddressLine1 = &req.AddressLine1
	application.AddressLine2 = req.AddressLine2
	application.Landmark = req.Landmark
	application.City = &req.City
	application.State = &req.State
	application.Pincode = &req.Pincode
	application.AddressType = &req.AddressType
	application.YearsAtAddress = req.YearsAtAddress

	if err := h.db.Save(&application).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.InternalErrorResponse{
			ErrorCode: "INTERNAL_ERROR",
			Message:   "Failed to save address details",
		})
		return
	}

	statusCode := http.StatusOK
	if operation == "CREATED" {
		statusCode = http.StatusCreated
	}

	response := UpsertResponse{
		ApplicationID:     applicationID,
		Operation:         operation,
		Message:           "Details saved successfully",
		IsFirstSection:    isFirstSection,
		CompletedSections: 2,
		TotalSections:     8,
	}

	c.JSON(statusCode, response)
}

// GetApplicationStatus godoc
// @Summary Get comprehensive data entry status
// @Description Retrieve all data entry information updated so far for an application
// @Tags Data Entry
// @Accept json
// @Produce json
// @Param applicationId path string true "Application ID"
// @Success 200 {object} models.Application
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.InternalErrorResponse
// @Router /data-entry/application/{applicationId}/status [get]
// @Security BearerAuth
func (h *DataEntryHandler) GetApplicationStatus(c *gin.Context) {
	applicationID := c.Param("applicationId")
	
	var application models.Application
	if err := h.db.Where("application_id = ?", applicationID).First(&application).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			ErrorCode: "APPLICATION_NOT_FOUND",
			Message:   "Application not found",
		})
		return
	}

	c.JSON(http.StatusOK, application)
}

type DataEntryCompletionStatus struct {
	ApplicationID         string            `json:"applicationId"`
	IsDataEntryCompleted  bool              `json:"isDataEntryCompleted"`
	CompletedSections     int               `json:"completedSections"`
	TotalSections         int               `json:"totalSections"`
	CompletionPercentage  float64           `json:"completionPercentage"`
	SectionStatus         map[string]bool   `json:"sectionStatus"`
	PendingSections       []string          `json:"pendingSections"`
	CanMarkComplete       bool              `json:"canMarkComplete"`
	MissingRequirements   []string          `json:"missingRequirements"`
}

// GetCompletionStatus godoc
// @Summary Check data entry completion status
// @Description Check if all data entry sections are completed for an application
// @Tags Data Entry
// @Accept json
// @Produce json
// @Param applicationId path string true "Application ID"
// @Success 200 {object} DataEntryCompletionStatus
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.InternalErrorResponse
// @Router /data-entry/application/{applicationId}/completion-status [get]
// @Security BearerAuth
func (h *DataEntryHandler) GetCompletionStatus(c *gin.Context) {
	applicationID := c.Param("applicationId")
	
	var application models.Application
	if err := h.db.Where("application_id = ?", applicationID).First(&application).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			ErrorCode: "APPLICATION_NOT_FOUND",
			Message:   "Application not found",
		})
		return
	}

	// Check completion status of each section
	sectionStatus := map[string]bool{
		"insuredDetails":   application.FirstName != "" && application.DateOfBirth != nil,
		"addressDetails":   application.AddressLine1 != nil && application.City != nil,
		"phoneDetails":     application.MobileNumber != nil,
		"proposerDetails":  application.ProposerType != nil,
		"employmentDetails": application.EmploymentType != nil,
		"nominationDetails": false, // Would need separate nominee table
		"medicalDetails":   application.Height != nil && application.Weight != nil,
		"goodOrderStatus":  application.GoodOrderStatus != nil,
	}

	completedCount := 0
	var pendingSections []string
	var missingRequirements []string

	for section, completed := range sectionStatus {
		if completed {
			completedCount++
		} else {
			pendingSections = append(pendingSections, section)
			missingRequirements = append(missingRequirements, section)
		}
	}

	totalSections := len(sectionStatus)
	completionPercentage := float64(completedCount) / float64(totalSections) * 100
	canMarkComplete := completedCount == totalSections

	response := DataEntryCompletionStatus{
		ApplicationID:        applicationID,
		IsDataEntryCompleted: canMarkComplete,
		CompletedSections:    completedCount,
		TotalSections:        totalSections,
		CompletionPercentage: completionPercentage,
		SectionStatus:        sectionStatus,
		PendingSections:      pendingSections,
		CanMarkComplete:      canMarkComplete,
		MissingRequirements:  missingRequirements,
	}

	c.JSON(http.StatusOK, response)
}