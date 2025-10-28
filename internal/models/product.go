package models

// ProductType represents product types
type ProductType struct {
	BaseModel
	ProductType string `json:"productType" gorm:"uniqueIndex;not null"`
	ProductName string `json:"productName" gorm:"not null"`
	Description string `json:"description"`
	Status      string `json:"status" gorm:"default:'ACTIVE'"`
	
	// Relationships
	Products []Product `json:"products,omitempty" gorm:"foreignKey:ProductType;references:ProductType"`
}

// Product represents individual products under product types
type Product struct {
	BaseModel
	ProductID     int     `json:"productId" gorm:"uniqueIndex;not null"`
	ProductName   string  `json:"productName" gorm:"not null"`
	ProductType   string  `json:"productType" gorm:"not null"`
	Description   string  `json:"description"`
	TermRange     string  `json:"termRange"`
	MinSumAssured float64 `json:"minSumAssured"`
	MaxSumAssured float64 `json:"maxSumAssured"`
	MinAge        int     `json:"minAge"`
	MaxAge        int     `json:"maxAge"`
	Status        string  `json:"status" gorm:"default:'ACTIVE'"`
	
	// Relationships
	ProductTypeRef ProductType `json:"productTypeRef,omitempty" gorm:"foreignKey:ProductType;references:ProductType"`
}

// DocumentType represents document types for requirements
type DocumentType struct {
	BaseModel
	DocTypeCode string `json:"docTypeCode" gorm:"uniqueIndex;not null"`
	DocTypeName string `json:"docTypeName" gorm:"not null"`
	Mandatory   bool   `json:"mandatory" gorm:"default:false"`
	Description string `json:"description"`
}