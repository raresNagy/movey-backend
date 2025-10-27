CREATE TABLE public.event_atendees (
  id bigint GENERATED ALWAYS AS IDENTITY NOT NULL,
  antendee_id bigint NOT NULL,
  event_id bigint NOT NULL,
  joined_at timestamp with time zone DEFAULT now(),
  CONSTRAINT event_atendees_pkey PRIMARY KEY (id),
  CONSTRAINT event_atendees_antendee_id_fkey FOREIGN KEY (antendee_id) REFERENCES public.users(id),
  CONSTRAINT event_atendees_event_id_fkey FOREIGN KEY (event_id) REFERENCES public.events(id)
);
CREATE TABLE public.events (
  id bigint GENERATED ALWAYS AS IDENTITY NOT NULL UNIQUE,
  name character varying NOT NULL,
  description text DEFAULT ''::text,
  created_at timestamp with time zone NOT NULL DEFAULT now(),
  start_date timestamptz,
  creator_id bigint REFERENCES users(id) ON DELETE SET NULL,
  CONSTRAINT events_pkey PRIMARY KEY (id),
  CONSTRAINT events_creator_id_fkey FOREIGN KEY (creator_id) REFERENCES public.users(id)
);

CREATE TABLE public.users (
  id bigint GENERATED ALWAYS AS IDENTITY NOT NULL UNIQUE,
  name character varying NOT NULL,
  email character varying NOT NULL UNIQUE,
  password character varying NOT NULL,
  created_at timestamp without time zone DEFAULT now(),
  CONSTRAINT users_pkey PRIMARY KEY (id)
);

CREATE TABLE public.sessions (
  id bigint GENERATED ALWAYS AS IDENTITY NOT NULL,
  token TEXT UNIQUE NOT NULL,
  user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  expires_at TIMESTAMPTZ NOT NULL
);
