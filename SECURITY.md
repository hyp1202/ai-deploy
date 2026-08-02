# Security policy

## Supported versions

Security fixes are provided for the latest minor release. Release checksums are published with every supported binary.

## Reporting a vulnerability

Do not open a public Issue for a vulnerability or suspected credential exposure. Use the private security advisory channel in GitHub. Include the affected version, a minimal reproduction with synthetic data, and expected impact.

Never send real `.env` files, license keys, access tokens, private keys, cookies, production database dumps, or complete commercial source. Rotate any real credential that may already have been exposed.

Public repository scans must be treated as untrusted input. The reference Worker does not execute project code, hooks, package managers, builds, Compose, or containers.
