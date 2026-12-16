---
trigger: model_decision
description: Apply when implementing or reviewing authentication, authorization, APIs, payments, personal data, infrastructure or security-sensitive code.
---

# NENAV Security Rules

- Enforce authorization on the server.
- Validate and normalize untrusted inputs.
- Never expose secrets in source code, logs or client applications.
- Use secure session and token handling.
- Enforce tenant isolation in database queries.
- Protect sensitive personal and financial data.
- Use audit trails for privileged actions.
- Review dependencies and configuration for known risks.
- Never disable security checks to bypass a failing test.
- Require explicit approval for production or destructive operations.
