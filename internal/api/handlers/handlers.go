package handlers

import (
	"nbf-api/config"

	"gorm.io/gorm"
)

type Handlers struct {
	DB     *gorm.DB
	Config *config.Config
	
	// Module handlers
	Quote       *QuoteHandler
	Indexing    *IndexingHandler
	DataEntry   *DataEntryHandler
	QualityCheck *QualityCheckHandler
	Approval    *ApprovalHandler
	ECMS        *ECMSHandler
}

func NewHandlers(db *gorm.DB, cfg *config.Config) *Handlers {
	return &Handlers{
		DB:           db,
		Config:       cfg,
		Quote:        NewQuoteHandler(db),
		Indexing:     NewIndexingHandler(db),
		DataEntry:    NewDataEntryHandler(db),
		QualityCheck: NewQualityCheckHandler(db),
		Approval:     NewApprovalHandler(db),
		ECMS:         NewECMSHandler(db),
	}
}