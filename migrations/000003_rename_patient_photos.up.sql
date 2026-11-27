-- +migrate Up
-- ============================================================================
--  Rename patient_photos to patient_records and image_url to data.
--  The `data` column can hold either an image URL (string) or a numeric value
--  (as text) for category "serum_zinc" (kẽm huyết thanh), which now requires a
--  number instead of an image URL.
-- ============================================================================

ALTER TABLE patient_photos RENAME TO patient_records;

ALTER TABLE patient_records
    RENAME COLUMN image_url TO data;

COMMENT ON COLUMN patient_records.data IS 'Dữ liệu: URL ảnh hoặc giá trị số (kẽm huyết thanh)';

-- Rename indexes to match the new table name.
ALTER INDEX idx_patient_photos_patient_time RENAME TO idx_patient_records_patient_time;
ALTER INDEX idx_patient_photos_patient_category_time RENAME TO idx_patient_records_patient_category_time;

-- Rename the foreign key constraint.
ALTER TABLE patient_records
    RENAME CONSTRAINT fk_patient_photos_patient TO fk_patient_records_patient;

-- Rename the table comment.
COMMENT ON TABLE patient_records IS 'Hồ sơ bệnh nhân theo các mốc thời gian (ảnh hoặc số liệu)';