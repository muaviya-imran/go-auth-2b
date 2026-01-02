# Go Authentication System

A comprehensive authentication system built with Go, PostgreSQL, and JWT tokens supporting multiple authentication methods: email/password, wallet connection, and hybrid authentication.

## Features

### Authentication Methods

- **Email Authentication**: Traditional email/password login
- **Wallet Authentication**: Connect with MetaMask or crypto wallet (Ethereum)
- **Hybrid Authentication**: Combined email + wallet for maximum security

### MetaMask Integration

- **One-Click Connect**: Seamless MetaMask wallet connection
- **Signature Verification**: Cryptographic proof of wallet ownership
- **Auto-Login**: Automatic authentication after wallet connection
- **Address Validation**: Ethereum address format validation and normalization
- **Fallback Support**: Manual wallet address entry for non-MetaMask users

### Session Management

- **Session-agnostic**: Sessions work regardless of authentication method
- **JWT Tokens**: Secure token-based authentication
- **Profile Completeness**: Tracks user verification status
- **Automatic Cleanup**: Expired sessions are automatically removed

### Database Schema

- **Users Table**: Stores user credentials and verification status
- **Wallets Table**: Manages wallet addresses with foreign key to users
- **Sessions Table**: Tracks active sessions with authentication status

## Architecture

### Authentication Flow

1. **Email Login**: Authenticated when email exists, profile complete when email verified
2. **Wallet Login**: Always authenticated, profile complete when email bound & verified
3. **Hybrid**: Authenticated when both exist, profile complete when email verified & wallet bound

### JWT Token Structure

```json
{
  "user_id": 123,
  "session_token": "session_token_here",
  "auth_method": "email|wallet|hybrid",
  "is_authenticated": true,
  "profile_complete": false,
  "exp": 1234567890,
  "iat": 1234567890
}
```

## Setup Instructions

### Prerequisites

- Docker and Docker Compose installed
- Go 1.21+ (for local development)

### Quick Start with Docker

1. **Clone and setup environment**:

```bash
cd /home/muaviya-imran/Work/2B/go-auth
cp .env.sample .env
# Edit .env with your preferred values
```

2. **Start the services**:

```bash
docker compose up -d postgres
# Wait for PostgreSQL to be ready
docker compose up --build
```

3. **Access the application**:

- Web UI: http://localhost:8080
- API: http://localhost:8080/api/v1

### Local Development

1. **Setup environment**:

```bash
cp .env.sample .env
# Edit .env with local database settings
```

2. **Start PostgreSQL**:

```bash
docker compose up -d postgres
```

3. **Run the application**:

```bash
go mod tidy
go run main.go
```

## API Endpoints

### Authentication

- `POST /api/v1/auth/register` - Register with email/password
- `POST /api/v1/auth/login/email` - Login with email/password
- `POST /api/v1/auth/login/wallet` - Login with wallet address
- `POST /api/v1/auth/logout` - Logout (requires auth)
- `POST /api/v1/auth/refresh` - Refresh JWT token (requires auth)

### User Management

- `GET /api/v1/profile` - Get user profile (requires auth)
- `POST /api/v1/verify-email` - Verify email address (requires auth)
- `POST /api/v1/bind-wallet` - Bind wallet to account (requires auth)

### Protected Routes

- `GET /api/v1/dashboard` - Authenticated users only
- `GET /api/v1/premium` - Complete profile required

## Request Examples

### Register User

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123"}'
```

### Email Login

```bash
curl -X POST http://localhost:8080/api/v1/auth/login/email \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123"}'
```

### Wallet Login

```bash
curl -X POST http://localhost:8080/api/v1/auth/login/wallet \
  -H "Content-Type: application/json" \
  -d '{"wallet_address":"0x1234...","signature":"sig","message":"msg"}'
```

### Access Protected Route

```bash
curl -X GET http://localhost:8080/api/v1/profile \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

## Database Schema

### Users Table

```sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE,
    password_hash VARCHAR(255),
    email_verified BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

### Wallets Table

```sql
CREATE TABLE wallets (
    id SERIAL PRIMARY KEY,
    user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    wallet_address VARCHAR(255) UNIQUE NOT NULL,
    wallet_type VARCHAR(50) DEFAULT 'ethereum',
    is_primary BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

### Sessions Table

```sql
CREATE TABLE sessions (
    id SERIAL PRIMARY KEY,
    user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    session_token VARCHAR(255) UNIQUE NOT NULL,
    auth_method VARCHAR(50) NOT NULL,
    is_authenticated BOOLEAN DEFAULT FALSE,
    profile_complete BOOLEAN DEFAULT FALSE,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

## Environment Variables

```bash
# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_NAME=go_auth_db
DB_USER=postgres
DB_PASSWORD=your_secure_password

# JWT Configuration
JWT_SECRET=your_super_secret_jwt_key_here_make_it_long_and_random

# Server Configuration
SERVER_PORT=8080

# Environment
ENV=development
```

## Session States and JWT Impact

### Authentication States

1. **Unauthenticated**: User exists but not verified
2. **Authenticated**: User verified via their auth method
3. **Profile Complete**: Full verification (email verified + wallet bound)

### JWT Token Behavior

- **Email Auth**: `is_authenticated` = email exists, `profile_complete` = email verified
- **Wallet Auth**: `is_authenticated` = true, `profile_complete` = email bound & verified
- **Hybrid Auth**: `is_authenticated` = both exist, `profile_complete` = email verified & wallet bound

### Session Consistency

- Sessions are agnostic of authentication method
- JWT tokens reflect current session state
- Profile completeness updates automatically when conditions are met
- Token refresh maintains current session state

## Security Features

- Password hashing with bcrypt
- JWT token expiration (24 hours)
- Session token validation
- Automatic session cleanup
- Foreign key constraints
- SQL injection protection
- CORS support (configurable)

## Development

### Project Structure

```
go-auth/
├── config/          # Configuration management
├── database/        # Database connection
├── handlers/        # HTTP handlers
├── middleware/      # Authentication middleware
├── models/          # Data models
├── services/        # Business logic
├── templates/       # HTML templates
├── static/          # Static assets
├── migrations/      # Database migrations
├── docker-compose.yml
├── Dockerfile
├── go.mod
├── go.sum
└── main.go
```

### Testing

The system provides a web interface for testing all authentication flows:

- Visit http://localhost:8080 for the main page
- Use /login for authentication testing
- Use /register for user registration
- Check browser developer tools for API responses

## Troubleshooting

### Common Issues

1. **Database Connection**: Ensure PostgreSQL is running and credentials are correct
2. **JWT Secret**: Must be at least 32 characters for security
3. **Port Conflicts**: Change SERVER_PORT if 8080 is in use
4. **Docker Issues**: Run `docker compose down` and `docker compose up --build`

### Logs

- Application logs show authentication attempts and errors
- Database connection status is logged on startup
- Session cleanup runs every hour and logs results
