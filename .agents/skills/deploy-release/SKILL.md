---
name: deploy-release
description: Runs pre-flight checks, builds a clean release package from deploy/, and outputs checksums for manual release approval.
disable-model-invocation: true
---
# Safe Release Build Procedure
1. Confirm `@qa` reported `PASS` on the current commit with zero unresolved blockers.
2. Scan the repo to verify `.env` files, API keys, and signing keystores are gitignored and excluded from client bundles.
3. Ask the user for explicit approval before executing the release build command in `deploy/`.
4. Output the artifact path, version number, file size, and SHA256 checksum, then stop before any upload or git tag push.