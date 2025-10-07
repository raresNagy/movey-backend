-- Initializes the event_attendees table
CREATE TABLE IF NOT EXISTS public.event_atendees (
  id BIGSERIAL PRIMARY KEY,
  antendee_id BIGINT NOT NULL REFERENCES public.users(id),
  event_id BIGINT NOT NULL REFERENCES public.events(id),
  joined_at TIMESTAMPTZ DEFAULT now()
);
