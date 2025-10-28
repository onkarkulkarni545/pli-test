package handlers

import (
	"net/http"
	"nbf-api/internal/models"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type QuoteHandler struct {
	db *gorm.DB
}

func NewQuoteHandler(db *gorm.DB) *QuoteHandler {
	return &QuoteHandler{db: db}
}

// GetProductTypes godoc
// @Summary Get list of Product Types
// @Description Fetches all active product types
// @Tags Quote
// @Accept json
// @Produce json
// @Success 200 {array} models.ProductType
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.InternalErrorResponse
// @Router /quote/products/types [get]
// @Security BearerAuth
func (h *QuoteHandler) GetProductTypes(c *gin.Context) {
	var productTypes []models.ProductType
	
	if err := h.db.Where("status = ?", "ACTIVE").Find(&productTypes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.InternalErrorResponse{
			ErrorCode: "INTERNAL_ERROR",
			Message:   "Failed to fetch product types",
		})
		return
	}

	if len(productTypes) == 0 {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			ErrorCode: "NO_PRODUCT_TYPES_FOUND",
			Message:   "No active product types available",
		})
		return
	}

	c.JSON(http.StatusOK, productTypes)
}

// GetProductNames godoc
// @Summary Get Product Names for a given Product Type
// @Description Returns all products under a selected product type
// @Tags Quote
// @Accept json
// @Produce json
// @Param productType path string true "Product type code"
// @Success 200 {array} models.Product
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.InternalErrorResponse
// @Router /quote/products/{productType}/names [get]
// @Security BearerAuth
func (h *QuoteHandler) GetProductNames(c *gin.Context) {
	productType := c.Param("productType")
	
	if len(productType) < 2 || len(productType) > 4 {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			ErrorCode: "VALIDATION_ERROR",
			Message:   "Product type must be 2-4 characters long",
		})
		return
	}

	var products []models.Product
	
	if err := h.db.Where("product_type = ? AND status = ?", productType, "ACTIVE").Find(&products).Error; err != nil {
		c.JSON(http.StatusInternalServerError, models.InternalErrorResponse{
			ErrorCode: "INTERNAL_ERROR",
			Message:   "Failed to fetch products",
		})
		return
	}

	if len(products) == 0 {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			ErrorCode: "PRODUCT_TYPE_NOT_FOUND",
			Message:   "Product type not found or no active products available",
		})
		return
	}

	c.JSON(http.StatusOK, products)
}

type PremiumCalculationRequest struct {
	ProductType string    `json:"productType" binding:"required,min=2,max=4"`
	ProductName string    `json:"productName" binding:"required"`
	DateOfBirth time.Time `json:"dateOfBirth" binding:"required"`
	SumAssured  float64   `json:"sumAssured" binding:"required,min=10000,max=500000"`
	Frequency   string    `json:"frequency" binding:"required,oneof=M Q H Y"`
	AgeProofType *string  `json:"ageProofType,omitempty"`
	Gender      *string   `json:"gender,omitempty"`
}

type PremiumCalculationResponse struct {
	PolicyName    string  `json:"policyName"`
	SumAssured    float64 `json:"sumAssured"`
	AgeAtEntry    int     `json:"ageAtEntry"`
	AgeAtMaturity int     `json:"ageAtMaturity"`
	Premiums      struct {
		Monthly    float64 `json:"monthly"`
		Quarterly  float64 `json:"quarterly"`
		HalfYearly float64 `json:"halfYearly"`
		Yearly     float64 `json:"yearly"`
	} `json:"premiums"`
	RebateApplied float64 `json:"rebateApplied"`
	AgeProof      string  `json:"ageProof"`
}

// CalculatePremium godoc
// @Summary Calculate premium for a selected product
// @Description Calculates premium grid based on product type, age, and sum assured
// @Tags Quote
// @Accept json
// @Produce json
// @Param request body PremiumCalculationRequest true "Premium calculation request"
// @Success 200 {object} PremiumCalculationResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 422 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /quote/calculate [post]
// @Security BearerAuth
func (h *QuoteHandler) CalculatePremium(c *gin.Context) {
	var req PremiumCalculationRequest
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			ErrorCode: "VALIDATION_ERROR",
			Message:   "Invalid request parameters",
			Details:   []interface{}{err.Error()},
		})
		return
	}

	// Calculate age
	now := time.Now()
	ageAtEntry := now.Year() - req.DateOfBirth.Year()
	if now.YearDay() < req.DateOfBirth.YearDay() {
		ageAtEntry--
	}

	// Business validation
	if ageAtEntry < 18 || ageAtEntry > 65 {
		c.JSON(http.StatusUnprocessableEntity, models.ErrorResponse{
			ErrorCode: "BUSINESS_VALIDATION_ERROR",
			Message:   "Age must be between 18 and 65 years",
		})
		return
	}

	// Verify product exists
	var product models.Product
	if err := h.db.Where("product_type = ? AND product_name = ? AND status = ?", 
		req.ProductType, req.ProductName, "ACTIVE").First(&product).Error; err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			ErrorCode: "PRODUCT_NOT_FOUND",
			Message:   "Product not found",
		})
		return
	}

	// Simple premium calculation (in real implementation, this would use complex actuarial tables)
	basePremium := req.SumAssured * 0.05 // 5% of sum assured as base
	ageFactor := float64(ageAtEntry) * 0.01
	totalPremium := basePremium + (basePremium * ageFactor)

	response := PremiumCalculationResponse{
		PolicyName:    req.ProductName,
		SumAssured:    req.SumAssured,
		AgeAtEntry:    ageAtEntry,
		AgeAtMaturity: ageAtEntry + 25, // Assuming 25-year term
		RebateApplied: 1.0,
		AgeProof:      "Standard",
	}

	// Calculate premiums for different frequencies
	response.Premiums.Yearly = totalPremium
	response.Premiums.HalfYearly = totalPremium / 2 * 1.02  // 2% loading
	response.Premiums.Quarterly = totalPremium / 4 * 1.03   // 3% loading
	response.Premiums.Monthly = totalPremium / 12 * 1.05    // 5% loading

	c.JSON(http.StatusOK, response)
}