---
name: web-cache-private-data
description: "Verify that shared caches do not serve one test account's data to another."
---

# Verify Private Data in Web Caches

## When to use

Use when a CDN, reverse proxy, browser cache, or application cache may store authenticated or tenant-specific responses. This skill checks private-data isolation, not cache poisoning of public traffic.

## Low-impact workflow

1. Identify one benign response containing seeded data from an assessment-owned account. Read origin and intermediary cache policy, including `Cache-Control`, cache-key dimensions, and any CDN override.
2. In staging or an isolated cache namespace, request the same approved route with two owned accounts. Record cache-status headers and verify that each account receives only its own seeded data.
3. If production checks are authorized, limit them to a known test-only route and normal request volume. Observe, but do not manipulate, existing public cache keys or purge production content.
4. Compare results after logout or a test-only permission change if those transitions are in scope.

## Confirmation and false positives

Confirm a leak only when a shared cache serves one account's private test data to another account or when cache configuration provably allows that reuse. A cache hit, missing `no-store`, or stale browser back-button view alone is insufficient. Distinguish browser-private storage from shared intermediaries and application-level caches.

## Report and stop

Report the route, cache layer, cache key or policy evidence, two test identities, and minimal redacted response difference. Stop immediately on cross-account leakage. Do not poison, invalidate, or warm shared production cache entries.

## References

- [OWASP Web Cache Security Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Web_Cache_Security_Cheat_Sheet.html)
