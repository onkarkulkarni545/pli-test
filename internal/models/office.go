package models

// Circle represents postal circles
type Circle struct {
	BaseModel
	CircleCode string `json:"circleCode" gorm:"uniqueIndex;not null"`
	CircleName string `json:"circleName" gorm:"not null"`
	Status     string `json:"status" gorm:"default:'ACTIVE'"`
	
	// Relationships
	HeadOffices []HeadOffice `json:"headOffices,omitempty" gorm:"foreignKey:CircleCode;references:CircleCode"`
}

// HeadOffice represents head offices under circles
type HeadOffice struct {
	BaseModel
	HOCode     string `json:"hoCode" gorm:"uniqueIndex;not null"`
	HOName     string `json:"hoName" gorm:"not null"`
	CircleCode string `json:"circleCode" gorm:"not null"`
	Status     string `json:"status" gorm:"default:'ACTIVE'"`
	
	// Relationships
	Circle      Circle       `json:"circle,omitempty" gorm:"foreignKey:CircleCode;references:CircleCode"`
	PostOffices []PostOffice `json:"postOffices,omitempty" gorm:"foreignKey:HOCode;references:HOCode"`
}

// PostOffice represents post offices under head offices
type PostOffice struct {
	BaseModel
	POCode string `json:"poCode" gorm:"uniqueIndex;not null"`
	POName string `json:"poName" gorm:"not null"`
	HOCode string `json:"hoCode" gorm:"not null"`
	Status string `json:"status" gorm:"default:'ACTIVE'"`
	
	// Relationships
	HeadOffice HeadOffice `json:"headOffice,omitempty" gorm:"foreignKey:HOCode;references:HOCode"`
}