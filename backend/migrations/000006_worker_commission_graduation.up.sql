-- ==========================================
-- NENAV Migration 006: 10-Job Worker Commission Graduation
-- Tracks completed_jobs_count per PROF for 0% (jobs 1-10) vs 5%/4%/0% (job 11+)
-- ==========================================

ALTER TABLE prof_profiles
  ADD COLUMN IF NOT EXISTS completed_jobs_count INT NOT NULL DEFAULT 0
    CHECK (completed_jobs_count >= 0);
