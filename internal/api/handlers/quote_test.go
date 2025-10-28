package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"nbf-api/internal/models"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB() *gorm.DB {
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	
	// Auto-migrate test tables
	db.AutoMigrate(&models.ProductType{}, &models.Product{})
	
	// Insert test data
	productType := models.ProductType{
		ProductType: "EA",
		ProductName: "Endowment Assurance",
		Status:      "ACTIVE",
	}
	db.Create(&productType)
	
	product := models.Product{
		ProductID:     1001,
		ProductName:   "Santosh - Endowment Assurance",
		ProductType:   "EA",
		MinSumAssured: 10000,
		MaxSumAssured: 500000,
		MinAge:        18,
		MaxAge:        55,
		Status:        "ACTIVE",
	}
	db.Create(&product)
	
	return db
}

func TestGetProductTypes(t *testing.T) {
	db := setupTestDB()
	handler := NewQuoteHandler(db)
	
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/products/types", handler.GetProductTypes)
	
	req, _ := http.NewRequest("GET", "/products/types", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
	
	var productTypes []models.ProductType
	err := json.Unmarshal(w.Body.Bytes(), &productTypes)
	assert.NoError(t, err)
	assert.Len(t, productTypes, 1)
	assert.Equal(t, "EA", productTypes[0].ProductType)
}

func TestCalculatePremium(t *testing.T) {
	db := setupTestDB()
	handler := NewQuoteHandler(db)
	
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/calculate", handler.CalculatePremium)
	
	request := PremiumCalculationRequest{
		ProductType: "EA",
		ProductName: "Santosh - Endowment Assurance",
		DateOfBirth: time.Date(1985, 7, 21, 0, 0, 0, 0, time.UTC),
		SumAssured:  20000,
		Frequency:   "M",
	}
	
	jsonData, _ := json.Marshal(request)
	req, _ := http.NewRequest("POST", "/calculate", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
	
	var response PremiumCalculationResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "Santosh - Endowment Assurance", response.PolicyName)
	assert.Equal(t, float64(20000), response.SumAssured)
	assert.Greater(t, response.Premiums.Monthly, float64(0))
}