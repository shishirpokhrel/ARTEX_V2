---
name: software-artifact-provenance
description: Verify deployed artifact identity, provenance, and dependency records through read-only evidence.
---

# Software Artifact Provenance

## When to use

Use when a pentest includes build and deployment integrity for an application, container image, or package. The check asks whether the deployed bits can be traced to an approved source and build.

## Low-impact workflow

1. Record the deployed artifact digest and source registry or package repository from the running environment, not just a mutable tag or version label.
2. Retrieve the approved SBOM, signature, and provenance attestation from the owner's build system. Cryptographically verify the signature and attestation against approved trust roots and verifier policy before trusting their claims.
3. After verification, compare the attested subject digest, issuer, source revision, and builder identity with the deployed digest and approved release. Review missing, mismatched, or unverifiable evidence as separate conditions.
4. Record the digest, attestation reference, verifier version, trusted identity/policy, and result. Do not execute or rebuild the artifact.

## Confirmation and false positives

Confirm an integrity gap when the deployed digest lacks required cryptographically verified provenance or does not match the approved release. Unverified attestation claims, a signature from an untrusted identity, and an SBOM alone do not establish artifact identity or safety. An image tag can move without changing the deployment record.

## Report and stop

Report the exact artifact, policy requirement, verification result, and remediation path. Stop at verification evidence; do not pull untrusted artifacts into a privileged environment or alter deployment pipelines.

## References

- [SLSA v1.2: Verifying Artifacts](https://slsa.dev/spec/v1.2/verifying-artifacts)
- [NIST SP 800-218: Secure Software Development Framework](https://csrc.nist.gov/pubs/sp/800/218/final)
