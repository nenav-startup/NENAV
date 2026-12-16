---
trigger: model_decision
description: Apply when designing NENAV architecture, modules, APIs, database schemas, integrations or shared contracts.
---

# NENAV Architecture Rules

- Prefer a modular monolith until there is a measured reason to split services.
- Establish module ownership and API contracts before parallel development.
- Use shared identity and authorization.
- Enforce agency tenant isolation.
- Use explicit database migrations.
- Avoid duplicate business logic across applications.
- Record significant architecture decisions.
- Never change a shared contract without documenting its impact.
