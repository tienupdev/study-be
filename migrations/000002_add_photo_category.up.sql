-- +migrate Up
-- ============================================================================
--  Add a `category` column to patient_photos so a single endpoint/table can
--  distinguish the three image kinds that share the same time points:
--  patient photos, prescription photos, and serum-zinc images.
--
--  Serum zinc previously had its own table (serum_zinc_tests) carrying two
--  images per record (order paper + result). Under the unified model each of
--  those becomes its own row with category='serum_zinc', so the dedicated
--  tables are dropped in favour of patient_photos as the single source of
--  truth for patient images.
-- ============================================================================

CREATE TYPE photo_category_enum AS ENUM ('patient', 'prescription', 'serum_zinc');

ALTER TABLE patient_photos
    ADD COLUMN category photo_category_enum NOT NULL DEFAULT 'patient';

COMMENT ON COLUMN patient_photos.category IS 'Loại ảnh: bệnh nhân / toa thuốc / kẽm huyết thanh';

-- Common access pattern: list images for a patient within a category and
-- time point.
CREATE INDEX idx_patient_photos_patient_category_time
    ON patient_photos (patient_id, category, time_point);

-- The separate category tables are superseded by the unified patient_photos
-- table; drop them so there is a single source of truth for patient images.
DROP TABLE IF EXISTS prescription_photos;
DROP TABLE IF EXISTS serum_zinc_tests;
