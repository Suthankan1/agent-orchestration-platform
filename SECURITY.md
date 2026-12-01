# Security Policy

## Project status

This project is currently pre-alpha and has no stable releases. Until a release support policy is published, the default branch is the primary development line; no released version is currently designated as supported.

## Reporting a vulnerability

**Please do not report security vulnerabilities through public GitHub issues, discussions, or pull requests.**

If GitHub's private vulnerability reporting is enabled for this repository, use it to submit a report. Otherwise, contact the maintainer through the [maintainer's GitHub profile](https://github.com/Suthankan1) and request a private channel for disclosure.

When reporting, include as much of the following as you can safely provide:

- a description of the vulnerability and its potential impact;
- affected commit, branch, or release, if known;
- clear reproduction steps or a proof of concept;
- relevant logs or screenshots with credentials and personal data removed;
- any suggested mitigation.

Please allow maintainers reasonable time to investigate and coordinate a fix before making details public. Do not access, modify, or exfiltrate data that does not belong to you while investigating a suspected issue.

## Security design priorities

The project intends to treat the following areas as security-sensitive:

- GitHub credentials and agent-provider credentials;
- webhook authenticity, replay protection, and duplicate delivery handling;
- subprocess execution and untrusted agent output;
- filesystem and Git worktree boundaries;
- repository permissions and pull request merge policies;
- logs, local state, and any future cloud-to-worker communication.

These are design priorities, not claims that the corresponding controls have already been implemented.
