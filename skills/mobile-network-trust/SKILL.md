---
name: mobile-network-trust
description: Verify mobile transport and server identity checks with controlled app and endpoint evidence.
---

# Review Mobile Network Trust

## When to use

Use when an in-scope mobile app sends authentication or sensitive data to network services. Test on a controlled device, test account, and production-equivalent build, with endpoints and proxy behavior approved in advance.

## Low-impact workflow

1. Inventory the app's approved endpoints and read its Android Network Security Configuration, iOS App Transport Security settings, or equivalent platform policy.
2. Observe ordinary app requests to approved test endpoints and record the negotiated TLS version, hostname, certificate chain, and whether sensitive test data is sent.
3. Where the owner has a controlled test server, present one intentionally invalid certificate condition at a time and check that the app refuses the connection before sending a protected test marker.
4. Compare static policy and observed behavior across relevant app variants and network paths; remove test certificates and profiles from the controlled device afterward.

## Confirmation and false positives

Confirm only when the app accepts an invalid server identity or sends protected test data over a disallowed transport under the approved threat model. A proxy connection failure alone does not prove robust validation. Development overrides, enterprise trust stores, VPNs, and certificate pinning can change test results; note which applied.

## Report and stop

Report the build, endpoint, certificate condition, expected and actual connection decision, and minimal test evidence. Do not intercept production users, bypass pinning on their devices, or redirect live credentials. Stop after one controlled proof.

## References

- [OWASP MASVS-NETWORK](https://mas.owasp.org/MASVS/08-MASVS-NETWORK/)
- [OWASP Mobile Application Security Testing Guide](https://mas.owasp.org/MASTG/)
