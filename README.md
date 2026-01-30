# Company Service API

A RESTful API service for managing companies with JWT authentication and event tracking, built with Go and clean architecture.



## Quick Start

### 1. Clone and Setup

```bash
git clone https://github.com/aleksandarpetrovski1981-ux/xm_company.git
cd xm_company

# The config.env file already has a secure JWT key generated

# Verify configuration
cat config.env
```

**Note:** The project comes with a pre-generated secure JWT secret key. You can use it for development, but for production, you should generate a new one.

### 2. Start PostgreSQL

```bash
# Using Docker
docker-compose up -d

# Wait for database to be ready
docker exec company_postgres pg_isready -U postgres
```

### 3. Run Migrations

```bash
make migrate
# or manually:
docker exec -i company_postgres psql -U postgres -d company_db < migrations/001_create_tables.sql
```

### 4. Run the API

```bash
# Using make
make run

# Or directly
go run cmd/api/main.go
```

The server will start on `http://localhost:8080`

## API Endpoints

### Authentication

#### Generate Token (for testing)
```bash
POST /api/v1/auth/token
Content-Type: application/json

{
  "user_id": "user123",
  "email": "user@example.com"
}

Response:
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

### Company Operations (Protected - Require JWT)

All company endpoints require `Authorization: Bearer <token>` header.

#### Create Company
```bash
POST /api/v1/companies
Authorization: Bearer <token>
Content-Type: application/json

{
  "name": "Tech Corp",
  "description": "A technology company",
  "amountOfEmployees": 150,
  "registered": true,
  "type": "Corporations"
}

Response (201 Created):
{
  "uuid": "550e8400-e29b-41d4-a716-446655440000",
  "name": "Tech Corp",
  "description": "A technology company",
  "amountOfEmployees": 150,
  "registered": true,
  "type": "Corporations"
}
```

#### Get Company
```bash
GET /api/v1/companies/{uuid}
Authorization: Bearer <token>

Response (200 OK):
{
  "uuid": "550e8400-e29b-41d4-a716-446655440000",
  "name": "Tech Corp",
  "description": "A technology company",
  "amountOfEmployees": 150,
  "registered": true,
  "type": "Corporations"
}
```

#### Patch Company (Partial Update)
```bash
PATCH /api/v1/companies/{uuid}
Authorization: Bearer <token>
Content-Type: application/json

{
  "amountOfEmployees": 200,
  "description": "An innovative technology company"
}

Response (200 OK):
{
  "uuid": "550e8400-e29b-41d4-a716-446655440000",
  "name": "Tech Corp",
  "description": "An innovative technology company",
  "amountOfEmployees": 200,
  "registered": true,
  "type": "Corporations"
}
```

#### Delete Company
```bash
DELETE /api/v1/companies/{uuid}
Authorization: Bearer <token>

Response (204 No Content)
```

### Health Check (Public)
```bash
GET /health

Response:
{
  "status": "healthy"
}
```

## Event Tracking

All successful Create, Patch, and Delete operations automatically create an event in the database.

Events are stored in `test.events` table and can be queried for audit trail purposes.

### Note: the events table is currently not included in the migrations as this is only a concept at the moment

##

## Configuration

All configuration is in `config.env`.

### JWT Secret Key

The project includes a pre-generated secure 512-bit JWT secret key. 

**For Development:** You can use the included key.

**For Production:** Generate a new key.

**Security Best Practices:**
- Never commit JWT keys to version control
- Use different keys for different environments
- Rotate keys periodically
- Keep keys in secure secret management systems



## Support

For issues and questions, please open an issue on GitHub.
