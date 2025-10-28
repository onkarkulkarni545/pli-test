package routes

import (
	"nbf-api/internal/api/handlers"
	"nbf-api/internal/api/middleware"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetupRoutes(router *gin.Engine, h *handlers.Handlers) {
	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy"})
	})

	// Swagger documentation
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// API v1 routes
	v1 := router.Group("/nbf")
	{
		// Apply JWT authentication to all API routes
		v1.Use(middleware.JWTAuth(h.Config.JWTSecret))

		// Quote module routes
		quoteRoutes := v1.Group("/quote")
		{
			quoteRoutes.GET("/products/types", h.Quote.GetProductTypes)
			quoteRoutes.GET("/products/:productType/names", h.Quote.GetProductNames)
			quoteRoutes.POST("/calculate", h.Quote.CalculatePremium)
		}

		// Indexing module routes
		indexingRoutes := v1.Group("/indexing")
		{
			// Office hierarchy
			indexingRoutes.GET("/offices/circles", h.Indexing.GetCircles)
			indexingRoutes.GET("/offices/circles/:circleCode/hos", h.Indexing.GetHeadOffices)
			indexingRoutes.GET("/offices/hos/:hoCode/pos", h.Indexing.GetPostOffices)

			// Application management
			indexingRoutes.POST("/application", h.Indexing.CreateApplication)
			indexingRoutes.GET("/applications/search", h.Indexing.SearchApplications)

			// Requirements management
			indexingRoutes.GET("/requirements/types", h.Indexing.GetDocumentTypes)
			indexingRoutes.POST("/applications/:applicationId/requirements", h.Indexing.AddRequirement)
		}

		// Data Entry module routes
		dataEntryRoutes := v1.Group("/data-entry")
		{
			dataEntryRoutes.GET("/pending", h.DataEntry.GetPendingProposals)
			dataEntryRoutes.POST("/reserve", h.DataEntry.ReserveProposal)

			// Application data entry endpoints
			appRoutes := dataEntryRoutes.Group("/application/:applicationId")
			{
				appRoutes.PUT("/insured-details", h.DataEntry.UpdateInsuredDetails)
				appRoutes.PUT("/address", h.DataEntry.UpdateAddressDetails)
				appRoutes.GET("/status", h.DataEntry.GetApplicationStatus)
				appRoutes.GET("/completion-status", h.DataEntry.GetCompletionStatus)
			}
		}

		// Quality Check module routes
		qualityCheckRoutes := v1.Group("/quality-check")
		{
			qualityCheckRoutes.GET("/pending", h.QualityCheck.GetPendingQualityChecks)

			// Application quality check endpoints
			appRoutes := qualityCheckRoutes.Group("/application/:applicationId")
			{
				appRoutes.POST("/verify", h.QualityCheck.VerifyProposal)
				appRoutes.POST("/nigos", h.QualityCheck.AddNIGO)
				appRoutes.PUT("/nigos/:nigoId/resolve", h.QualityCheck.ResolveNIGO)
				appRoutes.GET("/nigos/open", h.QualityCheck.GetOpenNIGOs)
				appRoutes.POST("/certify", h.QualityCheck.CertifyProposal)
			}
		}

		// Approval module routes
		approvalRoutes := v1.Group("/approval")
		{
			approvalRoutes.GET("/pending", h.Approval.GetPendingApprovals)
			approvalRoutes.GET("/levels", h.Approval.GetApprovalLevels)

			// Application approval endpoints
			appRoutes := approvalRoutes.Group("/application/:applicationId")
			{
				appRoutes.POST("/approve", h.Approval.ApproveProposal)
				appRoutes.POST("/reject", h.Approval.RejectProposal)
			}
		}

		// ECMS module routes
		ecmsRoutes := v1.Group("")
		{
			// Bundle management
			ecmsRoutes.POST("/bundles", h.ECMS.RegisterBundle)
			ecmsRoutes.GET("/bundles/:bundleId", h.ECMS.GetBundle)
			ecmsRoutes.POST("/bundles/:bundleId/documents", h.ECMS.UploadDocument)

			// Document management
			ecmsRoutes.POST("/documents/:docId/ocr", h.ECMS.SubmitOCRData)
			ecmsRoutes.POST("/documents/:docId/tag", h.ECMS.TagDocument)

			// Proposal documents
			ecmsRoutes.GET("/proposals/:proposalNo/documents", h.ECMS.GetProposalDocuments)
		}
	}
}