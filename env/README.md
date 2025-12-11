# Environment Configuration

This directory contains environment-specific configuration files for the LMS backend.

## Files

- `.env.dev` - Development environment configuration
- `.env.prod` - Production environment configuration
- `.env.stage` - Staging environment configuration
- `.env.test.example` - Example test environment configuration
- `.env.example` - Template for creating new environment files

## Usage

### Development
```bash
# Docker Compose automatically loads env/. env.dev
make docker-up
```

### Production
```bash
# Set environment variables from .env.prod
export $(cat env/.env.prod | xargs)
make docker-prod-up
```

### Testing
```bash
# Copy and customize test environment
cp env/.env.test.example env/.env.test
# Tests use hardcoded values in docker-compose.test.yml
make test-integration
```

## Security Notes

⚠️ **NEVER commit actual .env files to version control!**

- `.env.dev`, `.env.prod`, `.env.stage` are gitignored
- Only `.env.example` and `.env.test.example` should be committed
- Always use strong, unique values for `JWT_SECRET` in production
- Rotate secrets regularly

## Creating New Environments

1. Copy `.env.example`:
   ```bash
   cp env/.env.example env/.env.mynew
   ```

2. Update values:
   ```bash
   nano env/.env.mynew
   ```

3. Reference in docker-compose:
   ```yaml
   env_file:
     - ../env/.env.mynew
   ```
