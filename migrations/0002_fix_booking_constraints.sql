BEGIN;

-- 1) Ослабляем/фиксируем статусный CHECK (чтобы cancelled точно разрешался)
ALTER TABLE bookings
DROP CONSTRAINT IF EXISTS bookings_status_check;

ALTER TABLE bookings
    ADD CONSTRAINT bookings_status_check
        CHECK (status IN ('pending', 'confirmed', 'cancelled'));

-- 2) Меняем правило конфликтов: пересечения запрещены ТОЛЬКО для confirmed
ALTER TABLE bookings
DROP CONSTRAINT IF EXISTS bookings_no_overlap;

ALTER TABLE bookings
    ADD CONSTRAINT bookings_no_overlap
    EXCLUDE USING gist (
    resource_id WITH =,
    tstzrange(start_at, end_at, '[)') WITH &&
  )
  WHERE (status IN ('pending','confirmed'));

COMMIT;