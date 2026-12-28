# Security Policy

## Supported Versions

We currently support the following versions of **witr** with security updates:

| Version | Supported |
| ------- | --------- |
| 0.5.x   | :white_check_mark: |
| < 0.5   | :x: |

on these operating systems:

| OS | Supported |
| ------- | --------- |
| macOS   | :white_check_mark: |
| Linux   | :white_check_mark: |
| Windows | :white_check_mark: |
| FreeBSD | :white_check_mark: |

See our [Feature Compatibility Matrix](README.md#91-feature-compatibility-matrix) for more details.

## Reporting a Vulnerability

We take the security of **witr** seriously. If you believe you have found a security vulnerability, please report it to us responsibly.

**How to report:**

Use the "Report a vulnerability" button in the repository’s [Security](https://github.com/pranshuparmar/witr/security) tab on GitHub to submit your report privately. Only maintainers and the reporter will see the submission.

**What to include in your report:**

- A description of the vulnerability.
- Steps to reproduce the issue (including any sample code or configuration).
- Potential impact of the vulnerability.
- Any suggested mitigations or fixes.

## Our Response Process

1. **Acknowledgment**: We will acknowledge receipt of your report as soon as we can.
2. **Investigation**: We will investigate the report and determine the severity and impact.
3. **Fix**: If a vulnerability is confirmed, we will work on a fix and release a new version as soon as possible.
4. **Disclosure**: We will coordinate the disclosure of the vulnerability with you to ensure that users have time to update.

## Running witr as root

witr only reads, unless you use the actions in its interactive mode (kill, terminate, hang up, interrupt, pause, resume, renice). As root, those actions reach every process, so don't let anyone run witr with `sudo` without a password unless you'd trust them with root.

The same goes for `sudo witr mcp`: it can't change anything, but the AI app that starts it then sees every user's processes, with their command lines.

As root, witr runs helper programs such as `docker`, `crictl` or `tmux` as root only from folders that only root can change. A copy elsewhere in `PATH` runs as the user who ran `sudo`, or not at all, so a program planted in a folder a user can write to never runs as root. Windows has no such rule: there, a witr run as Administrator finds helper programs through `PATH`, as any other elevated command does.
