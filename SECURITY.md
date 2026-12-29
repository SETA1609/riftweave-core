# Security Policy

Modified: 2026-11-02

## Scope

`riftweave-core` is a **data-first** project: JSON game data validated against JSON
Schemas. The executable code in the repository is tooling around that data:

- `ruleset/scripts/` — schema validation, reference checks, and their unit tests,
- `Dockerfile` — the immutable validation image,
- `container/`, `.devcontainer/`, `scripts/`, and `tools/devops/` — the dev toolchain,
  the agent image, and the host CLI that runs them,
- the GitHub Actions workflow under `.github/workflows/`.

There is no network service and no runtime engine shipped from this repository. The
realistic security surface is the **supply chain and tooling**: the validation
script, its Python dependency (`jsonschema`), the host CLI's dependency
`devops-tools` (pinned to a commit SHA, also run by the rebase workflow), the container images (Python, Node,
Claude Code, uv), and the CI workflow configuration.

## Supported versions

Only the `main` branch is supported. Fixes are applied to `main`; there are no
long-lived release branches at this time.

## Reporting a vulnerability

Please report security issues **privately** — do not open a public issue for
anything you believe may be sensitive.

1. Preferred: open a private report via GitHub's
   [private vulnerability reporting](https://docs.github.com/en/code-security/security-advisories/guidance-on-reporting-and-writing-information-about-vulnerabilities/privately-reporting-a-security-vulnerability)
   ("Report a vulnerability" under the repository's **Security** tab).
2. Alternatively, email the maintainers at `<security-contact@example.com>`
   *(replace with the project's real security contact)*.

Please include:

- a description of the issue and its impact,
- steps to reproduce (e.g. a malicious data/schema file, a CI configuration
  weakness, or a dependency concern), and
- any suggested remediation.

## What to expect

- **Acknowledgement** within 5 business days.
- An assessment and, where applicable, a fix on `main`.
- Credit in the fix commit or release notes if you would like it.

Because this project ships no runtime binary, most reports will be handled as normal
code/CI fixes rather than coordinated security releases. We will treat genuinely
sensitive reports (e.g. a CI secret exposure or a supply-chain compromise) with the
appropriate urgency and discretion.
