package models

import (
	"time"
)

// Application represents the main application entity
type Application struct {
	BaseModel
	ApplicationID           string    `json:"applicationId" gorm:"uniqueIndex;not null"`
	ProductType             string    `json:"productType" gorm:"not null"`
	ProductName             string    `json:"productName" gorm:"not null"`
	ApplicationReceiptDate  time.Time `json:"applicationReceiptDate" gorm:"not null"`
	DateOfProposal          time.Time `json:"dateOfProposal" gorm:"not null"`
	DateOfDeclaration       *time.Time `json:"dateOfDeclaration,omitempty"`
	DateOfIndexing          *time.Time `json:"dateOfIndexing,omitempty"`
	POCode                  string    `json:"poCode" gorm:"not null"`
	FirstName               string    `json:"firstName" gorm:"not null"`
	LastName                string    `json:"lastName" gorm:"not null"`
	MiddleName              *string   `json:"middleName,omitempty"`
	Gender                  *string   `json:"gender,omitempty"`
	DateOfBirth             *time.Time `json:"dateOfBirth,omitempty"`
	MaritalStatus           *string   `json:"maritalStatus,omitempty"`
	FatherName              *string   `json:"fatherName,omitempty"`
	MotherName              *string   `json:"motherName,omitempty"`
	PANNumber               *string   `json:"panNumber,omitempty"`
	AadhaarNumber           *string   `json:"aadhaarNumber,omitempty"`
	IssueCircle             *string   `json:"issueCircle,omitempty"`
	IssueHO                 *string   `json:"issueHo,omitempty"`
	IssuePostOffice         *string   `json:"issuePostOffice,omitempty"`
	SumAssured              float64   `json:"sumAssured" gorm:"not null"`
	PremiumCeasingAge       *int      `json:"premiumCeasingAge,omitempty"`
	PremiumFrequency        string    `json:"premiumFrequency" gorm:"not null"`
	Status                  string    `json:"status" gorm:"default:'INDEXED'"`
	
	// Address Details
	AddressLine1            *string   `json:"addressLine1,omitempty"`
	AddressLine2            *string   `json:"addressLine2,omitempty"`
	Landmark                *string   `json:"landmark,omitempty"`
	City                    *string   `json:"city,omitempty"`
	State                   *string   `json:"state,omitempty"`
	Pincode                 *string   `json:"pincode,omitempty"`
	AddressType             *string   `json:"addressType,omitempty"`
	YearsAtAddress          *int      `json:"yearsAtAddress,omitempty"`
	
	// Phone Details
	MobileNumber            *string   `json:"mobileNumber,omitempty"`
	AlternateMobile         *string   `json:"alternateMobile,omitempty"`
	Email                   *string   `json:"email,omitempty"`
	AlternateEmail          *string   `json:"alternateEmail,omitempty"`
	
	// Proposer Details
	ProposerType            *string   `json:"proposerType,omitempty"`
	ProposerFirstName       *string   `json:"proposerFirstName,omitempty"`
	ProposerLastName        *string   `json:"proposerLastName,omitempty"`
	ProposerRelationship    *string   `json:"proposerRelationship,omitempty"`
	ProposerDateOfBirth     *time.Time `json:"proposerDateOfBirth,omitempty"`
	ProposerOccupation      *string   `json:"proposerOccupation,omitempty"`
	ProposerAnnualIncome    *float64  `json:"proposerAnnualIncome,omitempty"`
	
	// Employment Details
	EmploymentType          *string   `json:"employmentType,omitempty"`
	Occupation              *string   `json:"occupation,omitempty"`
	OrganizationName        *string   `json:"organizationName,omitempty"`
	Designation             *string   `json:"designation,omitempty"`
	AnnualIncome            *float64  `json:"annualIncome,omitempty"`
	IncomeProofType         *string   `json:"incomeProofType,omitempty"`
	EmploymentSince         *time.Time `json:"employmentSince,omitempty"`
	
	// Medical Details
	Height                  *float64  `json:"height,omitempty"`
	Weight                  *float64  `json:"weight,omitempty"`
	MedicalStatus           *string   `json:"medicalStatus,omitempty"`
	ExistingConditions      *string   `json:"existingConditions,omitempty"`
	FamilyHistory           *string   `json:"familyHistory,omitempty"`
	SmokingHabit            *string   `json:"smokingHabit,omitempty"`
	AlcoholConsumption      *string   `json:"alcoholConsumption,omitempty"`
	LastMedicalCheckup      *time.Time `json:"lastMedicalCheckup,omitempty"`
	
	// Good Order Status
	GoodOrderStatus         *string   `json:"goodOrderStatus,omitempty"`
	GoodOrderReason         *string   `json:"goodOrderReason,omitempty"`
	GoodOrderUpdatedBy      *string   `json:"goodOrderUpdatedBy,omitempty"`
	
	// Workflow fields
	ReservedBy              *string   `json:"reservedBy,omitempty"`
	ReservationTime         *time.Time `json:"reservationTime,omitempty"`
	ReservationExpiry       *time.Time `json:"reservationExpiry,omitempty"`
	AllocatedTo             *string   `json:"allocatedTo,omitempty"`
	AllocationTime          *time.Time `json:"allocationTime,omitempty"`
	DataEntryCompletedBy    *string   `json:"dataEntryCompletedBy,omitempty"`
	DataEntryCompletionTime *time.Time `json:"dataEntryCompletionTime,omitempty"`
	QualityVerifiedBy       *string   `json:"qualityVerifiedBy,omitempty"`
	QualityVerificationTime *time.Time `json:"qualityVerificationTime,omitempty"`
	QualityCertifiedBy      *string   `json:"qualityCertifiedBy,omitempty"`
	QualityCertificationTime *time.Time `json:"qualityCertificationTime,omitempty"`
	ApprovedBy              *string   `json:"approvedBy,omitempty"`
	ApprovalTime            *time.Time `json:"approvalTime,omitempty"`
	
	// Relationships
	Requirements []ApplicationRequirement `json:"requirements,omitempty" gorm:"foreignKey:ApplicationID;references:ApplicationID"`
	NIGOItems    []NIGOItem              `json:"nigoItems,omitempty" gorm:"foreignKey:ApplicationID;references:ApplicationID"`
}

// ApplicationRequirement represents missing requirements for an application
type ApplicationRequirement struct {
	BaseModel
	ApplicationID string    `json:"applicationId" gorm:"not null"`
	DocTypeCode   string    `json:"docTypeCode" gorm:"not null"`
	Reason        string    `json:"reason" gorm:"not null"`
	DueDate       *time.Time `json:"dueDate,omitempty"`
	Status        string    `json:"status" gorm:"default:'PENDING'"`
}

// Nominee represents nomination details
type Nominee struct {
	NomineeName           string     `json:"nomineeName" validate:"required"`
	Relationship          string     `json:"relationship" validate:"required"`
	DateOfBirth           *time.Time `json:"dateOfBirth,omitempty"`
	SharePercentage       float64    `json:"sharePercentage" validate:"required,min=0,max=100"`
	GuardianName          *string    `json:"guardianName,omitempty"`
	GuardianRelationship  *string    `json:"guardianRelationship,omitempty"`
}