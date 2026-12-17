---
name: cloud-object-storage-exposure
description: Verify Amazon S3 access boundaries with policy evidence and owned canaries.
---

# Amazon S3 Storage Exposure

## When to use

Use for in-scope Amazon S3 buckets and access points that might allow anonymous, cross-account, or overly broad access.

## Low-impact workflow

1. Inventory the approved S3 bucket, AWS account, access points, CDN path, and intended readers/writers. Obtain bucket and access-point policies, ACLs, Block Public Access settings, and IAM grants from read-only management views.
2. Evaluate effective public and cross-account access, including policy conditions and AWS Organizations guardrails. Distinguish public listing, object read, object write, and administrative control.
3. If the rules explicitly permit a live check, request only an owner-created, nonsensitive canary object once with the intended anonymous or test identity. Do not enumerate names or download real objects.
4. Record the policy versions, access analyzer result, canary identifier, request time, response, and the expected access rule.

## Confirmation and false positives

Confirm exposure only when effective S3 policy or an approved canary shows access beyond the intended audience. A public bucket name, accessible CDN cache, or one denied request does not establish the underlying S3 policy. Account-level Block Public Access settings and signed URLs can change the result.

## Report and stop

Report the resource and principal boundary, permitted action, conditions, and the narrowest evidence. Stop immediately if a real object or unrelated tenant data appears. Do not alter policies, write objects, or bulk-list storage.

## References

- [Amazon S3 Block Public Access](https://docs.aws.amazon.com/AmazonS3/latest/userguide/access-control-block-public-access.html)
- [IAM Access Analyzer for S3](https://docs.aws.amazon.com/AmazonS3/latest/userguide/access-analyzer.html)
