-- +migrate Down
-- ============================================================================
--  Reverse 000003_rename_patient_photos: rename patient_records back to
--  patient_photos and data back to image_url.
-- ============================================================================

ALTER TABLE patient_records
    RENAME CONSTRAINT fk_patient_records_patient TO fk_patient_photos_patient;

ALTER INDEX idx_patient_records_patient_time RENAME TO idx_patient_photos_patient_time;
ALTER INDEX idx_patient_records_patient_category_time RENAME TO idx_patient_photos_patient_category_time;

ALTER TABLE patient_records
    RENAME COLUMN data TO image_url;

ALTER TABLE patient_records RENAME TO patient_photos;

COMMENT ON COLUMN patient_photos.image_url IS 'URL ảnh bệnh nhân';
COMMENT ON TABLE patient_photos IS 'Ảnh bệnh nhân theo các mốc thời gian';