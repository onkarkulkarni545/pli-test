package models

import (
	"time"

	"gorm.io/gorm"
)

// BaseModel contains common fields for all models
type BaseModel struct {
	ID        uint           `json:"id" gorm:"primarykey"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

// ErrorResponse represents a standard error response
type ErrorResponse struct {
	ErrorCode string        `json:"errorCode"`
	Message   string        `json:"message"`
	Details   []interface{} `json:"details,omitempty"`
}

// InternalErrorResponse represents an internal server error
type InternalErrorResponse struct {
	ErrorCode   string `json:"errorCode"`
	Message     string `json:"message"`
	ReferenceID string `json:"referenceId,omitempty"`
}

// ValidationError represents a validation error detail
type ValidationError struct {
	Field string      `json:"field"`
	Issue string      `json:"issue"`
	Value interface{} `json:"value,omitempty"`
}