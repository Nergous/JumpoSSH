# Security policy

JumpoSSH stores credentials and opens SSH connections for you, so security reports are taken seriously.

## Supported versions

Only the latest released version receives security fixes.

| Version | Supported |
| --- | --- |
| latest 1.x | yes |
| older | no |

## Reporting a vulnerability

**Please do not open a public issue for a security problem.**

Use GitHub's private reporting: open the
[Security tab](https://github.com/Nergous/JumpoSSH/security/advisories/new) of the repository and choose
*Report a vulnerability*. If that is not possible, write to **nergous6@yandex.ru** with the subject
`JumpoSSH security`.

Please include:

- the affected version and operating system;
- what an attacker can do, and what they need (network position, local access, a crafted file or link);
- the steps to reproduce, or a proof of concept;
- whether you intend to publish the finding and when.

You can expect an acknowledgement within about a week and a fix or a status update within a month. Reporters are
credited in the release notes unless they ask not to be.

## Scope

In scope: handling of passwords and keys, the credential store and the plain-text fallback, host key verification and
`known_hosts`, the encrypted export format, the update mechanism and its signature check, the `jumpossh://` link
handler and the single-instance channel, SFTP path handling and the external-editor feature.

Out of scope: weaknesses of the SSH protocol or of a server you connect to, attacks that need an already compromised
operating system account, and denial of service by a server you chose to connect to.

## Good to know

- Passwords live in the system credential store (Windows Credential Manager, Secret Service/GNOME Keyring/KWallet).
  Where none is available they are kept in plain text in `servers.json`; the program shows a banner then.
- A changed host key is never accepted silently.
- Release builds accept an update only when the manifest signature verifies against the public key built into the
  program.
