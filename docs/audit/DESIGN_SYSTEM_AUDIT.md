# NENAV — UI & Design System Audit (Phase 1.4)

**Audit Date**: 2026-12-01  
**Auditor**: Research Analyst  
**Scope**: Canonical specs (`DESIGN.md`, `RULES.md`, `WIREFRAMES.md`) and all 5 client surfaces (`customer-app`, `customer-web`, `professional-app`, `admin-web`, `support-portal`).  
**Source Code Modification**: None (read-only audit).

---

## 1. Executive Summary & Overall Verdict

**Verdict: FAIL (Critical Design-System Drift Across All 5 Client Surfaces)**

While NENAV's canonical mobile specification (`DESIGN.md` and `WIREFRAMES.md`) mandates a **strict 5-atom grayscale ("Cleymorphic") palette** (`#131313`, `#3C3C3C`, `#646464`, `#B5B5B5`, `#F3F3F3`) with a **60/30/10 hierarchy** and **zero chromatic colors** (except realistic human photography), **none of the five client surfaces currently comply**:

1. **Specification Conflict (P0)**: `DESIGN.md`, `RULES.md`, and `WIREFRAMES.md` contradict each other on both the 5-atom grayscale values and the web palette.
2. **Customer Mobile (`customer-app`) (P0)**: `nenav_colors.dart` embeds non-canonical chromatic/brand tokens (`#C7A15A` gold, `#2E7D32` green, `#ED6C02` amber, `#D32F2F` red, `#111111`, `#1A1A1A`, `#F6F4EF`), and feature screens hardcode `Color(0xFFC7A15A)` (39 occurrences), `Color(0xFFB88A3B)` (37), `Color(0xFFDC2626)` (16), `Color(0xFF34C759)` (iOS green), `LinearGradient`s (6), and raw Material buttons (18) bypassing `NenavButton`.
3. **Professional Mobile (`professional-app`) (P0)**: Operates an entirely separate, unapproved 4-color "Partner" palette (`#0B0B0B` 848x, `#F5F5F5` 606x, `#FFC300` bright yellow-gold 562x, `#2C2C2C` 554x), plus `Colors.green` (21x), `Colors.red` (10x), and 50 raw Material buttons. `ThemeNotifier` is also disconnected from `main.dart`.
4. **Customer Web (`customer-web`) (P1)**: `tokens.css` was partially migrated to a dark Charcoal/Ivory/Gold theme (`#1A1A1A`, `#F6F4EF`, `#C7A15A`), while `components.css`, `global.css`, and JSX views still hardcode the old Navy/Saffron/Tailwind colors (`#059669` 34x, `#DC2626` 16x, `#0284C7` 15x, `#FF7A00` 13x, `#0F2844` 8x, `#FFF` 46x), creating dark/light token collisions.
5. **Admin Web (`admin-web`) & Support Portal (`support-portal`) (P1–P2)**: `admin-web` mixes `#131313`/`#F3F3F3` with unapproved Tailwind chromatic colors (`#4ADE80`, `#22C55E`, `#FACC15`, `#38BDF8`, `#F87171`) and has no mobile/tablet breakpoints; `support-portal` uses an isolated light-only Slate/Blue theme (`#F8FAFC`, `#2563EB`) with no dark mode and non-responsive grids.

---

## 2. Priority Matrix Summary

| Priority | Count | Definition |
| :--- | :--- | :--- |
| **P0 (Blocker)** | 4 | Direct violation of canonical 5-atom palette / 60-30-10 rule, spec contradiction, or broken theme wiring |
| **P1 (High)** | 6 | Token bypasses, hardcoded colors/styles, raw Material/HTML controls, WCAG contrast failures |
| **P2 (Medium)** | 5 | Missing spacing scale, responsive breakpoints, unimplemented animations, viewport zoom lock |
| **P3 (Low)** | 3 | Legacy token aliases, minor height/radius drift, inline styles in internal tools |
| **P4 (Info)** | 1 | Documentation alignment / cross-surface token governance |

---

## 3. Canonical Specification Audit (`DESIGN.md`, `RULES.md`, `WIREFRAMES.md`)

| Finding ID | Priority | Spec Contradiction / Gap | Evidence |
| :--- | :--- | :--- | :--- |
| **SPEC-01** | **P0** | **Grayscale atom mismatch between `DESIGN.md` and `RULES.md`** | `DESIGN.md:55-61` and `WIREFRAMES.md:24-30` define `c1=#131313, c2=#3C3C3C, c3=#646464, c4=#B5B5B5, c5=#F3F3F3`. `RULES.md:144-149` defines `#131313, #202020, #2B2B2B, #4D4D4D, #F3F3F3`. |
| **SPEC-02** | **P0** | **Web palette mismatch between `DESIGN.md` and `RULES.md`** | `DESIGN.md:85-93` specifies Deep Trust Slate (`#0F2844`, `#1E3E62`) and Energetic Saffron (`#FF7A00`, `#E66D00`). `RULES.md:152` specifies Navy (`#0A1128`, `#001F54`) and Saffron (`#FF6B35`, `#FF8C42`). Neither matches `customer-web/src/styles/tokens.css` (`#111111`, `#1A1A1A`, `#F6F4EF`, `#C7A15A`). |
| **SPEC-03** | **P2** | **No formalized Flutter spacing scale** | `DESIGN.md:178` acknowledges no formal spacing scale exists in Flutter (ad-hoc `EdgeInsets` values `4, 6, 8, 10, 12, 14, 16, 18, 20, 22, 26, 80`). |
| **SPEC-04** | **P2** | **Empty/error state components marked missing in spec** | `DESIGN.md:492, 509` states no formalized empty or error state components exist, yet `NenavEmptyState` (`nenav_empty_state.dart`) and `NenavErrorState` (`nenav_error_state.dart`) exist in both mobile apps. `DESIGN.md` is stale (dated `2026-09-08`). |

---

## 4. Client Surface Audits

### 4.1 Customer Mobile (`customer-app`)
**Root**: `.worktrees/NENAV-USER-rebuild/apps/mobile/customer-app/lib/` (77 `.dart` files)

| Category | Status | Priority | Evidence & Findings |
| :--- | :--- | :--- | :--- |
| **Palette & 60/30/10** | **FAIL** | **P0** | `core/theme/nenav_colors.dart:41-65` defines unapproved chromatic & off-palette tokens (`success: 0xFF2E7D32`, `warning: 0xFFED6C02`, `error: 0xFFD32F2F`, `gold/nenavGold: 0xFFC7A15A`, `ink: 0xFF111111`, `charcoal: 0xFF1A1A1A`, `ivory: 0xFFF6F4EF`, `darkSurfaceRaised: 0xFF262629`). Light mode `surfaceElevated` (`nenav_colors.dart:107`) uses `#FFFFFF` instead of `c4`/`c5`. |
| **Chromatic Leaks** | **FAIL** | **P0** | Feature screens hardcode chromatic colors directly: `Color(0xFFC7A15A)` (39x), `Color(0xFFB88A3B)` (37x), `Color(0xFFDC2626)` (16x). Examples: `home_screen.dart:288` (`0xFF2E7D32`), `home_screen.dart:644` (`0xFF34C759` iOS green), `home_screen.dart:1099` (`0xFFC7A15A`), `location_picker_modal.dart:146-317`, `notification_center_modal.dart:134` (`Colors.orangeAccent`), `otp_verification_screen.dart:340-674` (`0xFFDC2626`, `0xFF16A34A`, `0xFFB88A3B`), `phone_auth_screen.dart:140-348`. |
| **Gradients** | **FAIL** | **P1** | 6 `LinearGradient` usages violate `DESIGN.md:596` ("Do not use gradients in Flutter"), e.g. `home_screen.dart:335, 351, 982`. |
| **Typography** | **WARN** | **P1** | `core/theme/nenav_typography.dart` defines 13 styles (`h1`–`h3`, `bodyLarge/Medium/Bold/Small`, `caption/Bold`, `button`, `counter`, `display`, `micro`) using `.SF Pro Text`. However, **148 inline `TextStyle(...)` calls** bypass `NenavTypography.*`. |
| **Spacing & Grid** | **WARN** | **P2** | **290 `EdgeInsets.*` calls** with no `NenavSpacing` token class; horizontal padding and section gaps vary ad-hoc. |
| **Border Radius** | **PASS (with drift)** | **P3** | `core/theme/nenav_radius.dart` defines both legacy (`xs: 6, sm: 10, md: 16, lg: 22, xl: 28`) and spec (`tiny: 8, compact: 12, normal: 16, major: 20, large: 24, feature: 28, hero: 32`) scales, creating dual naming conventions. |
| **Elevation & Shadows** | **WARN** | **P1** | `core/theme/nenav_shadows.dart:156` hardcodes `Color(0xFF262626)` (dark) and `Color(0xFFE2E4E8)` (cool blue-grey) instead of `c2`/`c4`. `nenav_bottom_nav.dart:37` hardcodes `0xFF222225` and `0xFFE0E0E5`. |
| **Dark / Light Mode** | **WARN** | **P1** | `ThemeNotifier` (`theme_provider.dart`) defaults to `ThemeMode.dark` and is wired in `main.dart:80-82`. However, `nenav_colors.dart:94` maps dark `textMuted` to `c3` (`#646464`) on `c1` (`#131313`), yielding ~3.1:1 contrast (fails WCAG AA 4.5:1). |
| **Reusable Components** | **WARN** | **P1** | Shared components (`NenavButton`, `NenavCard`, `NenavInput`, `NenavStatusBadge`, `NenavBottomNav`) exist, but **18 raw Material buttons** (`ElevatedButton`, `TextButton`, `OutlinedButton`) are used directly in `home_screen.dart:1284,1288`, `active_job_screen.dart:129-493`, `account_screen.dart:1113-1439`, `profile_setup_screen.dart:122,350`, etc. |
| **Interactive States** | **WARN** | **P2** | `NenavButton` implements press scale (`0.97`, 100/140ms) and `HapticFeedback.lightImpact()`. `NenavStatusBadge` (`nenav_status_badge.dart:32-42`) accepts `showPulse`, but renders a **static** `Container` with no pulse animation. `NenavBottomNav` height is `72px` (`nenav_bottom_nav.dart:47`) vs `68px` in `DESIGN.md:262`. |
| **Responsive Layouts** | **WARN** | **P2** | 15 `MediaQuery`/`LayoutBuilder` usages; mobile-only single-column layout without tablet/foldable breakpoints. |

---

### 4.2 Professional Mobile (`professional-app`)
**Root**: `repositories/NENAV-PROF/apps/mobile/professional-app/lib/` (225 `.dart` files)

| Category | Status | Priority | Evidence & Findings |
| :--- | :--- | :--- | :--- |
| **Palette & 60/30/10** | **FAIL** | **P0** | `core/theme/nenav_colors.dart:44-62` introduces an unapproved 4-color Partner palette: `partnerCanvas` (`#F5F5F5`), `partnerDominantBlack` (`#0B0B0B`), `partnerGold` (`#FFC300`), `partnerCharcoal` (`#2C2C2C`). Across 225 files, `partnerDominantBlack` is used **848x**, `partnerCanvas` **606x**, `partnerGold` **562x**, `partnerCharcoal` **554x**. |
| **Chromatic Leaks** | **FAIL** | **P0** | Direct chromatic usage across screens: `Colors.green` (21x), `NenavColors.error` (20x), `NenavColors.success` (16x), `Colors.red` (10x), `NenavColors.warning` (7x), `Color(0xFFD32F2F)` (4x), `Colors.orange` (e.g. `schedule_screen.dart:222,243,301,306`). |
| **Dark / Light Mode** | **FAIL** | **P0** | `main.dart:46` hardcodes `themeMode: ThemeMode.system` and never instantiates `ThemeNotifier` (`theme_provider.dart`), preventing in-app dark/light switching. On the positive side, `nenav_colors.dart:42,103` fixes dark `textMuted` to `_darkMuted = Color(0xFF808080)` (4.5:1 WCAG AA on `#131313`). |
| **Gradients** | **FAIL** | **P1** | 2 `Gradient` usages in violation of `DESIGN.md:596`. |
| **Reusable Components** | **FAIL** | **P1** | **50 raw Material buttons** (`ElevatedButton`, `TextButton`, `OutlinedButton`) bypass `NenavButton`. |
| **Typography & Spacing** | **WARN** | **P2** | `nenav_typography.dart` matches `customer-app` (plus `body = bodyMedium` alias), with 36 inline `TextStyle()` calls and **828 `EdgeInsets.*` calls** without a spacing token scale. |
| **Responsive Layouts** | **WARN** | **P2** | Only 7 `MediaQuery`/`LayoutBuilder` usages across 225 files. |

---

### 4.3 Customer Web (`customer-web`)
**Root**: `repositories/NENAV-USER/apps/web/customer-web/src/` (51 files)

| Category | Status | Priority | Evidence & Findings |
| :--- | :--- | :--- | :--- |
| **Design Tokens vs CSS** | **FAIL** | **P1** | `src/styles/tokens.css:9-48` was rewritten to a **dark Charcoal/Ivory/Gold** theme (`--bg-app: #1A1A1A`, `--bg-surface: #242426`, `--text-primary: #F6F4EF`, `--brand-accent: #C7A15A`), contradicting `DESIGN.md` (Navy/Saffron) and `RULES.md`. Meanwhile, `tokens.css:91-92` still retains Navy/Saffron shadow tokens (`rgba(15, 40, 68, 0.25)`, `rgba(255, 122, 0, 0.35)`). |
| **Hardcoded Colors** | **FAIL** | **P1** | `components.css`, `global.css`, and JSX views hardcode legacy light/Navy/Saffron/Tailwind hexes: `#FFF` (46x), `#059669` (34x), `#FFF7ED` (17x), `#DC2626` (16x), `#CBD5E1` (15x), `#ECFDF5` (15x), `#0284C7` (15x), `#FF7A00` (13x), `#0F2844` (8x). `components.css:223,272` hardcodes Saffron and Navy gradients. |
| **Dark / Light Mode** | **FAIL** | **P1** | No theme switcher or `prefers-color-scheme` support; dark tokens in `tokens.css` collide with hardcoded `#FFFFFF`/`#E2ECF7`/`#E2E8F0` backgrounds in `components.css:53,144,224,273`. |
| **Responsive Layouts** | **WARN** | **P2** | Only 1 `@media` query (`global.css:109`, `@media (max-width: 480px)`) across 51 files; desktop views (`>480px`) are locked inside a `440×890px` simulated phone frame rather than a responsive web layout. |
| **Accessibility** | **WARN** | **P2** | `index.html:6` sets `maximum-scale=1.0, user-scalable=no`, blocking pinch-to-zoom. |
| **Typography** | **PASS** | **P4** | Loads `Inter` (300–800) and `Plus Jakarta Sans` (600–800) in `index.html:12` and maps `--fs-*` and `--lh-*` in `tokens.css:51-65`. |

---

### 4.4 Admin Web (`admin-web`)
**Root**: `repositories/NENAV-ADMIN/apps/admin-web/src/` (5 files)

| Category | Status | Priority | Evidence & Findings |
| :--- | :--- | :--- | :--- |
| **Palette & Tokens** | **WARN** | **P1** | `src/App.css:1-12` uses a dark monochrome base close to canonical (`--bg-main: #131313`, `--text-primary: #f3f3f3`), but substitutes non-canonical grays (`--bg-card: #1c1c1c`, `--bg-hover: #262626`, `--border: #333333`, `--text-secondary: #a3a3a3`) and chromatic status tokens (`#22c55e`, `#eab308`, `#ef4444`). |
| **Inline Styles & Leaks** | **WARN** | **P2** | `src/App.jsx:386-545` contains extensive inline `style={{...}}` overrides hardcoding `#38bdf8` (sky blue), `#4ade80`, `#facc15`, `#737373`, `#262626`, `#333`. |
| **Responsive Layouts** | **FAIL** | **P2** | **0 `@media` queries** in `App.css`. `.sidebar` (`App.css:32-40`) has a fixed `width: 260px` with no mobile collapse/drawer, breaking viewports `<768px`. |
| **Dark / Light Mode** | **INFO** | **P3** | Dark-only (`#131313`); no light mode toggle or tokens. |

---

### 4.5 Support Portal (`support-portal`)
**Root**: `repositories/NENAV-SUPPORT/apps/support-portal/src/` (3 files)

| Category | Status | Priority | Evidence & Findings |
| :--- | :--- | :--- | :--- |
| **Palette & Brand Alignment** | **FAIL** | **P1** | `src/index.css:1-16` implements a completely isolated **light Slate/Blue** palette (`--bg: #f8fafc`, `--surface: #ffffff`, `--primary: #0f172a`, `--accent: #2563eb`, `--accent-hover: #1d4ed8`), matching neither the canonical 5-atom grayscale, `customer-web` Charcoal/Gold, nor `admin-web` dark `#131313`. |
| **Dark / Light Mode** | **FAIL** | **P2** | Light-only; no dark mode tokens or `prefers-color-scheme`. |
| **Responsive Layouts** | **WARN** | **P2** | **0 `@media` queries** in `index.css`. `.sp-dl` (`index.css:184-187`) uses `grid-template-columns: 180px 1fr`, which cramps value columns on mobile screens. |
| **Iconography & States** | **PASS** | **P4** | Uses `lucide-react` consistently (`App.jsx:2`) and defines `:focus` ring (`index.css:120-126`) and `:disabled` states (`index.css:147-150`). |

---

## 5. Cross-Surface Remediation Roadmap

1. **P0 — Reconcile Canonical Specs**: Align `DESIGN.md`, `RULES.md`, and `WIREFRAMES.md` on the exact 5-atom grayscale (`#131313`, `#3C3C3C`, `#646464`, `#B5B5B5`, `#F3F3F3`) for mobile, and decide whether web surfaces use Charcoal/Gold (`#1A1A1A`/`#C7A15A`), Navy/Saffron, or unified 5-atom grayscale.
2. **P0 — Strip Chromatic & Partner-Only Colors from Mobile**: Remove `gold`/`nenavGold`, `partnerGold` (`#FFC300`), `success`/`warning`/`error` hues, `Colors.green`/`red`/`orange`, and `LinearGradient`s from `customer-app` and `professional-app`. Wire `ThemeNotifier` in `professional-app/lib/main.dart`.
3. **P1 — Enforce Token & Component Discipline**: Replace 18 raw buttons in `customer-app` and 50 raw buttons in `professional-app` with `NenavButton`; adopt `_darkMuted` (`#808080`) in `customer-app` for WCAG AA dark-mode contrast; clean up hardcoded `#FFFFFF`/`#059669`/`#0F2844`/`#FF7A00` in `customer-web/src/styles/components.css`.
4. **P1/P2 — Unify Web Portals (`admin-web`, `support-portal`)**: Extract shared CSS design tokens, remove inline color hexes in `admin-web/src/App.jsx`, align `support-portal` to the canonical NENAV palette, add `@media` breakpoints for `<768px`, and remove `user-scalable=no` from `customer-web/index.html`.
5. **P2 — Formalize Spacing & Pulse States**: Introduce a `NenavSpacing` token class in Flutter and implement the missing pulse animation in `NenavStatusBadge`.
