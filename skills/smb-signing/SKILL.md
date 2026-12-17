---
name: smb-signing
description: Review SMB signing requirements on authorized clients and servers without relay probes.
---

# Review SMB Signing

## When to use

Use for an authorized assessment of SMB client and server policy, particularly file servers, domain services, and management hosts. Inspect the actual effective configuration rather than inferring it from an operating-system version.

## Low-impact workflow

1. Identify approved SMB servers, client groups, and network zones from asset and policy inventory. Distinguish inbound server connections from outbound client connections.
2. Read effective signing requirements on a representative set of servers and clients with administrative inventory or policy reports. Record whether signing is required, merely supported, or overridden by policy.
3. Review approved guest access and device exceptions, then compare the observed policy with Microsoft's current SMB guidance and the organization's baseline.
4. Where permitted, use only an ordinary connection to an owned test share to confirm the negotiated signing state; do not read unrelated files or alter share contents.

## Confirmation and false positives

Confirm a gap when a required SMB path negotiates without signing despite a policy requiring it. A client setting does not establish the server setting, and a default for a product release may be superseded by group policy. A failed connection or a banner is insufficient to conclude that signing is enforced everywhere.

## Report and stop

Report the client/server pair or policy scope, effective requirement, observed negotiation if tested, and exception owner. Do not perform credential relay, password attempts, share writes, or broad host sweeps. Stop after the first controlled confirmation.

## References

- [Microsoft: SMB signing behavior and configuration](https://learn.microsoft.com/en-us/windows-server/storage/file-server/smb-signing)
