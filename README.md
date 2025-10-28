# NBF API - Postal Life Insurance New Business Flow

A comprehensive RESTful API built in Go using the Gin framework for managing the New Business Flow in Postal Life Insurance operations.

## Features

- **Quote Management**: Product selection and premium calculation
- **Application Indexing**: Office hierarchy and application creation
- **Data Entry**: Comprehensive proposal data management
- **Quality Check**: NIGO management and quality verification
- **Approval Workflow**: Multi-level approval process
- **ECMS Integration**: Document management and OCR processing

## Architecture

```
├── cmd/
│   └── server/          # Application entry point
├── config/              # Configuration management
├── internal/
│   ├── api/
│   │   ├── handlers/    # HTTP request handlers
│   │   ├── middleware/  # Custom middleware
│   │   └── routes/      # Route definitions
│   ├── database/        # Database connection and migrations
│   └── models/          # Data models and schemas
├── docs/                # Swagger documentation
└── scripts/             # Utility scripts
```

## Tech Stack

- **Framework**: Gin (Go HTTP web framework)
- **Database**: PostgreSQL with GORM ORM
- **Authentication**: JWT tokens
- **Documentation**: Swagger/OpenAPI 3.0
- **Containerization**: Docker & Docker Compose

## Getting Started

### Prerequisites

- Go 1.21 or higher
- PostgreSQL 12+
- Docker (optional)

### Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd nbf-api
```

2. Install dependencies:
```bash
make deps
```

3. Copy environment configuration:
```bash
cp .env.example .env
```

4. Update the `.env` file with your configuration.

### Running with Docker

1. Start the services:
```bash
make docker-run
```

2. The API will be available at `http://localhost:8080`

### Running Locally

1. Start PostgreSQL database

2. Run the application:
```bash
make run
```

## API Documentation

Once the server is running, access the Swagger documentation at:
- `http://localhost:8080/swagger/index.html`

## API Endpoints

### Quote Module
- `GET /nbf/quote/products/types` - Get product types
- `GET /nbf/quote/products/{productType}/names` - Get products by type
- `POST /nbf/quote/calculate` - Calculate premium

### Indexing Module
- `GET /nbf/indexing/offices/circles` - Get postal circles
- `GET /nbf/indexing/offices/circles/{circleCode}/hos` - Get head offices
- `GET /nbf/indexing/offices/hos/{hoCode}/pos` - Get post offices
- `POST /nbf/indexing/application` - Create new application
- `GET /nbf/indexing/applications/search` - Search applications

### Data Entry Module
- `GET /nbf/data-entry/pending` - Get pending proposals
- `POST /nbf/data-entry/reserve` - Reserve proposal
- `PUT /nbf/data-entry/application/{id}/insured-details` - Update insured details
- `PUT /nbf/data-entry/application/{id}/address` - Update address details

### Quality Check Module
- `GET /nbf/quality-check/pending` - Get pending quality checks
- `POST /nbf/quality-check/application/{id}/verify` - Verify proposal
- `POST /nbf/quality-check/application/{id}/nigos` - Add NIGO items
- `POST /nbf/quality-check/application/{id}/certify` - Certify proposal

### Approval Module
- `GET /nbf/approval/pending` - Get pending approvals
- `GET /nbf/approval/levels` - Get approval levels
- `POST /nbf/approval/application/{id}/approve` - Approve proposal
- `POST /nbf/approval/application/{id}/reject` - Reject proposal

### ECMS Module
- `POST /nbf/bundles` - Register document bundle
- `GET /nbf/bundles/{bundleId}` - Get bundle details
- `POST /nbf/bundles/{bundleId}/documents` - Upload document
- `POST /nbf/documents/{docId}/tag` - Tag document with proposal

## Authentication

All API endpoints require JWT authentication. Include the token in the Authorization header:

```
Authorization: Bearer <your-jwt-token>
```

## Error Handling

The API uses standardized error responses:

```json
{
  "errorCode": "VALIDATION_ERROR",
  "message": "Invalid request parameters",
  "details": ["field validation errors"]
}
```

## Input Validation

- Request validation using Gin's binding tags
- Business rule validation in handlers
- Database constraints for data integrity

## Development

### Generate Swagger Documentation
```bash
make swagger
```

### Run Tests
```bash
make test
```

### Code Formatting
```bash
make fmt
```

### Linting
```bash
make lint
```

## Database Schema

The application uses GORM for database operations with auto-migration enabled. Key entities include:

- **Application**: Main proposal entity
- **Circle/HeadOffice/PostOffice**: Office hierarchy
- **ProductType/Product**: Product catalog
- **NIGOItem**: Quality check issues
- **Bundle/DocumentMetadata**: Document management

## Configuration

Environment variables:

- `DATABASE_URL`: PostgreSQL connection string
- `JWT_SECRET`: Secret key for JWT tokens
- `PORT`: Server port (default: 8080)
- `ENVIRONMENT`: Application environment (development/production)
- `ALLOWED_ORIGINS`: CORS allowed origins

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## License

This project is licensed under the MIT License.