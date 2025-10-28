package models

import "time"

// Bundle represents document bundles from post offices
type Bundle struct {
	BaseModel
	BundleID    string    `json:"bundleId" gorm:"uniqueIndex;not null"`
	OfficeCode  string    `json:"officeCode" gorm:"not null"`
	BundleDate  time.Time `json:"bundleDate" gorm:"not null"`
	PacketNo    string    `json:"packetNo" gorm:"not null"`
	ReceivedAt  time.Time `json:"receivedAt" gorm:"autoCreateTime"`
	Status      string    `json:"status" gorm:"default:'Pending'"`
	
	// Relationships
	Documents []DocumentMetadata `json:"documents,omitempty" gorm:"foreignKey:BundleID;references:BundleID"`
}

// DocumentMetadata represents scanned documents
type DocumentMetadata struct {
	BaseModel
	DocID        string    `json:"docId" gorm:"uniqueIndex;not null"`
	BundleID     string    `json:"bundleId" gorm:"not null"`
	ProposalNo   *string   `json:"proposalNo,omitempty"`
	DocumentType string    `json:"documentType" gorm:"not null"`
	Status       string    `json:"status" gorm:"default:'Scanned'"`
	OCRStatus    string    `json:"ocrStatus" gorm:"default:'Pending'"`
	UploadedBy   string    `json:"uploadedBy" gorm:"not null"`
	UploadedAt   time.Time `json:"uploadedAt" gorm:"autoCreateTime"`
	VerifiedBy   *string   `json:"verifiedBy,omitempty"`
	VerifiedAt   *time.Time `json:"verifiedAt,omitempty"`
	
	// Relationships
	Bundle Bundle `json:"bundle,omitempty" gorm:"foreignKey:BundleID;references:BundleID"`
}

// AuditEvent represents audit trail for ECMS operations
type AuditEvent struct {
	BaseModel
	EventID    string    `json:"eventId" gorm:"uniqueIndex;not null"`
	Timestamp  time.Time `json:"timestamp" gorm:"autoCreateTime"`
	Action     string    `json:"action" gorm:"not null"`
	Actor      string    `json:"actor" gorm:"not null"`
	ProposalNo *string   `json:"proposalNo,omitempty"`
	DocumentID *string   `json:"documentId,omitempty"`
	Details    string    `json:"details"`
}