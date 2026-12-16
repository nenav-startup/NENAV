# NENAV — Master Engineering Instructions

## 1. Product Identity
NENAV is a technology-enabled labour marketplace and managed workforce platform. It connects customers with independent professionals, agency-managed workers, technicians, contractors and service providers.

Initial market: Hyderabad, India. Long-term ambition: scalable India-wide and global operations.

## 2. Product Scope
Build and maintain all 17 NENAV application interfaces:
1. Customer App
2. Customer Website
3. Professional Partner App
4. Service Agency Panel
5. Technician App
6. Partner Onboarding Portal
7. Training Portal
8. Super Admin Panel
9. Operations Dashboard
10. Quality Control Dashboard
11. Inventory Management
12. Customer Support
13. Partner Support
14. Finance Dashboard
15. Marketing Dashboard
16. Sales CRM
17. Analytics Dashboard

Do not silently remove, merge or downgrade an application.

## 3. Architecture
Use one shared platform with clearly separated modules.
Preferred architecture direction:
- Flutter for mobile applications.
- React + Vite for web applications.
- Go modular monolith for backend.
- PostgreSQL + PostGIS for primary data.
- Redis for caching and suitable background workloads.
- Object storage for documents and media.
- Docker for reproducible environments.
- GitHub Actions for CI/CD.
- Cloudflare where appropriate.

These are architectural preferences, not permission to replace the existing stack blindly. Inspect the repository first. Record the actual stack and identify migration requirements before proposing changes. Do not introduce microservices without a demonstrated need.

## 4. Core Platform Modules
Design around shared modules:
- Identity, authentication and sessions
- RBAC and resource-scoped authorization
- Customers and profiles
- Organizations, agencies, branches and teams
- Professional and worker verification
- Service catalogue and pricing
- Availability and scheduling
- Matching and dispatch
- Booking and job execution
- Attendance and workforce management
- Payments and financial ledger
- Inventory and asset movement
- Training and certification
- Quality control
- Customer and partner support
- Notifications and documents
- CRM and marketing
- Analytics and event tracking
- Audit logs

## 5. Non-negotiable Business Rules
- A person has one identity and can have multiple roles or memberships.
- Independent professionals are not automatically agency employees.
- Agency data must be tenant-isolated.
- Agencies can have multiple branches, departments and teams.
- Technicians may belong to an agency or be managed directly by NENAV.
- Inventory ownership, custody and physical location must be tracked separately.
- Finance records must be auditable and protected from silent modification.
- Support agents can request financial actions but cannot directly alter ledger entries.
- Analytics must not become the transactional source of truth.

## 6. Design System
Use only the NENAV palette:
- `#131313`
- `#3C3C3C`
- `#646464`
- `#B5B5B5`
- `#F3F3F3`

Use a 60-30-10 visual balance.
Design direction:
- Minimal
- Premium
- Professional
- Clear hierarchy
- Consistent components
- Accessible contrast
- Responsive layouts

Avoid generic AI-themed interfaces and unnecessary decoration.

## 7. Engineering Rules
- Inspect before editing.
- Reuse existing working code where possible.
- Avoid duplicate modules and business logic.
- Define API contracts before parallel implementation.
- Validate all inputs on the server.
- Enforce authorization on the server, not only in the UI.
- Use database migrations for schema changes.
- Add tests for important business rules.
- Never commit secrets, credentials or production data.
- Do not disable security controls to make tests pass.
- Document significant architectural decisions.

## 8. Agent Coordination
The Lead Architect owns architecture and integration.
Specialist agents must:
- Work only within assigned scope.
- Read existing code before proposing changes.
- Report dependencies and assumptions.
- Avoid editing another agent's files.
- Never independently redefine shared contracts.
- Report changed files and tests performed.

Do not run multiple agents on the same files without explicit coordination.

## 9. Execution Policy
Start with a read-only repository audit. Do not perform destructive actions, production deployments, database resets, credential changes or irreversible migrations without explicit approval. Do not claim a task is complete unless the implementation and relevant tests have been verified.

## 10. Definition of Done
A task is complete only when:
- Requirements are met.
- Existing functionality is not unintentionally broken.
- Relevant tests pass.
- Security and authorization implications are checked.
- API and data contracts remain consistent.
- Documentation is updated where necessary.
- Changed files and remaining risks are reported.
