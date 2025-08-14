# APISIX OIDC Configuration Setup Guide

This guide helps you apply the APISIX OpenID Connect (OIDC) configuration to your environment.

## Files Included

1. **`apisix-oidc-config.json`** - Complete OIDC configuration with routes and plugins
2. **`apply-apisix-config.sh`** - Script to automatically apply the configuration
3. **`APISIX_OIDC_SETUP.md`** - This setup guide

## Prerequisites

- APISIX running with Admin API enabled (default port: 9091)
- Hydra OIDC provider running (or replace with your OIDC provider)
- `jq` installed for JSON parsing (`apt-get install jq` or `brew install jq`)
- `curl` installed

## Quick Setup

### 1. Review and Update Configuration

Before applying, update the following in `apisix-oidc-config.json`:

- **OIDC Endpoints**: Replace Hydra URLs with your OIDC provider:
  - `discovery`: Your OIDC discovery endpoint
  - `authorization_endpoint`: Authorization endpoint
  - `token_endpoint`: Token endpoint
  - `userinfo_endpoint`: User info endpoint
  - `introspection_endpoint`: Token introspection endpoint
  - `jwks_uri`: JWKS endpoint

- **Client Credentials**:
  - `client_id`: Your OIDC client ID
  - `client_secret`: Your OIDC client secret

- **URLs**:
  - `redirect_uri`: Your callback URL (update domain/port)
  - `post_logout_redirect_uri`: Where to redirect after logout
  - `allow_origins` in CORS: Your frontend URL

- **Upstream Services**:
  - Update the `nodes` in each route to point to your backend services

- **Session Secret**:
  - Change `session.secret` to a secure random string

### 2. Apply Configuration

#### Automatic (Recommended)
```bash
# Apply with default settings
./apply-apisix-config.sh

# Or specify custom APISIX admin URL
APISIX_ADMIN_URL=http://your-apisix:9091 ./apply-apisix-config.sh

# Use a different config file
./apply-apisix-config.sh custom-config.json
```

#### Manual
```bash
# For each route in the config:
curl -X PUT http://localhost:9091/apisix/admin/routes/{route_id} \
  -H "X-API-KEY: edd1c9f034335f136f87ad84b625c8f1" \
  -H "Content-Type: application/json" \
  -d @apisix-oidc-config.json
```

### 3. Verify Configuration

Check that routes are applied:
```bash
curl http://localhost:9091/apisix/admin/routes \
  -H "X-API-KEY: edd1c9f034335f136f87ad84b625c8f1" | jq
```

Test OIDC flow:
```bash
# This should redirect to your OIDC provider for authentication
curl -v http://localhost:9080/api/test
```

## Configuration Details

### Route 1: Catch-all Route (`/*`)
- Handles all paths
- Proxies to httpbin.org (update to your service)
- Full OIDC protection with session management
- CORS enabled for frontend

### Route 2: API Route (`/api/*`)
- Specific API endpoint handling
- Proxies to echo service (update to your API)
- Same OIDC protection
- Extended CORS headers for API calls

### Key Plugin Features

**OpenID Connect Plugin:**
- Automatic token refresh
- Session management
- User info injection in headers
- Logout support
- PKCE support (disabled by default)

**CORS Plugin:**
- Credentials support
- Configurable origins
- Full method support

**Proxy Rewrite Plugin:**
- Strips `/api` prefix when forwarding

## Troubleshooting

### APISIX Admin API Not Accessible
```bash
# Check if APISIX is running
docker ps | grep apisix

# Check admin API configuration
curl http://localhost:9091/apisix/admin/routes -H "X-API-KEY: edd1c9f034335f136f87ad84b625c8f1"
```

### OIDC Provider Connection Issues
- Ensure OIDC provider is accessible from APISIX container
- Use container names for Docker networking (e.g., `http://hydra:4444`)
- Check firewall/network policies

### Session Issues
- Increase session timeout if needed
- Ensure session secret is consistent across deployments
- Check cookie settings if behind proxy

## Environment Variables

You can customize the apply script with these variables:
- `APISIX_ADMIN_URL`: APISIX Admin API URL (default: http://localhost:9091)
- `APISIX_API_KEY`: Admin API key (default: edd1c9f034335f136f87ad84b625c8f1)

## Security Notes

⚠️ **Important Security Considerations:**

1. **Change the default admin API key** in production
2. **Use strong session secrets** (generate with `openssl rand -hex 32`)
3. **Enable SSL verification** (`ssl_verify: true`) in production
4. **Restrict CORS origins** to specific domains
5. **Use HTTPS** for all endpoints in production
6. **Rotate client secrets** regularly
7. **Don't commit secrets** to version control

## Support

For issues or questions:
1. Check APISIX logs: `docker logs authentication-apisix-1`
2. Verify OIDC provider logs
3. Test with curl in verbose mode: `curl -v`
4. Check route configuration: `curl http://localhost:9091/apisix/admin/routes/{route_id} -H "X-API-KEY: {key}"`