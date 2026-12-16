---
name: esewa
description: esewa rc gateway
---
# eSewa RC Gateway Testing Profile

## Architecture
- Gateway: https://rc-gateway.esewa.com.np/api-gw/
- Backend Stack: Java (Spring Boot) + Python (FastAPI/Flask) + MySQL
- Environment: Staging (Release Candidate)

## Known Context (from previous findings)
- CORS misconfiguration on /ws_cb/* endpoints
- Tomcat 405 method disclosure on authentication endpoints
- JSESSIONID cookie missing Secure/SameSite flags

## Testing Priorities
1. Authorization (BOLA/BFLA) - critical for financial APIs
2. SQL injection (MySQL-specific syntax)
3. JWT/session token manipulation
4. Gateway routing bypasses
5. Information disclosure (Spring Boot Actuator, debug endpoints)

## Backend-Specific Testing
### Java/Spring Boot targets:
- /actuator/* endpoints (env, heapdump, configprops)
- Jackson deserialization patterns
- Spring Security path handling

### Python targets:
- Jinja2 template injection points
- Pickle/YAML deserialization in sessions
- Path traversal in static handlers

### MySQL-specific:
- Time-based blind SQLi patterns
- Error-based extraction techniques
- Information schema enumeration

## Scope Constraints
- Rate limit: [Your agreed limit] req/s
- Out of scope: Production (esewa.com.np without rc-)
- Do not test: Payment processing endpoints without explicit approval