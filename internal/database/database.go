package database

import (
	"nbf-api/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Initialize(databaseURL string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, err
	}

	// Auto-migrate the schema
	err = db.AutoMigrate(
		&models.Application{},
		&models.Circle{},
		&models.HeadOffice{},
		&models.PostOffice{},
		&models.ProductType{},
		&models.Product{},
		&models.DocumentType{},
		&models.ApplicationRequirement{},
		&models.ApprovalLevel{},
		&models.NIGOItem{},
		&models.Bundle{},
		&models.DocumentMetadata{},
		&models.AuditEvent{},
	)
	if err != nil {
		return nil, err
	}

	return db, nil
}