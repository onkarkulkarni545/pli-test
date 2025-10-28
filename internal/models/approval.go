package models

// ApprovalLevel represents approval levels and limits
type ApprovalLevel struct {
	BaseModel
	LevelCode         string  `json:"levelCode" gorm:"uniqueIndex;not null"`
	LevelName         string  `json:"levelName" gorm:"not null"`
	MinAmount         float64 `json:"minAmount"`
	MaxAmount         float64 `json:"maxAmount"`
	RequiredRole      string  `json:"requiredRole"`
	Description       string  `json:"description"`
	RiskCategories    string  `json:"riskCategories"` // JSON array as string
	AutoApproveEnabled bool   `json:"autoApproveEnabled" gorm:"default:false"`
}

// NIGOItem represents Not In Good Order items
type NIGOItem struct {
	BaseModel
	NIGOId          string `json:"nigoId" gorm:"uniqueIndex;not null"`
	ApplicationID   string `json:"applicationId" gorm:"not null"`
	NIGOType        string `json:"nigoType" gorm:"not null"`
	Description     string `json:"description" gorm:"not null"`
	RaisedBy        string `json:"raisedBy" gorm:"not null"`
	Priority        string `json:"priority" gorm:"default:'MEDIUM'"`
	DueDate         *string `json:"dueDate,omitempty"`
	AssignedTo      *string `json:"assignedTo,omitempty"`
	Category        string `json:"category" gorm:"default:'DATA_QUALITY'"`
	Severity        string `json:"severity" gorm:"default:'MODERATE'"`
	Status          string `json:"status" gorm:"default:'OPEN'"`
	ResolvedBy      *string `json:"resolvedBy,omitempty"`
	ResolutionStatus *string `json:"resolutionStatus,omitempty"`
	ResolutionNotes *string `json:"resolutionNotes,omitempty"`
	ResolutionDate  *string `json:"resolutionDate,omitempty"`
	
	// Relationships
	Application Application `json:"application,omitempty" gorm:"foreignKey:ApplicationID;references:ApplicationID"`
}