-- Revert Migration 007: Remove seeded Hyderabad launch discipline rate card rows
DELETE FROM trades
WHERE code IN (
  'TRADE_ELEC',
  'TRADE_PLUMB',
  'TRADE_CARP',
  'TRADE_PAINT',
  'TRADE_MASON',
  'TRADE_CLEAN',
  'TRADE_LOAD',
  'TRADE_GEN'
);
