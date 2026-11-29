# Security Policy

## Reporting a Vulnerability

If you discover a security vulnerability within Arandu, please report it privately via [GitHub Security Advisories](https://github.com/aleconstancio/arandu/security/advisories/new). All security vulnerabilities will be promptly addressed.

**Please do NOT report security vulnerabilities through public GitHub issues.**

## Disclosure Policy

When the security team receives a security bug report, they will assign it to a primary handler. This person will coordinate the fix and release process, involving the following steps:

1. Confirm the problem and determine the affected versions.
2. Audit code to find any potential similar problems.
3. Prepare fixes for all releases still under maintenance.
4. Release new security versions.

## Security Best Practices

When deploying Arandu, please follow these security best practices:

- **Dependencies:** Regularly run `go mod verify` to ensure dependency integrity
- **Vulnerability Scanning:** Use `govulncheck` to scan for known vulnerabilities
- **SBOM:** Generate and review the Software Bill of Materials (SBOM) periodically
- **Updates:** Keep all dependencies up to date

## Security-Related Configuration

Review your configuration files for sensitive information:

- Never commit API keys or secrets to version control
- Use environment variables for sensitive configuration
- Enable HTTPS in production deployments
