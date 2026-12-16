-- ==========================================
-- NENAV Migration 007: Hyderabad 8 Launch Disciplines Rate Card
-- Seeds/updates trades with Section 2 baseline hourly, half-day, and full-day rates.
-- ==========================================

INSERT INTO trades (id, code, name_en, name_te, name_hi, base_hourly_rate, base_half_day_rate, base_full_day_rate, is_active)
VALUES
  ('10000000-0000-0000-0000-000000000001', 'TRADE_ELEC',  'Electrician',       'ఎలక్ట్రీషియన్', 'इलेक्ट्रीशियन', 249, 799,  1399, TRUE),
  ('10000000-0000-0000-0000-000000000002', 'TRADE_PLUMB', 'Plumber',           'ప్లంబర్',       'प्लंबर',       249, 799,  1399, TRUE),
  ('10000000-0000-0000-0000-000000000003', 'TRADE_CARP',  'Carpenter',         'కార్పెంటర్',    'बढ़ई',         279, 899,  1499, TRUE),
  ('10000000-0000-0000-0000-000000000004', 'TRADE_PAINT', 'Painter',           'పెయింటర్',      'पेंटर',        219, 699,  1199, TRUE),
  ('10000000-0000-0000-0000-000000000005', 'TRADE_MASON', 'Mason',             'మేస్త్రీ',       'राजमिस्त्री',   269, 849,  1449, TRUE),
  ('10000000-0000-0000-0000-000000000006', 'TRADE_CLEAN', 'Cleaner',           'క్లీనర్',       'सफ़ाईकर्मी',    199, 649,  1099, TRUE),
  ('10000000-0000-0000-0000-000000000007', 'TRADE_LOAD',  'Loader / Shifting', 'లోడర్',        'लोडर',         199, 649,  1099, TRUE),
  ('10000000-0000-0000-0000-000000000008', 'TRADE_GEN',   'General Labour',    'సాధారణ కూలీ',   'सामान्य मजदूर', 169, 549,  899,  TRUE)
ON CONFLICT (code) DO UPDATE SET
  name_en            = EXCLUDED.name_en,
  base_hourly_rate   = EXCLUDED.base_hourly_rate,
  base_half_day_rate = EXCLUDED.base_half_day_rate,
  base_full_day_rate = EXCLUDED.base_full_day_rate,
  is_active          = TRUE;
