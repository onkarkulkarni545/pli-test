# NBF API Usage Guide

## Quick Start

1. **Start the API server:**
```bash
make docker-run
```

2. **Access Swagger Documentation:**
Open `http://localhost:8080/swagger/index.html` in your browser

3. **Health Check:**
```bash
curl http://localhost:8080/health
```

## Authentication

All API endpoints require JWT authentication. For testing, you can generate a simple JWT token or use a mock token.

Example request with authentication:
```bash
curl -H "Authorization: Bearer your-jwt-token" \
     http://localhost:8080/nbf/quote/products/types
```

## Common API Workflows

### 1. Quote Generation Workflow

```bash
# Get product types
curl -H "Authorization: Bearer token" \
     http://localhost:8080/nbf/quote/products/types

# Get products for a specific type
curl -H "Authorization: Bearer token" \
     http://localhost:8080/nbf/quote/products/EA/names

# Calculate premium
curl -X POST \
     -H "Authorization: Bearer token" \
     -H "Content-Type: application/json" \
     -d '{
       "productType": "EA",
       "productName": "Santosh - Endowment Assurance",
       "dateOfBirth": "1985-07-21",
       "sumAssured": 20000,
       "frequency": "M"
     }' \
     http://localhost:8080/nbf/quote/calculate
```

### 2. Application Creation Workflow

```bash
# Get circles
curl -H "Authorization: Bearer token" \
     http://localhost:8080/nbf/indexing/offices/circles

# Get head offices for a circle
curl -H "Authorization: Bearer token" \
     http://localhost:8080/nbf/indexing/offices/circles/TG/hos

# Get post offices for a head office
curl -H "Authorization: Bearer token" \
     http://localhost:8080/nbf/indexing/offices/hos/HYD01/pos

# Create new application
curl -X POST \
     -H "Authorization: Bearer token" \
     -H "Content-Type: application/json" \
     -d '{
       "productType": "EA",
       "productName": "Santosh - Endowment Assurance",
       "applicationReceiptDate": "2025-10-22",
       "dateOfProposal": "2025-10-22",
       "poCode": "HYD-SO-01",
       "firstName": "Ramesh",
       "lastName": "Kumar",
       "sumAssured": 20000,
       "premiumFrequency": "M"
     }' \
     http://localhost:8080/nbf/indexing/application
```

### 3. Data Entry Workflow

```bash
# Get pending proposals for data entry
curl -H "Authorization: Bearer token" \
     http://localhost:8080/nbf/data-entry/pending

# Reserve a proposal
curl -X POST \
     -H "Authorization: Bearer token" \
     -H "Content-Type: application/json" \
     -d '{
       "applicationId": "APL20251022001",
       "reservedBy": "DEO001"
     }' \
     http://localhost:8080/nbf/data-entry/reserve

# Update insured details
curl -X PUT \
     -H "Authorization: Bearer token" \
     -H "Content-Type: application/json" \
     -d '{
       "firstName": "Ramesh",
       "lastName": "Kumar",
       "dateOfBirth": "1985-07-21",
       "gender": "M"
     }' \
     http://localhost:8080/nbf/data-entry/application/APL20251022001/insured-details

# Update address details
curl -X PUT \
     -H "Authorization: Bearer token" \
     -H "Content-Type: application/json" \
     -d '{
       "addressLine1": "H.No. 123, Street Road",
       "city": "Hyderabad",
       "state": "Telangana",
       "pincode": "500001",
       "addressType": "RESIDENTIAL"
     }' \
     http://localhost:8080/nbf/data-entry/application/APL20251022001/address
```

### 4. Quality Check Workflow

```bash
# Get pending quality checks
curl -H "Authorization: Bearer token" \
     http://localhost:8080/nbf/quality-check/pending

# Verify a proposal
curl -X POST \
     -H "Authorization: Bearer token" \
     -H "Content-Type: application/json" \
     -d '{
       "verifiedBy": "QC001",
       "verificationStatus": "PASSED",
       "verificationNotes": "All documents verified"
     }' \
     http://localhost:8080/nbf/quality-check/application/APL20251022001/verify

# Add NIGO item
curl -X POST \
     -H "Authorization: Bearer token" \
     -H "Content-Type: application/json" \
     -d '{
       "nigoType": "DATA_MISMATCH",
       "description": "Name mismatch in documents",
       "raisedBy": "QC001"
     }' \
     http://localhost:8080/nbf/quality-check/application/APL20251022001/nigos

# Certify proposal
curl -X POST \
     -H "Authorization: Bearer token" \
     -H "Content-Type: application/json" \
     -d '{
       "certifiedBy": "QC001",
       "certificationStatus": "CERTIFIED"
     }' \
     http://localhost:8080/nbf/quality-check/application/APL20251022001/certify
```

### 5. Approval Workflow

```bash
# Get pending approvals
curl -H "Authorization: Bearer token" \
     http://localhost:8080/nbf/approval/pending

# Get approval levels
curl -H "Authorization: Bearer token" \
     http://localhost:8080/nbf/approval/levels

# Approve a proposal
curl -X POST \
     -H "Authorization: Bearer token" \
     -H "Content-Type: application/json" \
     -d '{
       "approvedBy": "APP001",
       "approvalLevel": "LEVEL_1",
       "approvalNotes": "Standard approval"
     }' \
     http://localhost:8080/nbf/approval/application/APL20251022001/approve
```

### 6. ECMS Document Management

```bash
# Register a bundle
curl -X POST \
     -H "Authorization: Bearer token" \
     -H "Content-Type: application/json" \
     -d '{
       "officeCode": "HYD-SO-01",
       "bundleDate": "2025-10-22",
       "packetNo": "PKT001",
       "proposals": [
         {
           "proposalNo": "APL20251022001",
           "customerName": "Ramesh Kumar",
           "productType": "PLI"
         }
       ]
     }' \
     http://localhost:8080/nbf/bundles

# Upload document (multipart form)
curl -X POST \
     -H "Authorization: Bearer token" \
     -F "file=@document.pdf" \
     -F "documentType=ApplicationForm" \
     http://localhost:8080/nbf/bundles/BUN20251022001/documents

# Tag document with proposal
curl -X POST \
     -H "Authorization: Bearer token" \
     -H "Content-Type: application/json" \
     -d '{
       "proposalNo": "APL20251022001"
     }' \
     http://localhost:8080/nbf/documents/DOC20251022001/tag
```

## Error Handling

The API returns standardized error responses:

```json
{
  "errorCode": "VALIDATION_ERROR",
  "message": "Invalid request parameters",
  "details": ["specific error details"]
}
```

Common error codes:
- `VALIDATION_ERROR`: Request validation failed
- `APPLICATION_NOT_FOUND`: Application doesn't exist
- `UNAUTHORIZED`: Invalid or missing JWT token
- `INTERNAL_ERROR`: Server error

## Response Formats

### Success Response Example:
```json
{
  "applicationId": "APL20251022001",
  "status": "CREATED",
  "message": "Application created successfully"
}
```

### Paginated Response Example:
```json
{
  "totalCount": 25,
  "page": 1,
  "pageSize": 20,
  "data": [...]
}
```

## Testing

Run the test suite:
```bash
make test
```

For manual testing, use the provided Postman collection or curl commands above.

## Database Seeding

To populate the database with sample data:
```bash
# Connect to your PostgreSQL database and run:
psql -d nbf_db -f scripts/seed_data.sql
```

## Monitoring

- Health check: `GET /health`
- Swagger docs: `GET /swagger/index.html`
- Request ID tracking via `X-Request-ID` header