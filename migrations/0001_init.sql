-- Нужно для gen_random_uuid()
CREATE EXTENSION IF NOT EXISTS pgcrypto;
-- Нужно для exclusion constraint по uuid + range types
CREATE EXTENSION IF NOT EXISTS btree_gist;

CREATE TABLE IF NOT EXISTS users (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  email TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS resources (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  owner_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  name TEXT NOT NULL,
  location TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS resources_owner_id_idx ON resources(owner_id);

CREATE TABLE IF NOT EXISTS bookings (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  owner_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  resource_id UUID NOT NULL REFERENCES resources(id) ON DELETE CASCADE,

  start_at TIMESTAMPTZ NOT NULL,
  end_at TIMESTAMPTZ NOT NULL,
  status TEXT NOT NULL DEFAULT 'confirmed',

  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),

  CONSTRAINT bookings_time_check CHECK (end_at > start_at)
);

-- Индексы для списков/поиска по времени
CREATE INDEX IF NOT EXISTS bookings_owner_id_idx ON bookings(owner_id);
CREATE INDEX IF NOT EXISTS bookings_resource_id_idx ON bookings(resource_id);
CREATE INDEX IF NOT EXISTS bookings_resource_time_idx ON bookings(resource_id, start_at, end_at);

-- Главная защита от конфликтов: в базе данных
-- нельзя иметь два бронирования одной и той же resource_id, если интервалы времени пересекаются
-- '[)' = включаем start, исключаем end (правильная семантика)
DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1
    FROM pg_constraint
    WHERE conname = 'bookings_no_overlap'
  ) THEN
    ALTER TABLE bookings
      ADD CONSTRAINT bookings_no_overlap
        EXCLUDE USING gist (
          resource_id WITH =,
          tstzrange(start_at, end_at, '[)') WITH &&
        )
        WHERE (status = 'confirmed');
  END IF;
END $$;

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1
    FROM pg_constraint
    WHERE conname = 'bookings_status_check'
  ) THEN
    ALTER TABLE bookings
      ADD CONSTRAINT bookings_status_check
        CHECK (status IN ('pending', 'confirmed', 'cancelled'));
  END IF;
END $$;
