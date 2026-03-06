# Security Policy

## Supported Versions

| Version | Supported          |
|---------|--------------------|
| 1.0.x   | ✅ Yes             |
| < 1.0   | ❌ No              |

## Reporting a Vulnerability

If you discover a security vulnerability in Morpheus, please report it responsibly.

**Do NOT open a public GitHub issue for security vulnerabilities.**

### How to Report

1. Email: Send details to the repository owner via GitHub's private vulnerability reporting
2. Include:
   - Description of the vulnerability
   - Steps to reproduce
   - Potential impact
   - Suggested fix (if any)

### What to Expect

- **Acknowledgment**: Within 48 hours
- **Assessment**: Within 1 week
- **Fix**: Depending on severity, within 1-4 weeks
- **Disclosure**: Coordinated disclosure after fix is released

### Scope

Security issues in the following areas are in scope:
- PII detection/masking bypass
- Tokenizer key exposure
- AES encryption weaknesses in tokenizer
- Audit logger bypass
- Input validation bypass leading to code execution
- Denial of service through crafted input

### Out of Scope

- Issues in dependencies (report to upstream)
- Performance issues
- Feature requests
