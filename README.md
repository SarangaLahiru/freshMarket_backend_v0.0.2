# FreshMarket Backend API

A modern e-commerce backend API built with Go, Gin framework, and MySQL. This API provides comprehensive functionality for managing products, categories, users, carts, and more in a multi-tenant environment.

## 🚀 Features

- **Multi-tenant Architecture**: Support for multiple organizations
- **User Management**: Authentication, authorization, and role-based access control
- **Product Management**: CRUD operations for products with categories and tags
- **Shopping Cart**: Add, update, and manage cart items
- **Category Management**: Hierarchical category structure
- **Offer System**: Special offers and promotions
- **Banner Management**: Dynamic banner system
- **Review System**: Product reviews and ratings
- **OTP Authentication**: Secure OTP-based authentication
- **RESTful API**: Clean and well-structured API endpoints

## 🛠️ Tech Stack

- **Language**: Go 1.24
- **Framework**: Gin
- **Database**: MySQL
- **ORM**: GORM
- **Authentication**: JWT
- **CORS**: Enabled for cross-origin requests

## 📋 Prerequisites

- Go 1.24 or higher
- MySQL 8.0 or higher
- Docker (optional, for containerized deployment)

## 🚀 Quick Start

### Using Docker (Recommended)

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd freshMarket_backend_v0.0.2
   ```

2. **Create environment file**
   ```bash
   cp .env.example .env
   ```

3. **Update environment variables in `.env`**
   ```env
   DB_HOST=localhost
   DB_PORT=3306
   DB_USER=your_username
   DB_PASSWORD=your_password
   DB_NAME=freshmarket
   PORT=8080
   JWT_SECRET=your_jwt_secret
   ```

4. **Start with Docker Compose**
   ```bash
   docker-compose up -d
   ```

### Manual Setup

1. **Install dependencies**
   ```bash
   go mod download
   ```

2. **Set up MySQL database**
   ```sql
   CREATE DATABASE freshmarket;
   ```

3. **Run the application**
   ```bash
   go run cmd/api/main.go
   ```

## 📚 API Documentation

### Base URL
```
http://localhost:8080
```

### Health Check
```http
GET /health
```

### Authentication Endpoints

#### Register User
```http
POST /api/auth/register
Content-Type: application/json

{
  "name": "John Doe",
  "email": "john@example.com",
  "password": "password123",
  "phone": "+1234567890",
  "organization_id": 1
}
```

#### Login
```http
POST /api/auth/login
Content-Type: application/json

{
  "email": "john@example.com",
  "password": "password123",
  "organization_id": 1
}
```

#### Verify OTP
```http
POST /api/auth/verify-otp
Content-Type: application/json

{
  "email": "john@example.com",
  "otp": "123456",
  "organization_id": 1
}
```

### Product Endpoints

#### Get All Products
```http
GET /api/products
X-Tenant-Id: 1
```

#### Get Product by ID
```http
GET /api/products/{id}
X-Tenant-Id: 1
```

#### Create Product (Admin)
```http
POST /api/products
Authorization: Bearer <token>
X-Tenant-Id: 1
Content-Type: application/json

{
  "name": "Fresh Apples",
  "description": "Fresh red apples",
  "price": 2.99,
  "category_id": 1,
  "tags": ["organic", "fresh"]
}
```

### Category Endpoints

#### Get All Categories
```http
GET /api/categories
X-Tenant-Id: 1
```

#### Create Category (Admin)
```http
POST /api/categories
Authorization: Bearer <token>
X-Tenant-Id: 1
Content-Type: application/json

{
  "name": "Fruits",
  "description": "Fresh fruits"
}
```

### Cart Endpoints

#### Get User Cart
```http
GET /api/cart
Authorization: Bearer <token>
X-Tenant-Id: 1
```

#### Add to Cart
```http
POST /api/cart/add
Authorization: Bearer <token>
X-Tenant-Id: 1
Content-Type: application/json

{
  "product_id": 1,
  "quantity": 2
}
```

#### Update Cart Item
```http
PUT /api/cart/update/{id}
Authorization: Bearer <token>
X-Tenant-Id: 1
Content-Type: application/json

{
  "quantity": 3
}
```

#### Remove from Cart
```http
DELETE /api/cart/remove/{id}
Authorization: Bearer <token>
X-Tenant-Id: 1
```

## 🏗️ Project Structure

```
freshMarket_backend_v0.0.2/
├── cmd/
│   └── api/
│       └── main.go                 # Application entry point
├── internal/
│   ├── app/
│   │   └── services/               # Business logic layer
│   ├── domain/
│   │   ├── entities/              # Domain models
│   │   └── repositories/          # Repository interfaces
│   ├── infrastructure/
│   │   ├── db/                    # Database configuration
│   │   └── repositories/          # Repository implementations
│   └── interfaces/
│       └── http/
│           ├── handlers/          # HTTP handlers
│           ├── middleware/        # Custom middleware
│           └── routes/           # Route definitions
├── go.mod
├── go.sum
├── Dockerfile
├── docker-compose.yml
└── README.md
```

## 🔧 Development

### Available Make Commands

```bash
# Build the application
make build

# Run the application
make run

# Run tests
make test

# Clean build artifacts
make clean

# Format code
make fmt

# Lint code
make lint

# Run with Docker
make docker-build
make docker-run

# Database operations
make db-migrate
make db-seed
```

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `DB_HOST` | Database host | `localhost` |
| `DB_PORT` | Database port | `3306` |
| `DB_USER` | Database username | - |
| `DB_PASSWORD` | Database password | - |
| `DB_NAME` | Database name | - |
| `PORT` | Server port | `8080` |
| `JWT_SECRET` | JWT secret key | - |

## 🐳 Docker

### Build Image
```bash
docker build -t freshmarket-api .
```

### Run Container
```bash
docker run -p 8080:8080 \
  -e DB_HOST=host.docker.internal \
  -e DB_USER=root \
  -e DB_PASSWORD=password \
  -e DB_NAME=freshmarket \
  freshmarket-api
```

### Docker Compose
```bash
# Start all services
docker-compose up -d

# Stop all services
docker-compose down

# View logs
docker-compose logs -f
```

## 🧪 Testing

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific test
go test ./internal/app/services
```

## 📝 API Response Format

All API responses follow this consistent format:

### Success Response
```json
{
  "success": true,
  "message": "Operation successful",
  "data": {
    // Response data
  }
}
```

### Error Response
```json
{
  "success": false,
  "message": "Error description",
  "error": "Detailed error information"
}
```

## 🔒 Security Features

- JWT-based authentication
- Password hashing with bcrypt
- CORS configuration
- Input validation
- SQL injection prevention (GORM)
- Role-based access control

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🆘 Support

If you encounter any issues or have questions, please:

1. Check the [Issues](https://github.com/your-repo/issues) page
2. Create a new issue with detailed information
3. Contact the development team

## 🚀 Deployment

### Production Deployment

1. **Environment Setup**
   - Set up production MySQL database
   - Configure environment variables
   - Set up reverse proxy (nginx)

2. **Build and Deploy**
   ```bash
   # Build production image
   docker build -t freshmarket-api:latest .
   
   # Deploy with docker-compose
   docker-compose -f docker-compose.prod.yml up -d
   ```

3. **Database Migration**
   ```bash
   # Run migrations
   make db-migrate
   ```

### Monitoring

- Health check endpoint: `/health`
- Application logs are available in container logs
- Database connection monitoring
- Performance metrics

---

**Made with ❤️ by the FreshMarket Team**
