---
name: subdomain-takeover
description: Verify subdomain takeover candidates in authorized DNS assets through ownership and controlled content evidence.
---

# Verify Subdomain Takeover

## When to use

Use when an in-scope hostname points to an apparently unbound third-party resource. Treat provider error pages and passive fingerprints as leads until claimability and control are established.

## Low-impact workflow

1. Record the hostname's DNS chain, record types, TTL, current HTTP response, and TLS behavior. Check whether the referenced resource is still bound to the asset owner or reserved by the provider.
2. Compare the observed state with the provider's current ownership process and any approved asset inventory. Do not assume a provider error string means the resource can be claimed.
3. Claim or bind a resource only when the asset owner explicitly permits that validation. Use a disposable resource and publish a harmless unique marker, then confirm it is served through the in-scope hostname. Remove the test binding when the agreed validation ends.

## Confirmation and false positives
Confirm takeover only with evidence that an unauthorized party could bind the dangling target and serve the unique marker through the affected hostname. Without a permitted claim, report a potential dangling reference and state that control is unverified. Rule out parked but owned resources, wildcard DNS or virtual-host responses, provider ownership checks, stale DNS caches, and already reserved names.

## Report and stop

Report the DNS chain, provider target, before/after HTTP evidence, ownership decision, and precise control proven. Stop before posting deceptive content, requesting certificates for impact claims, or testing cookies and login flows without separate authorization.

## References

- [OWASP WSTG v4.2: Testing for Subdomain Takeover](https://wstg.owasp.org/v4.2/4-Web_Application_Security_Testing/01-Information_Gathering/10-Testing_for_Subdomain_Takeover/)
