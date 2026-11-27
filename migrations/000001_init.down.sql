-- +migrate Down
-- ============================================================================
--  Study DB - Rollback of initial schema migration
-- ============================================================================

DROP TABLE IF EXISTS prescription_photos;
DROP TABLE IF EXISTS patient_photos;
DROP TABLE IF EXISTS serum_zinc_tests;
DROP TABLE IF EXISTS patients;
