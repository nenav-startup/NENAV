-- Revert Migration 006: Remove completed_jobs_count from prof_profiles
ALTER TABLE prof_profiles
  DROP COLUMN IF EXISTS completed_jobs_count;
