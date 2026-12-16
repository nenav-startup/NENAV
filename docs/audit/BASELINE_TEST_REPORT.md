# NENAV — Baseline Test & Build Report (Phase 0)

**Date:** 2026-12-01

| Target | Command | Result | Details |
| :--- | :--- | :--- | :--- |
| **Ecosystem Integrity** | `./scripts/validate-ecosystem.sh` | **PASS** | All core files and 5 submodule gitlinks valid |
| **Go Backend** | `go test -count=1 ./...` | **PASS** | `internal/config`, `internal/repository/postgres`, `tests` passed |
| **Algorithms Service** | `.venv/bin/pytest -v` | **PASS** | `5 passed` in `0.31s` |
| **Support Portal** | `npm run build` | **PASS** | `2181 modules transformed`, built in `253ms` |
| **Admin Portal** | `npm run build` | **PASS** | `1850 modules transformed`, built in `214ms` |
| **Customer Web** | `npm run build` | **PASS** | `1891 modules transformed`, built in `495ms` |
| **Professional App** | `flutter analyze --no-pub && flutter test --no-pub` | **PASS** | `No issues found!`, `112` tests passed |
| **Customer App (`repositories/NENAV-USER`)** | `flutter analyze --no-pub && flutter test --no-pub` | **FAIL (1)** | `1` deprecation info (`withOpacity`); `248` tests passed, `1` failed (`test/screenshot_generator_test.dart: Capture screens to PNG`) |
