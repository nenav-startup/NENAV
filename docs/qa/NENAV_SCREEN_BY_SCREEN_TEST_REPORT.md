# NENAV — Screen-by-Screen & Application Test Report

| Application | Discovered Screens / Views | Tested Method | Passed | Failed | Blocked | Notes |
|---|---|---|---|---|---|---|
| **Customer Mobile (`customer-app`)** | ~145 views/sheets across 33 routes | `flutter analyze` + `flutter test` (`249` cases across 20 files) | `248` assertions | `1` (`mvp_gap #5`) + `17` golden diffs | Live device/SMS/Razorpay | Flows 1–13 widget trees render; golden masters stale (`BUG-007`). |
| **Professional Mobile (`professional-app`)** | `159` screens (`122` routed + `37` shell/pushed) | `flutter analyze` + `flutter test` (`112` cases across 8 files) | `112` assertions | `0` | Live backend on device; KYC/earnings still mock | Auth/check-in `'1234'` bypass removed; `MockDataStore` remains on KYC/earnings (`BUG-003`). |
| **Customer Web (`customer-web`)** | `5` tabs + `24` modal views | `vite build` + HTTP `200` (`:5176`) | Build + HTTP `200` | `0` | Chrome DOM interaction | Interactive DOM clicks blocked (`BUG-005`). |
| **Admin Web (`admin-web`)** | `8` tabs + Auth modal | `vite build` + HTTP `200` (`:5173`) | Build + HTTP `200` | `0` | Chrome DOM interaction | Interactive DOM clicks blocked (`BUG-005`). |
| **Support Portal (`support-portal`)** | Auth + `3` tabs (`intake`, `status`, `queue`) | `vite build` + HTTP `200` (`:5174`) | Build + HTTP `200` | `0` | Chrome DOM interaction | Interactive DOM clicks blocked (`BUG-005`). |
| **Help Center (`help-center`)** | List + Search + `5` tabs + `12` articles | `vite build` + HTTP `200` (`:5175`) | Build + HTTP `200` | `0` | Chrome DOM interaction | Static local markdown verified via Vite build. |
| **Professional Web (`professional-web`)** | `0` (`.gitkeep` only) | Directory inspection | — | — | — | Marked `NOT APPLICABLE` (`BUG-004`). |
