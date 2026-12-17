---
name: jwt-oidc-auth
description: Verify JWT validation and OIDC authorization-code flow binding with owned test accounts.
---

# Verify JWT/OIDC Authentication

## When to use

Use when an in-scope application relies on JWT or OIDC tokens for sign-in or API authorization. Work only with approved endpoints, test accounts, and test-owned resources.

## Verification workflow

1. Save a valid request as the baseline. Record the token's purpose (access token or ID token), `alg`, `kid`, `iss`, `aud`, `azp`, `sub`, `exp`, and `nbf`, plus the identity the endpoint should see. Redact complete tokens in evidence.
2. Change one validation condition at a time and check whether the endpoint rejects an invalid signature, expired or not-yet-valid token, incorrect issuer or audience, or wrong token type. Use two test accounts to check token confusion without touching other users' data.
3. If headers contain `kid`, `jku`, `x5u`, or an embedded `jwk`, determine whether the server constrains key selection. Use only approved test keys and controlled callback hosts; do not target internal services.
4. Compare gateway and business endpoint behavior. Check rotation, logout, or refresh only where those flows are in scope.

## OIDC authorization-code flow

1. Read the test client's registration and authorization-server policy for exact redirect URIs, code-to-client binding, PKCE method, and any `state` or `nonce` requirements. Record which protections are supplied by the client and which by the provider.
2. With an assessment-owned client and two isolated browser sessions, compare one normal sign-in with one controlled mismatch at a time: `state` or equivalent session binding, PKCE verifier, redirect URI, and `nonce` if the request includes one. Check that the client or authorization server rejects the mismatch before creating a session. Keep authorization codes and tokens out of shared logs.
3. Verify that a test authorization code is accepted only once and by the intended client and redirect URI. Use no third-party callbacks, real-user sessions, or unapproved redirect destinations.

## Confirmation and false positives

Confirm a token-validation issue only when a token that should be rejected is accepted and produces an observable identity or authorization difference on a test resource. Confirm a flow-binding issue only when a mismatched authorization response or code produces an authenticated test session contrary to the client/provider policy. Decoding a token, a missing optional parameter, a generic HTTP 200, or cached content is insufficient. Compare baseline and modified requests, returned identity, and available logs. Rule out existing permissions, clock skew, proxy caching, and intentionally configured flow alternatives.

## Report and stop

Report the endpoint or flow step, token or code type, single change, expected and actual identity/session, minimum reproducible evidence, and affected validation boundary. Mask tokens, codes, keys, and personal data. Stop after confirming the access boundary; stop immediately if real credentials or production user data appear.

## References

- [OpenID Connect Core 1.0](https://openid.net/specs/openid-connect-core-1_0.html)
- [OWASP OAuth 2.0 Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/OAuth2_Cheat_Sheet.html)
- [IETF RFC 7519: JSON Web Token](https://www.rfc-editor.org/rfc/rfc7519.html)
