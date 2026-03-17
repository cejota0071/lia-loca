# Lia Loca

A modern e-commerce application built with Go backend, PostgreSQL database, and Flutter frontend.

## Tech Stack

- **Backend**: Go with Gin framework
- **Database**: PostgreSQL
- **Authentication**: JWT
- **Frontend**: Flutter (planned)
- **Infrastructure**: Docker & Docker Compose

## Features (MVP)

- User authentication (login/signup)
- Product catalog
- Shopping cart
- Order management
- Simple admin panel

## Project Structure

```
lia-loca/
├── backend/                 # Go backend application
│   ├── cmd/server/         # Main application entry point
│   ├── go.mod
│   ├── go.sum
│   └── Dockerfile
├── frontend/                # Flutter frontend (placeholder)
├── database/                # Database schemas and migrations
│   └── schema.sql
├── docker-compose.yml       # Docker Compose configuration
└── README.md
```

## Setup Instructions

### Prerequisites

- Docker and Docker Compose
- Go 1.21+ (for local development)

### Quick Start with Docker

1. Clone the repository and navigate to the project directory:
   ```bash
   cd lia-loca
   ```

2. Start the services:
   ```bash
   docker-compose up --build
   ```

3. The backend will be available at `http://localhost:8080`
   - Health check: `GET /health`

### Local Development

1. Start PostgreSQL with Docker:
   ```bash
   docker-compose up db
   ```

2. Set up environment variables (create a `.env` file in backend directory):
   ```
   DB_HOST=localhost
   DB_PORT=5432
   DB_USER=lia_loca_user
   DB_PASSWORD=lia_loca_password
   DB_NAME=lia_loca_db
   JWT_SECRET=your_jwt_secret_here
   ```

3. Run the backend:
   ```bash
   cd backend
   go run cmd/server/main.go
   ```

## API Endpoints

### Health Check
- `GET /health` - Check server status

### Authentication (planned)
- `POST /auth/login`
- `POST /auth/signup`
- `POST /auth/refresh`

### Products (planned)
- `GET /products`
- `GET /products/:id`
- `POST /products` (admin)
- `PUT /products/:id` (admin)
- `DELETE /products/:id` (admin)

### Cart (planned)
- `GET /cart`
- `POST /cart`
- `PUT /cart/:item_id`
- `DELETE /cart/:item_id`

### Orders (planned)
- `GET /orders`
- `POST /orders`
- `GET /orders/:id`

## Database Schema

The database includes tables for users, products, orders, order items, and cart items. See `database/schema.sql` for details.

## Color Palette

- Background: #FAF7F0
- Highlight: #0E9F6E
- Action: #CFA243
- Strong Text: #3B2F2F

## Development Roadmap

1. ✅ Backend base with health endpoint
2. 🔄 Implement authentication (JWT)
3. 🔄 User management
4. 🔄 Product CRUD
5. 🔄 Cart functionality
6. 🔄 Order processing
7. 🔄 Flutter frontend
8. 🔄 Admin panel

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test thoroughly
5. Submit a pull request

## License

This project is licensed under the MIT License.
