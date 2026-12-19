# Security Policy

This policy covers the environments-controller repository. The other
BlanketOps Environments repositories version independently; for each, only
the latest release is supported.

## Supported Versions

This project is pre-1.0. Security fixes are only made for the latest
released minor version — older releases do not receive patches.

| Version | Supported          |
| ------- | ------------------ |
| 0.7.x   | :white_check_mark: |
| < 0.7   | :x:                |

## Reporting a Vulnerability

Please **do not** open a public GitHub issue for security vulnerabilities.

Report vulnerabilities privately by emailing **ntlaletsi86@gmail.com** with:

- a description of the issue and its impact;
- the affected version (or commit) of the controller;
- steps to reproduce, and any relevant logs or proof-of-concept code.

## What happens next

- You should receive an acknowledgement within 5 business days.
- We'll follow up with an assessment and, if accepted, a target timeline
  for a fix once the issue is confirmed.
- If declined, we'll explain why (e.g. out of scope, not reproducible, or
  intended behavior).
- We keep you informed while the fix is prepared, and credit you in the
  advisory unless you ask us not to.

## Disclosure

Please give us a reasonable window to ship a fix before any public
disclosure. Once a fixed release is available, we publish a GitHub security
advisory in this repository describing the issue, the affected versions and
the fix.

## Security practices

How this repository is secured today.

### Static and dependency scanning

- CodeQL static analysis (Go) runs report-only on pull requests, pushes to
  `main` and weekly.
- Gosec static security analysis runs on pull requests and pushes to
  `main`.
- govulncheck scans for reachable vulnerabilities in the dependency tree on
  pull requests and weekly.
- Trivy scans the built container image for vulnerabilities on pull
  requests and weekly.

### Dependency hygiene

- Dependabot keeps Go module and GitHub Actions dependencies current with
  weekly pull requests.

### Release integrity

- Container images are built with [ko](https://ko.build) and published to
  GHCR.
- Every published image carries a GitHub native build-provenance
  attestation (SLSA), generated with `actions/attest-build-provenance`.

### Repository controls

- Branch rulesets require verified commit signatures on every branch and
  tag. `main` and `develop` additionally require pull requests and block
  force-pushes and deletion.
- Vulnerability reports are handled privately (see
  [Reporting a Vulnerability](#reporting-a-vulnerability)); public issues
  are not used for security reports.
