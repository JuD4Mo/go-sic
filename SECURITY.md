# Security Policy

## Supported versions

Go(sic) is a young project. Security fixes go into the latest release and
`main`. Older releases are not patched.

| Version | Supported |
|---|---|
| Latest release | Yes |
| Older releases | No |

## Reporting a vulnerability

**Please do not open a public issue for security problems.**

Report it privately through GitHub:

1. Open the [Security tab](https://github.com/JuD4Mo/go-sic/security) of the repository.
2. Choose **Report a vulnerability**.
3. Describe the problem, the affected version (`gosic -version`) and your
   operating system, with steps or a file that reproduces it.

You will get an acknowledgement within a week. Once the problem is
confirmed, a fix is prepared and released, and you are credited in the
release notes unless you prefer otherwise. Please keep the details private
until a fix is available.

## Scope

Go(sic) is an offline desktop application with no network access and no
accounts. The areas where a vulnerability is most likely are:

- **Decoding untrusted images.** A crafted PNG, JPEG, GIF or WebP file that
  crashes the app, hangs it, or exhausts memory.
- **Clipboard paste.** Go(sic) calls external programs to read the
  clipboard: `wl-paste` or `xclip` on Linux, PowerShell on Windows. Content
  that makes these calls run something unintended is in scope.
- **Writing exports.** An export or batch-mode output that writes outside
  the location the user chose.
- **Release packages.** The Linux `install.sh` and `uninstall.sh` scripts,
  and the integrity of the published downloads (`SHA256SUMS.txt`).

Problems in Ebitengine, zenity, the Go standard library or `golang.org/x/image`
should be reported to those projects. Let us know too if Go(sic) needs to
update a dependency.
