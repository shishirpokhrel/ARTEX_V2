---
name: java-spring-audit
description: "Audit Java and Spring Boot apps: Spring Security, Actuator exposure, JPA/SQL, Jackson, and SpEL."
license: MIT
compatibility: ARTEX agents
---

# Java & Spring Boot Security Audit

Review Java and Spring Boot / Spring Cloud applications for framework-specific misconfigurations, authorization pitfalls, and unsafe API usage.

## Core Review Areas

- **Spring Boot Actuator & Debug Endpoints**:
  - Verify `management.endpoints.web.exposure.include` exposes only `health`/`info` (never `env`, `heapdump`, `threaddump`, `mappings`, `configprops`, `jolokia`, `gateway`, `shutdown` publicly).
  - Bind Actuator to a separate internal management port (`management.server.port`) and require authentication.
- **Spring Security & Routing**:
  - Audit `SecurityFilterChain` rule order (specific paths before broad matchers, default `anyRequest().authenticated()`), `@PreAuthorize` / method security enablement, CSRF settings, and CORS config.
  - Check path-matching consistency (trailing slashes, semicolon matrix vars, forwarded headers via `server.forward-headers-strategy`).
- **Data Access & Expressions**:
  - Flag string-concatenated JDBC/JPQL/HQL/native queries; require bound `:param`/`?` parameters.
  - Flag untrusted data passed to Spring Expression Language (`SpEL` `SpelExpressionParser`) or OGNL.
- **Serialization & XML**:
  - Verify Jackson does not enable polymorphic default typing (`enableDefaultTyping` / unguarded `@JsonTypeInfo`), SnakeYAML uses `SafeConstructor`, `ObjectInputStream` is avoided/filtered, and XML parsers disallow DTDs.
- **Cookies & Errors**:
  - Ensure `JSESSIONID` sets `HttpOnly`, `Secure`, `SameSite`; disable stack trace inclusion (`server.error.include-stacktrace=never`) and Tomcat version banners.

## Deliverable Format

- **Spring Security Checklist**: `File/Config | Category | Finding | Severity | Concrete Java/YAML Fix`.
