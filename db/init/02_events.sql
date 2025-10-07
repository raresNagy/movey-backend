-- Initializes the events table
CREATE TABLE IF NOT EXISTS public.events (
  id BIGSERIAL PRIMARY KEY,
  name VARCHAR NOT NULL,
  description TEXT DEFAULT ''::text,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  start_date DATE,
  creator_id BIGINT REFERENCES public.users(id)
);
