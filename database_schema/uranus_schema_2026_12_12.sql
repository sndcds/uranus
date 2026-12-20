--
-- PostgreSQL database dump
--

-- Dumped from database version 16.2 (Postgres.app)
-- Dumped by pg_dump version 16.2 (Postgres.app)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Name: uranus; Type: SCHEMA; Schema: -; Owner: -
--

CREATE SCHEMA uranus;


--
-- Name: event_release_status; Type: TYPE; Schema: uranus; Owner: -
--

CREATE TYPE uranus.event_release_status AS ENUM (
    'inherited',
    'draft',
    'review',
    'released',
    'cancelled',
    'deferred',
    'rescheduled'
);


--
-- Name: uranus_price_type; Type: TYPE; Schema: uranus; Owner: -
--

CREATE TYPE uranus.uranus_price_type AS ENUM (
    'not_specified',
    'regular_price',
    'free',
    'donation',
    'tiered_prices'
);


--
-- Name: uranus_ticket_flag; Type: TYPE; Schema: uranus; Owner: -
--

CREATE TYPE uranus.uranus_ticket_flag AS ENUM (
    'advance_ticket',
    'ticket_required',
    'on_site_ticket_sales',
    'registration_required',
    'reduced_price_available',
    'presale_fee_applies'
);


--
-- Name: check_event_date_space_venue(); Type: FUNCTION; Schema: uranus; Owner: -
--

CREATE FUNCTION uranus.check_event_date_space_venue() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE
    space_venue_id integer;
BEGIN
    -- Skip check if space_id is NULL
    IF NEW.space_id IS NULL THEN
        RETURN NEW;
    END IF;

    -- Get venue of referenced space
    SELECT venue_id INTO space_venue_id
    FROM uranus.space
    WHERE id = NEW.space_id;

    -- Enforce match between space.venue_id and event_date.venue_id
    IF NEW.venue_id IS NOT NULL AND NEW.venue_id <> space_venue_id THEN
        RAISE EXCEPTION
            'space_id % belongs to venue %, but event_date.venue_id is %',
            NEW.space_id, space_venue_id, NEW.venue_id
            USING ERRCODE = 'foreign_key_violation';
    END IF;

    RETURN NEW;
END;
$$;


--
-- Name: check_social_account_target_org(); Type: FUNCTION; Schema: uranus; Owner: -
--

CREATE FUNCTION uranus.check_social_account_target_org() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF NEW.org_uuid IS DISTINCT FROM OLD.org_uuid AND EXISTS (
        SELECT 1 FROM uranus.social_post_target WHERE social_account_uuid = OLD.uuid
    ) THEN
        RAISE EXCEPTION 'social account is used by social post targets'
            USING ERRCODE = '23503', CONSTRAINT = 'social_post_target_social_account_uuid_fkey';
    END IF;
    RETURN NEW;
END;
$$;


--
-- Name: delete_org_social_posts(); Type: FUNCTION; Schema: uranus; Owner: -
--

CREATE FUNCTION uranus.delete_org_social_posts() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    DELETE FROM uranus.social_post WHERE org_uuid = OLD.uuid;
    RETURN OLD;
END;
$$;


--
-- Name: event_search_rank(tsvector, tsvector, text); Type: FUNCTION; Schema: uranus; Owner: -
--

CREATE FUNCTION uranus.event_search_rank(p_event_vector tsvector, p_date_vector tsvector, p_search text) RETURNS real
    LANGUAGE sql IMMUTABLE
    AS $$
SELECT
    ts_rank_cd(
        p_event_vector || p_date_vector,
        websearch_to_tsquery('simple', p_search),
        0
    );
$$;


--
-- Name: event_search_rank(tsvector, tsvector, text, text, text); Type: FUNCTION; Schema: uranus; Owner: -
--

CREATE FUNCTION uranus.event_search_rank(p_event_vector tsvector, p_date_vector tsvector, p_title text, p_subtitle text, p_search text) RETURNS real
    LANGUAGE sql IMMUTABLE
    AS $$
SELECT
    CASE
        WHEN
            (p_event_vector || p_date_vector)
                @@ websearch_to_tsquery('simple', p_search)

            OR

            word_similarity(
                p_search,
                concat_ws(' ', p_title, p_subtitle)
            ) > 0.3

        THEN
            ts_rank_cd(
                p_event_vector || p_date_vector,
                websearch_to_tsquery('simple', p_search),
                0
            )
            +
            word_similarity(
                p_search,
                concat_ws(' ', p_title, p_subtitle)
            ) * 0.3

        ELSE
            NULL
    END;
$$;


--
-- Name: event_search_rank(tsvector, tsvector, text, text, text, text); Type: FUNCTION; Schema: uranus; Owner: -
--

CREATE FUNCTION uranus.event_search_rank(p_event_vector tsvector, p_date_vector tsvector, p_title text, p_subtitle text, p_venue text, p_search text) RETURNS real
    LANGUAGE sql IMMUTABLE
    AS $$
WITH query AS (
    SELECT websearch_to_tsquery(
        'simple',
        p_search
    ) AS q
),
scores AS (
    SELECT
        ts_rank_cd(
            COALESCE(p_event_vector, ''::tsvector)
            ||
            COALESCE(p_date_vector, ''::tsvector),
            q,
            0
        ) AS text_rank,

        COALESCE(
            word_similarity(
                p_search,
                concat_ws(
                    ' ',
                    p_title,
                    p_subtitle
                )
            ),
            0
        ) * 1.0 AS title_rank,

        COALESCE(
            word_similarity(
                p_search,
                p_venue
            ),
            0
        ) * 0.6 AS venue_rank
    FROM query
)
SELECT
    CASE
        WHEN
            text_rank > 0.1
            OR title_rank > 0.1
            OR venue_rank > 0.1
        THEN
            GREATEST(
                text_rank,
                power(title_rank, 2) * 1,
                power(venue_rank, 1.5) * 1
            )
        ELSE
            NULL
    END
FROM scores;
$$;


--
-- Name: event_search_rank(tsvector, tsvector, text, text, text, text, text); Type: FUNCTION; Schema: uranus; Owner: -
--

CREATE FUNCTION uranus.event_search_rank(p_event_vector tsvector, p_date_vector tsvector, p_title text, p_subtitle text, p_description text, p_venue text, p_search text) RETURNS real
    LANGUAGE sql IMMUTABLE
    AS $$
WITH query AS (
    SELECT websearch_to_tsquery(
        'simple',
        p_search
    ) AS q
),
scores AS (
    SELECT
        ts_rank_cd(
            COALESCE(p_event_vector, ''::tsvector)
            ||
            COALESCE(p_date_vector, ''::tsvector),
            q,
            0
        ) AS text_rank,

        COALESCE(
            word_similarity(
                p_search,
                concat_ws(
                    ' ',
                    p_title,
                    p_subtitle
                )
            ),
            0
        ) * 1.0 AS title_rank,

        COALESCE(
            word_similarity(
                p_search,
                p_venue
            ),
            0
        ) * 0.8 AS venue_rank,

        COALESCE(
            word_similarity(
                p_search,
                p_description
            ),
            0
        ) * 0.6 AS description_rank
    FROM query
)
SELECT
    CASE
        WHEN
            text_rank > 0.1
            OR title_rank > 0.1
            OR venue_rank > 0.1
        THEN
            GREATEST(
                text_rank,
                power(title_rank, 2) * 1.8,
                venue_rank,
                description_rank
            )
        ELSE
            NULL
    END
FROM scores;
$$;


--
-- Name: event_search_text_trigger(); Type: FUNCTION; Schema: uranus; Owner: -
--

CREATE FUNCTION uranus.event_search_text_trigger() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    RAISE NOTICE 'Trigger fired for event id=%', NEW.id;

    NEW.search_text := unaccent_immutable(normalize_german(
                        NEW.title || ' ' || NEW.subtitle || ' ' ||
                        COALESCE(NEW.description, '') || ' ' ||
                        COALESCE(NEW.teaser_text, '')
                     ));
    RETURN NEW;
END;
$$;


--
-- Name: event_update_search_text(); Type: FUNCTION; Schema: uranus; Owner: -
--

CREATE FUNCTION uranus.event_update_search_text() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
  NEW.search_text :=
    lower(
      unaccent_immutable(
        normalize_german(
          COALESCE(NEW.title,'') || ' ' ||
          COALESCE(NEW.subtitle,'') || ' ' ||
          COALESCE(NEW.description,'') || ' ' ||
          COALESCE(NEW.summary,'') || ' ' ||
          COALESCE(NEW.participation_info,'') || ' ' ||
          COALESCE(array_to_string(NEW.tags,' '),'')
        )
      )
    );
  RETURN NEW;
END;
$$;


--
-- Name: normalize_german(text); Type: FUNCTION; Schema: uranus; Owner: -
--

CREATE FUNCTION uranus.normalize_german(input_text text) RETURNS text
    LANGUAGE plpgsql IMMUTABLE
    AS $$
BEGIN
  RETURN lower(
    replace(
      replace(
        replace(
          replace(
            replace(input_text,
              'ä','ae'),
            'ö','oe'),
          'ü','ue'),
        'ß','ss'),
      'ẞ','ss')
  );
END;
$$;


--
-- Name: protect_social_publication(); Type: FUNCTION; Schema: uranus; Owner: -
--

CREATE FUNCTION uranus.protect_social_publication() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        RAISE EXCEPTION 'social publication history cannot be deleted' USING ERRCODE = '23514';
    END IF;
    IF OLD.status IN ('published', 'failed') OR
        (to_jsonb(NEW) - ARRAY['status', 'remote_post_id', 'error', 'finished_at', 'reconciled_at', 'updated_at'])
        IS DISTINCT FROM
        (to_jsonb(OLD) - ARRAY['status', 'remote_post_id', 'error', 'finished_at', 'reconciled_at', 'updated_at']) OR
        NEW.status NOT IN ('published', 'failed', 'uncertain') OR
        (OLD.status = 'uncertain' AND NEW.status = 'uncertain') THEN
        RAISE EXCEPTION 'social publication snapshot or outcome is immutable' USING ERRCODE = '23514';
    END IF;
    RETURN NEW;
END;
$$;


--
-- Name: protect_social_publish_claim(); Type: FUNCTION; Schema: uranus; Owner: -
--

CREATE FUNCTION uranus.protect_social_publish_claim() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF OLD.status = 'publishing' THEN
        RAISE EXCEPTION 'social target has an unresolved publication'
            USING ERRCODE = '23514';
    END IF;
    RETURN OLD;
END;
$$;


--
-- Name: randomish_from_timestamp(timestamp without time zone, bigint); Type: FUNCTION; Schema: uranus; Owner: -
--

CREATE FUNCTION uranus.randomish_from_timestamp(created_at timestamp without time zone, row_id bigint) RETURNS bigint
    LANGUAGE plpgsql IMMUTABLE STRICT
    AS $$
DECLARE
    epoch_us bigint;
    combined bigint;
BEGIN
    -- Convert timestamp to microseconds since epoch
    epoch_us := (EXTRACT(EPOCH FROM created_at) * 1000000)::bigint;

    -- Combine timestamp with row ID
    combined := epoch_us # (row_id * 31);  -- XOR with row_id multiplier

    -- Optional diffusion: rotate bits
    combined := ((combined << 17) | (combined >> (64 - 17))) & 9223372036854775807;  -- keep positive

    RETURN combined;
END;
$$;


--
-- Name: set_default_event_date_venue(); Type: FUNCTION; Schema: uranus; Owner: -
--

CREATE FUNCTION uranus.set_default_event_date_venue() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF NEW.venue_id IS NULL THEN
        SELECT venue_id INTO NEW.venue_id
        FROM uranus.event
        WHERE id = NEW.event_id;
    END IF;
    RETURN NEW;
END;
$$;


--
-- Name: update_document_multilang(); Type: FUNCTION; Schema: uranus; Owner: -
--

CREATE FUNCTION uranus.update_document_multilang() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE
  base_text text;
BEGIN
  base_text := coalesce(NEW.title,'') || ' ' || coalesce(NEW.subtitle,'') || ' ' ||
               coalesce(NEW.description,'') || ' ' || coalesce(NEW.teaser_text,'');

  NEW.document_multilang :=
       to_tsvector('english', unaccent(base_text))
    || to_tsvector('german',  unaccent(base_text) || ' ' || uranus.normalize_german(base_text))
    || to_tsvector('danish',  unaccent(base_text));

  RETURN NEW;
END;
$$;


--
-- Name: update_event_types_array(); Type: FUNCTION; Schema: uranus; Owner: -
--

CREATE FUNCTION uranus.update_event_types_array() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE
    eid integer;
BEGIN
    -- Determine which event_id to use
    IF TG_OP = 'DELETE' THEN
        eid := OLD.event_id;
    ELSE
        eid := NEW.event_id;
    END IF;

    -- Update the event's types column
    UPDATE uranus.event
    SET types = ARRAY(
        SELECT ARRAY[etl.type_id, COALESCE(etl.genre_id, 0)]
        FROM uranus.event_type_link etl
        WHERE etl.event_id = eid
    )
    WHERE id = eid;

    RETURN NULL; -- AFTER trigger can return NULL
END;
$$;


--
-- Name: update_modified_at(); Type: FUNCTION; Schema: uranus; Owner: -
--

CREATE FUNCTION uranus.update_modified_at() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    NEW.modified_at = CURRENT_TIMESTAMP;  -- sets the update time automatically
    RETURN NEW;
END;
$$;


SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: accessibility_flag; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.accessibility_flag (
    flag integer NOT NULL,
    iso_639_1 character varying(2) NOT NULL,
    name text NOT NULL,
    topic_id integer NOT NULL,
    key text
);


--
-- Name: accessibility_topic; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.accessibility_topic (
    topic_id integer,
    iso_639_1 character varying(2),
    name text,
    key text
);


--
-- Name: contact_message; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.contact_message (
    id bigint NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    ip_hash character(64) NOT NULL,
    email text NOT NULL,
    message text NOT NULL
);


--
-- Name: contact_message_id_seq; Type: SEQUENCE; Schema: uranus; Owner: -
--

ALTER TABLE uranus.contact_message ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME uranus.contact_message_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: country; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.country (
    code character varying(3) NOT NULL,
    name text NOT NULL,
    iso_639_1 character varying(2) NOT NULL
);


--
-- Name: currency; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.currency (
    id integer NOT NULL,
    code character varying(3),
    iso_639_1 character varying(2),
    name text
);


--
-- Name: currency_id_seq; Type: SEQUENCE; Schema: uranus; Owner: -
--

ALTER TABLE uranus.currency ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME uranus.currency_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: display_preset; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.display_preset (
    uuid uuid NOT NULL,
    created_by uuid,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    modified_by uuid,
    modified_at timestamp without time zone,
    org_uuid uuid NOT NULL,
    name text NOT NULL,
    description text,
    display_mode text,
    options jsonb,
    code text
);


--
-- Name: entry_access; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.entry_access (
    id bigint NOT NULL,
    requested_at timestamp with time zone DEFAULT now() NOT NULL,
    context text NOT NULL,
    entry_uuid uuid NOT NULL,
    sub_uuid uuid,
    lang character varying(5),
    referrer text,
    source text,
    request_mode text DEFAULT 'unknown'::text,
    origin text,
    user_agent text,
    accept_language text,
    sec_fetch_site text,
    sec_fetch_mode text,
    sec_fetch_dest text
);


--
-- Name: entry_access_id_seq; Type: SEQUENCE; Schema: uranus; Owner: -
--

ALTER TABLE uranus.entry_access ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME uranus.entry_access_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: event; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.event (
    uuid uuid NOT NULL,
    external_id text,
    created_by uuid,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    modified_by uuid,
    modified_at timestamp without time zone,
    release_date date,
    release_status uranus.event_release_status DEFAULT 'draft'::uranus.event_release_status NOT NULL,
    org_uuid uuid NOT NULL,
    venue_uuid uuid,
    space_uuid uuid,
    content_iso_639_1 character varying(2),
    title text NOT NULL,
    description text,
    subtitle text,
    summary text,
    categories integer[],
    languages text[],
    tags text[],
    occasion_type_id integer,
    min_age integer,
    max_age integer,
    participation_info text,
    max_attendees integer,
    visitor_info_flags bigint,
    meeting_point text,
    source_link text,
    online_link text,
    ticket_link text,
    ticket_flags uranus.uranus_ticket_flag[] DEFAULT '{}'::uranus.uranus_ticket_flag[] NOT NULL,
    price_type uranus.uranus_price_type DEFAULT 'not_specified'::uranus.uranus_price_type NOT NULL,
    currency character varying(8),
    min_price double precision,
    max_price double precision,
    custom text,
    style text,
    search_text text,
    registration_link text,
    registration_email text,
    registration_phone text,
    registration_deadline date,
    logo_mode integer DEFAULT 1 NOT NULL
);


--
-- Name: event_category; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.event_category (
    category_id integer,
    iso_639_1 character varying(2),
    name text NOT NULL,
    schema_org_type text
);


--
-- Name: event_date; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.event_date (
    uuid uuid NOT NULL,
    created_by uuid,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    modified_by uuid,
    modified_at timestamp without time zone,
    release_status uranus.event_release_status DEFAULT 'inherited'::uranus.event_release_status NOT NULL,
    event_uuid uuid,
    venue_uuid uuid,
    space_uuid uuid,
    start_date date NOT NULL,
    start_time time without time zone,
    end_date date,
    end_time time without time zone,
    entry_time time without time zone,
    duration integer,
    all_day boolean,
    ticket_link text,
    availability_status_id integer,
    accessibility_info text,
    sold_out boolean,
    limited_tickets_remaining boolean,
    custom text
);


--
-- Name: COLUMN event_date.venue_uuid; Type: COMMENT; Schema: uranus; Owner: -
--

COMMENT ON COLUMN uranus.event_date.venue_uuid IS 'Overrides the parent event''s venue. If NULL, the venue from uranus.event.venue_id is used.';


--
-- Name: event_date_projection; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.event_date_projection (
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    modified_at timestamp without time zone,
    release_status uranus.event_release_status DEFAULT 'inherited'::uranus.event_release_status NOT NULL,
    event_date_uuid uuid NOT NULL,
    event_uuid uuid NOT NULL,
    venue_uuid uuid,
    space_uuid uuid,
    venue_name text,
    venue_street text,
    venue_house_number text,
    venue_postal_code text,
    venue_city text,
    venue_country character(3),
    venue_state character varying(2),
    venue_point public.geometry(Point,4326),
    venue_link text,
    space_name character varying(255),
    space_description text,
    space_type text,
    space_total_capacity integer,
    space_seating_capacity integer,
    space_building_level integer,
    space_link text,
    space_accessibility_summary text,
    space_accessibility_flags bigint,
    start_date date NOT NULL,
    start_time time without time zone,
    end_date date,
    end_time time without time zone,
    entry_time time without time zone,
    duration integer,
    all_day boolean,
    ticket_link text,
    availability_status_id integer,
    accessibility_info text,
    custom text,
    event_start_at timestamp without time zone GENERATED ALWAYS AS ((start_date + COALESCE(start_time, '00:00:00'::time without time zone))) STORED,
    event_end_at timestamp without time zone GENERATED ALWAYS AS (
CASE
    WHEN (end_date IS NULL) THEN NULL::timestamp without time zone
    ELSE (end_date + COALESCE(end_time, '23:59:00'::time without time zone))
END) STORED,
    search_vector tsvector
);


--
-- Name: event_filter; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.event_filter (
    uuid uuid NOT NULL,
    params text,
    slug text,
    name text,
    description text,
    user_uuid uuid NOT NULL
);


--
-- Name: event_id_seq; Type: SEQUENCE; Schema: uranus; Owner: -
--

CREATE SEQUENCE uranus.event_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: event_link; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.event_link (
    id integer NOT NULL,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    modified_at timestamp without time zone,
    event_uuid uuid NOT NULL,
    type text,
    label character varying(255),
    url text NOT NULL
);


--
-- Name: event_link_id_seq; Type: SEQUENCE; Schema: uranus; Owner: -
--

ALTER TABLE uranus.event_link ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME uranus.event_link_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: event_occasion_type; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.event_occasion_type (
    id integer NOT NULL,
    type_id integer NOT NULL,
    iso_639_1 character varying(2) NOT NULL,
    name text NOT NULL
);


--
-- Name: event_occasion_type_id_seq; Type: SEQUENCE; Schema: uranus; Owner: -
--

ALTER TABLE uranus.event_occasion_type ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME uranus.event_occasion_type_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: event_projection; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.event_projection (
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    modified_at timestamp without time zone,
    event_uuid uuid NOT NULL,
    external_id text,
    release_status uranus.event_release_status DEFAULT 'draft'::uranus.event_release_status NOT NULL,
    org_uuid uuid NOT NULL,
    venue_uuid uuid,
    space_uuid uuid,
    title text NOT NULL,
    subtitle text,
    description text,
    summary text,
    org_name text,
    org_contact_email text,
    org_contact_phone text,
    org_link text,
    venue_name text,
    venue_street text,
    venue_house_number text,
    venue_postal_code text,
    venue_city text,
    venue_country character(3),
    venue_state character varying(2),
    venue_point public.geometry(Point,4326),
    venue_link text,
    space_type text,
    space_name character varying(255),
    space_description text,
    space_building_level integer,
    space_total_capacity integer,
    space_seating_capacity integer,
    space_link text,
    space_accessibility_flags bigint,
    space_accessibility_summary text,
    occasion_type_id integer,
    categories integer[],
    types jsonb,
    tags text[],
    languages text[],
    source_link text,
    online_link text,
    max_attendees integer,
    min_age integer,
    max_age integer,
    participation_info text,
    meeting_point text,
    currency character varying(8),
    min_price double precision,
    max_price double precision,
    image_alt_text text,
    image_license_id integer,
    image_creator_name text,
    image_copyright text,
    image_description text,
    ticket_flags uranus.uranus_ticket_flag[] DEFAULT '{}'::uranus.uranus_ticket_flag[] NOT NULL,
    price_type uranus.uranus_price_type DEFAULT 'not_specified'::uranus.uranus_price_type NOT NULL,
    visitor_info_flags bigint,
    image_uuid uuid,
    search_text text,
    custom text,
    style text,
    ticket_link text,
    search_vector tsvector,
    image_ai_label text,
    org_postal_code text,
    org_city text,
    org_country character(3)
);


--
-- Name: event_release_status_i18n; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.event_release_status_i18n (
    iso_639_1 character varying(2) NOT NULL,
    name text NOT NULL,
    key text,
    "order" integer
);


--
-- Name: event_type; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.event_type (
    type_id integer NOT NULL,
    iso_639_1 character varying(2) NOT NULL,
    name text NOT NULL,
    schema_org_type text
);


--
-- Name: event_type_link; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.event_type_link (
    event_uuid uuid NOT NULL,
    type_id integer NOT NULL,
    genre_id integer DEFAULT 0 NOT NULL
);


--
-- Name: exchange_rate; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.exchange_rate (
    date date NOT NULL,
    currency character varying(3) NOT NULL,
    rate numeric(20,10) NOT NULL,
    source character varying(32) DEFAULT 'ECB'::character varying NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: favorite; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.favorite (
    list_uuid uuid NOT NULL,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    created_by uuid NOT NULL,
    context text NOT NULL,
    context_uuid uuid NOT NULL
);


--
-- Name: favorite_list; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.favorite_list (
    uuid uuid NOT NULL,
    org_uuid uuid NOT NULL,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    created_by uuid NOT NULL,
    modified_at timestamp without time zone,
    modified_by uuid,
    name text NOT NULL,
    description text
);


--
-- Name: genre_type; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.genre_type (
    name text NOT NULL,
    genre_id integer NOT NULL,
    type_id integer,
    iso_639_1 character varying(2)
);


--
-- Name: geolist_country; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.geolist_country (
    code character(3),
    name text,
    slug text,
    state_label text
);


--
-- Name: geolist_region; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.geolist_region (
    country_code character(3),
    state_code character varying(16),
    code text,
    name text,
    slug text,
    geometry public.geometry(Geometry,4326)
);


--
-- Name: geolist_state; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.geolist_state (
    country_code character(3),
    code character varying(16),
    name text,
    slug text
);


--
-- Name: image_type; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.image_type (
    id integer NOT NULL,
    name character varying NOT NULL,
    description character varying,
    type_id integer NOT NULL,
    iso_639_1 character varying(2)
);


--
-- Name: image_type_id_seq; Type: SEQUENCE; Schema: uranus; Owner: -
--

ALTER TABLE uranus.image_type ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME uranus.image_type_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: language; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.language (
    code_iso_639_1 character varying(2) NOT NULL,
    name text NOT NULL,
    name_iso_639_1 character varying(2) NOT NULL
);


--
-- Name: legal_form; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.legal_form (
    key text NOT NULL,
    schema_org text NOT NULL
);


--
-- Name: legal_form_i18n; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.legal_form_i18n (
    key text NOT NULL,
    iso_639_1 character(2) NOT NULL,
    name text NOT NULL,
    description text
);


--
-- Name: license; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.license (
    key text NOT NULL,
    spdx_id text,
    url text
);


--
-- Name: license_i18n; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.license_i18n (
    key text NOT NULL,
    iso_639_1 character(2) NOT NULL,
    name text NOT NULL,
    description text
);


--
-- Name: link_type; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.link_type (
    key text NOT NULL
);


--
-- Name: link_type_i18n; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.link_type_i18n (
    key text NOT NULL,
    iso_639_1 character(2) NOT NULL,
    name text NOT NULL,
    description text
);


--
-- Name: message; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.message (
    id integer NOT NULL,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP,
    modified_at timestamp without time zone,
    to_user_uuid integer NOT NULL,
    from_user_uuid integer NOT NULL,
    subject text NOT NULL,
    message text NOT NULL,
    is_read boolean DEFAULT false NOT NULL
);


--
-- Name: message_id_seq; Type: SEQUENCE; Schema: uranus; Owner: -
--

ALTER TABLE uranus.message ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME uranus.message_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: organization; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.organization (
    uuid uuid NOT NULL,
    created_by uuid,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    modified_by uuid,
    modified_at timestamp without time zone,
    name text NOT NULL,
    description text,
    contact_email character varying(255),
    contact_phone character varying(50),
    web_link text,
    street character varying(255),
    house_number character varying(50),
    address_addition character varying,
    postal_code character varying(20),
    city character varying(100),
    country character varying(100),
    state character varying(2),
    holding_org_uuid uuid,
    legal_form text,
    nonprofit boolean,
    point public.geometry(Point,4326),
    api_import_token text,
    api_import_enabled boolean DEFAULT false,
    content_iso_639_1 character varying(2),
    member_of_orgs jsonb,
    notifications jsonb
);


--
-- Name: organization_access_grants; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.organization_access_grants (
    src_org_uuid uuid,
    dst_org_uuid uuid,
    permissions bigint DEFAULT '0'::bigint
);


--
-- Name: organization_member_link; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.organization_member_link (
    org_uuid uuid NOT NULL,
    user_uuid uuid NOT NULL,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    modified_at timestamp without time zone,
    invited_at timestamp without time zone DEFAULT now(),
    invited_by_user_uuid uuid,
    accept_token text,
    has_joined boolean DEFAULT false NOT NULL,
    permissions bigint NOT NULL DEFAULT 0
);


--
-- Name: organization_partner_request; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.organization_partner_request (
    from_org_uuid uuid NOT NULL,
    to_org_uuid uuid NOT NULL,
    message text,
    from_user_uuid uuid NOT NULL,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    status text DEFAULT 'pending'::text NOT NULL
);


--
-- Name: password_reset; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.password_reset (
    user_uuid uuid NOT NULL,
    token text NOT NULL,
    expires_at timestamp without time zone NOT NULL
);


--
-- Name: permission_bit; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.permission_bit (
    "group" text,
    name text,
    "bit" smallint NOT NULL,
    mask bigint NOT NULL
);


--
-- Name: permission_label; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.permission_label (
    "group" text,
    name text,
    iso_639_1 character(2),
    label text NOT NULL,
    description text NOT NULL
);


--
-- Name: pluto_cache; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.pluto_cache (
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP,
    pluto_image_uuid uuid,
    mime_type text,
    receipt text
);


--
-- Name: pluto_context_rules; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.pluto_context_rules (
    context text NOT NULL,
    identifier text NOT NULL,
    max_width integer,
    max_height integer,
    compression integer,
    max_file_size bigint
);


--
-- Name: pluto_image; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.pluto_image (
    uuid uuid NOT NULL,
    created_by uuid,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP,
    modified_at timestamp without time zone,
    expiration_date date,
    file_name text NOT NULL,
    gen_file_name text,
    mime_type text,
    width integer,
    height integer,
    description text,
    alt_text text,
    exif jsonb,
    creator_name text,
    copyright text,
    license character varying(32),
    focus_x double precision,
    focus_y double precision,
    ai_label text,
    CONSTRAINT pluto_image_ai_label_check CHECK ((ai_label = ANY (ARRAY['none'::text, 'ai'::text, 'ai_generated'::text, 'ai_modified'::text])))
);


--
-- Name: pluto_image_link; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.pluto_image_link (
    pluto_image_uuid uuid,
    context text NOT NULL,
    context_uuid uuid NOT NULL,
    identifier text NOT NULL
);


--
-- Name: portal2; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.portal2 (
    uuid uuid NOT NULL,
    created_by uuid,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    modified_by uuid,
    modified_at timestamp without time zone,
    org_uuid uuid NOT NULL,
    name text NOT NULL,
    description text,
    filter jsonb,
    slug text,
    config jsonb,
    geometry_uuid uuid,
    geographic_filter text DEFAULT 'none'::text NOT NULL,
    org_filter text DEFAULT 'all'::text NOT NULL,
    CONSTRAINT portal2_geographic_filter_check CHECK ((geographic_filter = ANY (ARRAY['none'::text, 'geometry'::text]))),
    CONSTRAINT portal2_org_filter_check CHECK ((org_filter = ANY (ARRAY['all'::text, 'allowlist'::text, 'blocklist'::text])))
);


--
-- Name: portal_geometry; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.portal_geometry (
    uuid uuid DEFAULT gen_random_uuid() NOT NULL,
    created_by uuid,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    modified_by uuid,
    modified_at timestamp without time zone,
    name text NOT NULL,
    description text NOT NULL,
    geometry public.geometry(MultiPolygon,4326) NOT NULL,
    portal_uuid uuid,
    parent_uuid uuid,
    "order" integer DEFAULT 0,
    type text,
    admin_level integer,
    group_id integer,
    CONSTRAINT portal_geometry_description_check CHECK ((btrim(description) <> ''::text)),
    CONSTRAINT portal_geometry_name_check CHECK ((btrim(name) <> ''::text)),
    CONSTRAINT portal_geometry_valid CHECK (public.st_isvalid(geometry))
);


--
-- Name: portal_org_allowlist; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.portal_org_allowlist (
    uuid uuid NOT NULL,
    created_by uuid,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    modified_by uuid,
    modified_at timestamp without time zone,
    portal_uuid uuid NOT NULL,
    org_uuid uuid NOT NULL,
    reason text
);


--
-- Name: portal_org_blocklist; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.portal_org_blocklist (
    uuid uuid NOT NULL,
    created_by uuid,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    modified_by uuid,
    modified_at timestamp without time zone,
    portal_uuid uuid NOT NULL,
    org_uuid uuid NOT NULL,
    reason text
);


--
-- Name: price_type; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.price_type (
    type_id integer NOT NULL,
    iso_639_1 character varying(2) NOT NULL,
    name text NOT NULL
);


--
-- Name: refresh_token; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.refresh_token (
    jti uuid NOT NULL,
    user_uuid uuid NOT NULL,
    family_uuid uuid NOT NULL,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    revoked_at timestamp with time zone,
    CONSTRAINT refresh_token_lifetime CHECK ((expires_at > created_at))
);


--
-- Name: social_account; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.social_account (
    uuid uuid NOT NULL,
    org_uuid uuid NOT NULL,
    platform text NOT NULL,
    name text NOT NULL,
    remote_account_id text NOT NULL,
    remote_account_name text,
    access_token text,
    refresh_token text,
    token_expires_at timestamp with time zone,
    base_url text,
    enabled boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT social_account_name_check CHECK ((btrim(name) <> ''::text)),
    CONSTRAINT social_account_platform_check CHECK ((platform = ANY (ARRAY['facebook'::text, 'instagram'::text, 'mastodon'::text, 'bluesky'::text]))),
    CONSTRAINT social_account_remote_account_id_check CHECK ((btrim(remote_account_id) <> ''::text))
);


--
-- Name: social_post; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.social_post (
    uuid uuid NOT NULL,
    org_uuid uuid NOT NULL,
    source_type text NOT NULL,
    source_uuid uuid NOT NULL,
    created_by uuid,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT social_post_source_type_check CHECK ((source_type = ANY (ARRAY['event'::text, 'venue'::text, 'organization'::text])))
);


--
-- Name: social_post_target; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.social_post_target (
    uuid uuid NOT NULL,
    social_post_uuid uuid NOT NULL,
    social_account_uuid uuid NOT NULL,
    status text DEFAULT 'draft'::text NOT NULL,
    scheduled_at timestamp with time zone,
    published_at timestamp with time zone,
    remote_post_id text,
    error text,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    publication_source text DEFAULT 'scheduled'::text NOT NULL,
    publish_language text,
    CONSTRAINT social_post_target_publication_source_check CHECK ((publication_source = ANY (ARRAY['manual'::text, 'scheduled'::text]))),
    CONSTRAINT social_post_target_status_check CHECK ((status = ANY (ARRAY['draft'::text, 'scheduled'::text, 'publishing'::text, 'published'::text, 'failed'::text, 'cancelled'::text])))
);


--
-- Name: social_publication; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.social_publication (
    uuid uuid NOT NULL,
    social_post_uuid uuid NOT NULL,
    social_post_target_uuid uuid NOT NULL,
    social_account_uuid uuid NOT NULL,
    platform text NOT NULL,
    content_fingerprint text,
    rendered_text text,
    rendered_image_url text,
    rendered_image_alt text,
    status text NOT NULL,
    remote_post_id text,
    error text,
    started_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    finished_at timestamp with time zone,
    reconciled_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    publication_source text DEFAULT 'manual'::text NOT NULL,
    CONSTRAINT social_publication_content_fingerprint_check CHECK ((content_fingerprint ~ '^[0-9a-f]{64}$'::text)),
    CONSTRAINT social_publication_error_check CHECK ((char_length(error) <= 1024)),
    CONSTRAINT social_publication_outcome_check CHECK ((((status = 'publishing'::text) AND (finished_at IS NULL) AND (remote_post_id IS NULL)) OR ((status = ANY (ARRAY['failed'::text, 'uncertain'::text])) AND (finished_at IS NOT NULL) AND (remote_post_id IS NULL)) OR ((status = 'published'::text) AND (finished_at IS NOT NULL) AND (remote_post_id IS NOT NULL) AND (remote_post_id <> ''::text)))),
    CONSTRAINT social_publication_platform_check CHECK ((platform = ANY (ARRAY['facebook'::text, 'instagram'::text, 'mastodon'::text, 'bluesky'::text]))),
    CONSTRAINT social_publication_publication_source_check CHECK ((publication_source = ANY (ARRAY['manual'::text, 'scheduled'::text]))),
    CONSTRAINT social_publication_snapshot_check CHECK ((((content_fingerprint IS NOT NULL) AND (rendered_text IS NOT NULL) AND (rendered_image_url IS NOT NULL)) OR ((content_fingerprint IS NULL) AND (rendered_text IS NULL) AND (rendered_image_url IS NULL) AND (rendered_image_alt IS NULL)))),
    CONSTRAINT social_publication_status_check CHECK ((status = ANY (ARRAY['publishing'::text, 'published'::text, 'failed'::text, 'uncertain'::text])))
);


--
-- Name: space; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.space (
    uuid uuid NOT NULL,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    modified_at timestamp without time zone,
    venue_uuid uuid NOT NULL,
    name text NOT NULL,
    description text,
    web_link text,
    space_type text,
    building_level integer,
    area_sqm numeric(8,2),
    total_capacity integer,
    seating_capacity integer,
    accessibility_flags bigint,
    accessibility_summary text,
    created_by uuid,
    modified_by uuid,
    content_iso_639_1 character varying(2)
);


--
-- Name: space_feature; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.space_feature (
    category text NOT NULL,
    key text NOT NULL
);


--
-- Name: space_feature_link; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.space_feature_link (
    space_id integer NOT NULL,
    key text NOT NULL
);


--
-- Name: space_type; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.space_type (
    key text NOT NULL,
    schema_org text NOT NULL
);


--
-- Name: space_type_i18n; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.space_type_i18n (
    key text NOT NULL,
    iso_639_1 character(2) NOT NULL,
    name text NOT NULL,
    description text
);


--
-- Name: state; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.state (
    code character varying(2) NOT NULL,
    country character varying(3) NOT NULL,
    name text NOT NULL
);


--
-- Name: system_email_template; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.system_email_template (
    context text NOT NULL,
    iso_639_1 character varying(2) NOT NULL,
    template text NOT NULL,
    subject text
);


--
-- Name: team_member_role; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.team_member_role (
    type_id integer NOT NULL,
    name text NOT NULL,
    iso_639_1 character varying(2) NOT NULL,
    description text
);


--
-- Name: todo; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.todo (
    id integer NOT NULL,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    modified_at timestamp without time zone,
    user_uuid uuid NOT NULL,
    title text NOT NULL,
    description text,
    due_date date,
    completed boolean DEFAULT false NOT NULL,
    importance text
);


--
-- Name: todo_id_seq; Type: SEQUENCE; Schema: uranus; Owner: -
--

ALTER TABLE uranus.todo ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME uranus.todo_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: transport_station; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.transport_station (
    uuid uuid NOT NULL,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    modified_at timestamp without time zone,
    name character varying(255) NOT NULL,
    city text,
    country character varying(3),
    point public.geometry(Point,4326),
    gtfs_station_code text,
    gtfs_location_type integer,
    gtfs_parent_station text,
    gtfs_wheelchair_boarding integer,
    gtfs_zone_id text,
    type character varying(20)
);


--
-- Name: user; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus."user" (
    uuid uuid NOT NULL,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    modified_at timestamp without time zone,
    email character varying NOT NULL,
    password_hash text NOT NULL,
    is_active boolean DEFAULT false NOT NULL,
    username text,
    display_name character varying,
    first_name character varying,
    last_name character varying,
    locale character varying(2),
    theme character varying,
    activate_token text
);


--
-- Name: user_event_link; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.user_event_link (
    user_uuid uuid NOT NULL,
    event_uuid uuid NOT NULL,
    permissions bigint DEFAULT '0'::bigint NOT NULL
);


--
-- Name: venue; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.venue (
    uuid uuid NOT NULL,
    created_by uuid,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    modified_by uuid,
    modified_at timestamp without time zone,
    org_uuid uuid NOT NULL,
    type text,
    name character varying(255) NOT NULL,
    description text,
    summary text,
    contact_email character varying,
    contact_phone character varying,
    web_link text,
    street character varying(255),
    house_number character varying(50),
    postal_code character varying(20),
    city character varying(100),
    country character(3),
    state character varying(2),
    point public.geometry(Point,4326),
    opened_at date,
    closed_at date,
    ticket_info text,
    ticket_link text,
    opening_hours text,
    accessibility_flags bigint,
    accessibility_summary text,
    content_iso_639_1 character varying(2),
    slug text,
    scope text DEFAULT 'standard'::text NOT NULL,
    osm_id bigint,
    building public.geometry(Geometry,4326),
    wikidata text,
    wikipedia text,
    CONSTRAINT venue_country_check CHECK ((char_length((country)::text) = 3)),
    CONSTRAINT venue_scope_check CHECK ((scope = ANY (ARRAY['organization'::text, 'shared'::text]))),
    CONSTRAINT venue_slug_format_check CHECK (((slug IS NULL) OR (slug ~ '^[a-z0-9]+(?:-[a-z0-9]+)*$'::text)))
);


--
-- Name: venue_type; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.venue_type (
    key text NOT NULL,
    schema_org text NOT NULL,
    marker_style text
);


--
-- Name: venue_type_i18n; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.venue_type_i18n (
    key text NOT NULL,
    iso_639_1 character(2) NOT NULL,
    name text NOT NULL,
    description text
);


--
-- Name: visitor_information_flag; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.visitor_information_flag (
    flag integer,
    iso_639_1 character varying(2),
    name character varying(255),
    topic_id integer,
    key text
);


--
-- Name: visitor_information_topic; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.visitor_information_topic (
    topic_id integer NOT NULL,
    iso_639_1 character varying(2),
    name text,
    key text
);


--
-- Name: wkb_polygon; Type: TABLE; Schema: uranus; Owner: -
--

CREATE TABLE uranus.wkb_polygon (
    id integer NOT NULL,
    context text NOT NULL,
    context_id integer NOT NULL,
    geometry public.geometry(Polygon,4326),
    name text,
    description text,
    key text
);


--
-- Name: wkb_poly_id_seq; Type: SEQUENCE; Schema: uranus; Owner: -
--

ALTER TABLE uranus.wkb_polygon ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME uranus.wkb_poly_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: contact_message contact_message_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.contact_message
    ADD CONSTRAINT contact_message_pkey PRIMARY KEY (id);


--
-- Name: currency currency_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.currency
    ADD CONSTRAINT currency_pkey PRIMARY KEY (id);


--
-- Name: display_preset display_preset_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.display_preset
    ADD CONSTRAINT display_preset_pkey PRIMARY KEY (uuid);


--
-- Name: entry_access entry_access_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.entry_access
    ADD CONSTRAINT entry_access_pkey PRIMARY KEY (id);


--
-- Name: event_date event_date_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.event_date
    ADD CONSTRAINT event_date_pkey PRIMARY KEY (uuid);


--
-- Name: event_date_projection event_date_projection_event_date_uuid_key; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.event_date_projection
    ADD CONSTRAINT event_date_projection_event_date_uuid_key UNIQUE (event_date_uuid);


--
-- Name: event_filter event_filter_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.event_filter
    ADD CONSTRAINT event_filter_pkey PRIMARY KEY (uuid);


--
-- Name: event_link event_link_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.event_link
    ADD CONSTRAINT event_link_pkey PRIMARY KEY (id);


--
-- Name: event_occasion_type event_occasion_type_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.event_occasion_type
    ADD CONSTRAINT event_occasion_type_pkey PRIMARY KEY (id);


--
-- Name: event event_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.event
    ADD CONSTRAINT event_pkey PRIMARY KEY (uuid);


--
-- Name: event_projection event_projection_event_uuid_key; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.event_projection
    ADD CONSTRAINT event_projection_event_uuid_key UNIQUE (event_uuid);


--
-- Name: event_release_status_i18n event_status_unique_key_lang; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.event_release_status_i18n
    ADD CONSTRAINT event_status_unique_key_lang UNIQUE (key, iso_639_1);


--
-- Name: event_type_link event_type_link_unique; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.event_type_link
    ADD CONSTRAINT event_type_link_unique UNIQUE (event_uuid, type_id, genre_id);


--
-- Name: event_type event_type_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.event_type
    ADD CONSTRAINT event_type_pkey PRIMARY KEY (type_id, iso_639_1);


--
-- Name: exchange_rate exchange_rate_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.exchange_rate
    ADD CONSTRAINT exchange_rate_pkey PRIMARY KEY (date, currency);


--
-- Name: favorite_list favorite_list_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.favorite_list
    ADD CONSTRAINT favorite_list_pkey PRIMARY KEY (uuid);


--
-- Name: favorite favorite_unique_item; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.favorite
    ADD CONSTRAINT favorite_unique_item UNIQUE (list_uuid, context, context_uuid);


--
-- Name: pluto_image_link image_context_identifier_unique; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.pluto_image_link
    ADD CONSTRAINT image_context_identifier_unique UNIQUE (context, context_uuid, identifier);


--
-- Name: image_type image_type_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.image_type
    ADD CONSTRAINT image_type_pkey PRIMARY KEY (id);


--
-- Name: legal_form_i18n legal_form_i18n_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.legal_form_i18n
    ADD CONSTRAINT legal_form_i18n_pkey PRIMARY KEY (key, iso_639_1);


--
-- Name: legal_form legal_form_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.legal_form
    ADD CONSTRAINT legal_form_pkey PRIMARY KEY (key);


--
-- Name: license_i18n license_i18n_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.license_i18n
    ADD CONSTRAINT license_i18n_pkey PRIMARY KEY (key, iso_639_1);


--
-- Name: license license_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.license
    ADD CONSTRAINT license_pkey PRIMARY KEY (key);


--
-- Name: link_type_i18n link_type_i18n_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.link_type_i18n
    ADD CONSTRAINT link_type_i18n_pkey PRIMARY KEY (key, iso_639_1);


--
-- Name: link_type link_type_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.link_type
    ADD CONSTRAINT link_type_pkey PRIMARY KEY (key);


--
-- Name: message message_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.message
    ADD CONSTRAINT message_pkey PRIMARY KEY (id);


--
-- Name: organization_access_grants organization_access_grants_unique_pair; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.organization_access_grants
    ADD CONSTRAINT organization_access_grants_unique_pair UNIQUE (src_org_uuid, dst_org_uuid);


--
-- Name: organization_member_link organization_member_unique; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.organization_member_link
    ADD CONSTRAINT organization_member_unique UNIQUE (org_uuid, user_uuid);


--
-- Name: organization organization_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.organization
    ADD CONSTRAINT organization_pkey PRIMARY KEY (uuid);


--
-- Name: password_reset password_reset_token_key; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.password_reset
    ADD CONSTRAINT password_reset_token_key UNIQUE (token);


--
-- Name: pluto_cache pluto_cache_receipt_key; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.pluto_cache
    ADD CONSTRAINT pluto_cache_receipt_key UNIQUE (receipt);


--
-- Name: pluto_image pluto_image_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.pluto_image
    ADD CONSTRAINT pluto_image_pkey PRIMARY KEY (uuid);


--
-- Name: portal2 portal2_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.portal2
    ADD CONSTRAINT portal2_pkey PRIMARY KEY (uuid);


--
-- Name: portal_geometry portal_geometry_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.portal_geometry
    ADD CONSTRAINT portal_geometry_pkey PRIMARY KEY (uuid);


--
-- Name: portal_org_allowlist portal_org_allowlist_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.portal_org_allowlist
    ADD CONSTRAINT portal_org_allowlist_pkey PRIMARY KEY (uuid);


--
-- Name: portal_org_blocklist portal_org_blocklist_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.portal_org_blocklist
    ADD CONSTRAINT portal_org_blocklist_pkey PRIMARY KEY (uuid);


--
-- Name: refresh_token refresh_token_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.refresh_token
    ADD CONSTRAINT refresh_token_pkey PRIMARY KEY (jti);


--
-- Name: social_account social_account_identity_key; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.social_account
    ADD CONSTRAINT social_account_identity_key UNIQUE (org_uuid, platform, remote_account_id);


--
-- Name: social_account social_account_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.social_account
    ADD CONSTRAINT social_account_pkey PRIMARY KEY (uuid);


--
-- Name: social_post social_post_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.social_post
    ADD CONSTRAINT social_post_pkey PRIMARY KEY (uuid);


--
-- Name: social_post_target social_post_target_account_key; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.social_post_target
    ADD CONSTRAINT social_post_target_account_key UNIQUE (social_post_uuid, social_account_uuid);


--
-- Name: social_post_target social_post_target_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.social_post_target
    ADD CONSTRAINT social_post_target_pkey PRIMARY KEY (uuid);


--
-- Name: social_post_target social_post_target_publication_key; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.social_post_target
    ADD CONSTRAINT social_post_target_publication_key UNIQUE (uuid, social_post_uuid, social_account_uuid);


--
-- Name: social_publication social_publication_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.social_publication
    ADD CONSTRAINT social_publication_pkey PRIMARY KEY (uuid);


--
-- Name: space_feature space_feature_feature_name_key; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.space_feature
    ADD CONSTRAINT space_feature_feature_name_key UNIQUE (key);


--
-- Name: space_feature_link space_feature_link_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.space_feature_link
    ADD CONSTRAINT space_feature_link_pkey PRIMARY KEY (space_id, key);


--
-- Name: space_feature space_feature_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.space_feature
    ADD CONSTRAINT space_feature_pkey PRIMARY KEY (category, key);


--
-- Name: space space_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.space
    ADD CONSTRAINT space_pkey PRIMARY KEY (uuid);


--
-- Name: space_type_i18n space_type_i18n_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.space_type_i18n
    ADD CONSTRAINT space_type_i18n_pkey PRIMARY KEY (key, iso_639_1);


--
-- Name: space_type space_type_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.space_type
    ADD CONSTRAINT space_type_pkey PRIMARY KEY (key);


--
-- Name: system_email_template system_email_template_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.system_email_template
    ADD CONSTRAINT system_email_template_pkey PRIMARY KEY (context, iso_639_1);


--
-- Name: todo todo_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.todo
    ADD CONSTRAINT todo_pkey PRIMARY KEY (id);


--
-- Name: transport_station transport_station_gtfs_station_code_key; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.transport_station
    ADD CONSTRAINT transport_station_gtfs_station_code_key UNIQUE (gtfs_station_code);


--
-- Name: transport_station transport_station_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.transport_station
    ADD CONSTRAINT transport_station_pkey PRIMARY KEY (uuid);


--
-- Name: organization_partner_request uq_org_partner_request; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.organization_partner_request
    ADD CONSTRAINT uq_org_partner_request UNIQUE (from_org_uuid, to_org_uuid);


--
-- Name: user user_email_key; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus."user"
    ADD CONSTRAINT user_email_key UNIQUE (email);


--
-- Name: user user_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus."user"
    ADD CONSTRAINT user_pkey PRIMARY KEY (uuid);


--
-- Name: user user_user_name_key; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus."user"
    ADD CONSTRAINT user_user_name_key UNIQUE (username);


--
-- Name: venue venue_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.venue
    ADD CONSTRAINT venue_pkey PRIMARY KEY (uuid);


--
-- Name: venue_type_i18n venue_type_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.venue_type_i18n
    ADD CONSTRAINT venue_type_pkey PRIMARY KEY (key, iso_639_1);


--
-- Name: venue_type venue_type_pkey1; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.venue_type
    ADD CONSTRAINT venue_type_pkey1 PRIMARY KEY (key);


--
-- Name: wkb_polygon wkb_poly_key_key; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.wkb_polygon
    ADD CONSTRAINT wkb_poly_key_key UNIQUE (key);


--
-- Name: wkb_polygon wkb_poly_pkey; Type: CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.wkb_polygon
    ADD CONSTRAINT wkb_poly_pkey PRIMARY KEY (id);


--
-- Name: contact_message_created_at_idx; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX contact_message_created_at_idx ON uranus.contact_message USING btree (created_at);


--
-- Name: contact_message_email_created_at_idx; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX contact_message_email_created_at_idx ON uranus.contact_message USING btree (email, created_at);


--
-- Name: contact_message_ip_created_at_idx; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX contact_message_ip_created_at_idx ON uranus.contact_message USING btree (ip_hash, created_at);


--
-- Name: country_code_iso_unique; Type: INDEX; Schema: uranus; Owner: -
--

CREATE UNIQUE INDEX country_code_iso_unique ON uranus.country USING btree (code, iso_639_1);


--
-- Name: genre_type_type_id_idx; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX genre_type_type_id_idx ON uranus.genre_type USING btree (genre_id);


--
-- Name: idx_event_data_venue_name_trgm; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX idx_event_data_venue_name_trgm ON uranus.event_date_projection USING gin (venue_name public.gin_trgm_ops);


--
-- Name: idx_event_date_event_uuid; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX idx_event_date_event_uuid ON uranus.event_date USING btree (event_uuid);


--
-- Name: idx_event_date_projection_search_vector; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX idx_event_date_projection_search_vector ON uranus.event_date_projection USING gin (search_vector);


--
-- Name: idx_event_date_projection_venue_point; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX idx_event_date_projection_venue_point ON uranus.event_date_projection USING gist (venue_point);


--
-- Name: idx_event_date_venue_uuid; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX idx_event_date_venue_uuid ON uranus.event_date USING btree (venue_uuid);


--
-- Name: idx_event_description_trgm; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX idx_event_description_trgm ON uranus.event_projection USING gin (description public.gin_trgm_ops);


--
-- Name: idx_event_org_name_trgm; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX idx_event_org_name_trgm ON uranus.event_projection USING gin (org_name public.gin_trgm_ops);


--
-- Name: idx_event_projection_search_vector; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX idx_event_projection_search_vector ON uranus.event_projection USING gin (search_vector);


--
-- Name: idx_event_release_status; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX idx_event_release_status ON uranus.event USING btree (release_status);


--
-- Name: idx_event_space_name_trgm; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX idx_event_space_name_trgm ON uranus.event_date_projection USING gin (space_name public.gin_trgm_ops);


--
-- Name: idx_event_subtitle_trgm; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX idx_event_subtitle_trgm ON uranus.event_projection USING gin (subtitle public.gin_trgm_ops);


--
-- Name: idx_event_title_trgm; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX idx_event_title_trgm ON uranus.event_projection USING gin (title public.gin_trgm_ops);


--
-- Name: idx_event_venue_name_trgm; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX idx_event_venue_name_trgm ON uranus.event_projection USING gin (venue_name public.gin_trgm_ops);


--
-- Name: idx_event_venue_uuid; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX idx_event_venue_uuid ON uranus.event USING btree (venue_uuid);


--
-- Name: idx_portal_geometry_parent_uuid; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX idx_portal_geometry_parent_uuid ON uranus.portal_geometry USING btree (parent_uuid);


--
-- Name: idx_portal_geometry_portal_uuid; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX idx_portal_geometry_portal_uuid ON uranus.portal_geometry USING btree (portal_uuid);


--
-- Name: idx_venue_point; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX idx_venue_point ON uranus.venue USING gist (point);


--
-- Name: organization_member_of_orgs_gin_idx; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX organization_member_of_orgs_gin_idx ON uranus.organization USING gin (member_of_orgs);


--
-- Name: portal2_geometry_uuid_idx; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX portal2_geometry_uuid_idx ON uranus.portal2 USING btree (geometry_uuid);


--
-- Name: portal2_org_uuid_idx; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX portal2_org_uuid_idx ON uranus.portal2 USING btree (org_uuid);


--
-- Name: portal2_slug_unique; Type: INDEX; Schema: uranus; Owner: -
--

CREATE UNIQUE INDEX portal2_slug_unique ON uranus.portal2 USING btree (slug) WHERE (slug IS NOT NULL);


--
-- Name: portal_geometry_geometry_gist_idx; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX portal_geometry_geometry_gist_idx ON uranus.portal_geometry USING gist (geometry);


--
-- Name: refresh_token_expires_idx; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX refresh_token_expires_idx ON uranus.refresh_token USING btree (expires_at);


--
-- Name: refresh_token_family_active_idx; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX refresh_token_family_active_idx ON uranus.refresh_token USING btree (user_uuid, family_uuid) WHERE (revoked_at IS NULL);


--
-- Name: refresh_token_user_idx; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX refresh_token_user_idx ON uranus.refresh_token USING btree (user_uuid);


--
-- Name: social_post_org_idx; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX social_post_org_idx ON uranus.social_post USING btree (org_uuid);


--
-- Name: social_post_source_idx; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX social_post_source_idx ON uranus.social_post USING btree (source_type, source_uuid);


--
-- Name: social_post_target_account_idx; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX social_post_target_account_idx ON uranus.social_post_target USING btree (social_account_uuid);


--
-- Name: social_post_target_due_idx; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX social_post_target_due_idx ON uranus.social_post_target USING btree (scheduled_at, created_at, uuid) WHERE (status = 'scheduled'::text);


--
-- Name: social_post_target_scheduled_idx; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX social_post_target_scheduled_idx ON uranus.social_post_target USING btree (scheduled_at);


--
-- Name: social_post_target_status_idx; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX social_post_target_status_idx ON uranus.social_post_target USING btree (status);


--
-- Name: social_publication_account_idx; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX social_publication_account_idx ON uranus.social_publication USING btree (social_account_uuid);


--
-- Name: social_publication_created_idx; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX social_publication_created_idx ON uranus.social_publication USING btree (created_at, uuid);


--
-- Name: social_publication_post_idx; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX social_publication_post_idx ON uranus.social_publication USING btree (social_post_uuid, created_at, uuid);


--
-- Name: social_publication_published_idx; Type: INDEX; Schema: uranus; Owner: -
--

CREATE UNIQUE INDEX social_publication_published_idx ON uranus.social_publication USING btree (social_post_target_uuid, content_fingerprint) WHERE (status = 'published'::text);


--
-- Name: social_publication_status_idx; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX social_publication_status_idx ON uranus.social_publication USING btree (status, created_at, uuid);


--
-- Name: social_publication_target_idx; Type: INDEX; Schema: uranus; Owner: -
--

CREATE INDEX social_publication_target_idx ON uranus.social_publication USING btree (social_post_target_uuid, created_at, uuid);


--
-- Name: social_publication_unresolved_idx; Type: INDEX; Schema: uranus; Owner: -
--

CREATE UNIQUE INDEX social_publication_unresolved_idx ON uranus.social_publication USING btree (social_post_target_uuid) WHERE (status = ANY (ARRAY['publishing'::text, 'uncertain'::text]));



--
-- Name: visitor_information_flag_flag_lang_topic_idx; Type: INDEX; Schema: uranus; Owner: -
--

CREATE UNIQUE INDEX visitor_information_flag_flag_lang_topic_idx ON uranus.visitor_information_flag USING btree (flag, iso_639_1, topic_id);


--
-- Name: organization organization_social_posts; Type: TRIGGER; Schema: uranus; Owner: -
--

CREATE TRIGGER organization_social_posts BEFORE DELETE ON uranus.organization FOR EACH ROW EXECUTE FUNCTION uranus.delete_org_social_posts();


--
-- Name: event_date_projection set_modified_at; Type: TRIGGER; Schema: uranus; Owner: -
--

CREATE TRIGGER set_modified_at BEFORE UPDATE ON uranus.event_date_projection FOR EACH ROW EXECUTE FUNCTION uranus.update_modified_at();


--
-- Name: event_link set_modified_at; Type: TRIGGER; Schema: uranus; Owner: -
--

CREATE TRIGGER set_modified_at BEFORE UPDATE ON uranus.event_link FOR EACH ROW EXECUTE FUNCTION uranus.update_modified_at();


--
-- Name: event_projection set_modified_at; Type: TRIGGER; Schema: uranus; Owner: -
--

CREATE TRIGGER set_modified_at BEFORE UPDATE ON uranus.event_projection FOR EACH ROW EXECUTE FUNCTION uranus.update_modified_at();


--
-- Name: message set_modified_at; Type: TRIGGER; Schema: uranus; Owner: -
--

CREATE TRIGGER set_modified_at BEFORE UPDATE ON uranus.message FOR EACH ROW EXECUTE FUNCTION uranus.update_modified_at();


--
-- Name: organization set_modified_at; Type: TRIGGER; Schema: uranus; Owner: -
--

CREATE TRIGGER set_modified_at BEFORE UPDATE ON uranus.organization FOR EACH ROW EXECUTE FUNCTION uranus.update_modified_at();


--
-- Name: organization_member_link set_modified_at; Type: TRIGGER; Schema: uranus; Owner: -
--

CREATE TRIGGER set_modified_at BEFORE UPDATE ON uranus.organization_member_link FOR EACH ROW EXECUTE FUNCTION uranus.update_modified_at();


--
-- Name: pluto_image set_modified_at; Type: TRIGGER; Schema: uranus; Owner: -
--

CREATE TRIGGER set_modified_at BEFORE UPDATE ON uranus.pluto_image FOR EACH ROW EXECUTE FUNCTION uranus.update_modified_at();


--
-- Name: space set_modified_at; Type: TRIGGER; Schema: uranus; Owner: -
--

CREATE TRIGGER set_modified_at BEFORE UPDATE ON uranus.space FOR EACH ROW EXECUTE FUNCTION uranus.update_modified_at();


--
-- Name: todo set_modified_at; Type: TRIGGER; Schema: uranus; Owner: -
--

CREATE TRIGGER set_modified_at BEFORE UPDATE ON uranus.todo FOR EACH ROW EXECUTE FUNCTION uranus.update_modified_at();


--
-- Name: transport_station set_modified_at; Type: TRIGGER; Schema: uranus; Owner: -
--

CREATE TRIGGER set_modified_at BEFORE UPDATE ON uranus.transport_station FOR EACH ROW EXECUTE FUNCTION uranus.update_modified_at();


--
-- Name: user set_modified_at; Type: TRIGGER; Schema: uranus; Owner: -
--

CREATE TRIGGER set_modified_at BEFORE UPDATE ON uranus."user" FOR EACH ROW EXECUTE FUNCTION uranus.update_modified_at();


--
-- Name: venue set_modified_at; Type: TRIGGER; Schema: uranus; Owner: -
--

CREATE TRIGGER set_modified_at BEFORE UPDATE ON uranus.venue FOR EACH ROW EXECUTE FUNCTION uranus.update_modified_at();


--
-- Name: social_account social_account_target_org; Type: TRIGGER; Schema: uranus; Owner: -
--

CREATE TRIGGER social_account_target_org BEFORE UPDATE OF org_uuid ON uranus.social_account FOR EACH ROW EXECUTE FUNCTION uranus.check_social_account_target_org();


--
-- Name: social_publication social_publication_history; Type: TRIGGER; Schema: uranus; Owner: -
--

CREATE TRIGGER social_publication_history BEFORE DELETE OR UPDATE ON uranus.social_publication FOR EACH ROW EXECUTE FUNCTION uranus.protect_social_publication();


--
-- Name: social_post_target social_publish_claim_delete; Type: TRIGGER; Schema: uranus; Owner: -
--

CREATE TRIGGER social_publish_claim_delete BEFORE DELETE ON uranus.social_post_target FOR EACH ROW EXECUTE FUNCTION uranus.protect_social_publish_claim();


--
-- Name: event trg_update_modified_at; Type: TRIGGER; Schema: uranus; Owner: -
--

CREATE TRIGGER trg_update_modified_at BEFORE UPDATE ON uranus.event FOR EACH ROW EXECUTE FUNCTION uranus.update_modified_at();


--
-- Name: event_date trg_update_modified_at; Type: TRIGGER; Schema: uranus; Owner: -
--

CREATE TRIGGER trg_update_modified_at BEFORE UPDATE ON uranus.event_date FOR EACH ROW EXECUTE FUNCTION uranus.update_modified_at();


--
-- Name: event trg_update_search_text; Type: TRIGGER; Schema: uranus; Owner: -
--

CREATE TRIGGER trg_update_search_text BEFORE INSERT OR UPDATE ON uranus.event FOR EACH ROW EXECUTE FUNCTION uranus.event_update_search_text();


--
-- Name: display_preset display_preset_created_by_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.display_preset
    ADD CONSTRAINT display_preset_created_by_fkey FOREIGN KEY (created_by) REFERENCES uranus."user"(uuid) ON DELETE SET NULL;


--
-- Name: display_preset display_preset_modified_by_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.display_preset
    ADD CONSTRAINT display_preset_modified_by_fkey FOREIGN KEY (modified_by) REFERENCES uranus."user"(uuid) ON DELETE SET NULL;


--
-- Name: event event_created_by_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.event
    ADD CONSTRAINT event_created_by_fkey FOREIGN KEY (created_by) REFERENCES uranus."user"(uuid) ON DELETE SET NULL;


--
-- Name: event_date event_date_created_by_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.event_date
    ADD CONSTRAINT event_date_created_by_fkey FOREIGN KEY (created_by) REFERENCES uranus."user"(uuid) ON DELETE SET NULL;


--
-- Name: event_date event_date_event_uuid_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.event_date
    ADD CONSTRAINT event_date_event_uuid_fkey FOREIGN KEY (event_uuid) REFERENCES uranus.event(uuid) ON DELETE CASCADE;


--
-- Name: event_date event_date_modified_by_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.event_date
    ADD CONSTRAINT event_date_modified_by_fkey FOREIGN KEY (modified_by) REFERENCES uranus."user"(uuid) ON DELETE SET NULL;


--
-- Name: event_date_projection event_date_projection_event_date_uuid_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.event_date_projection
    ADD CONSTRAINT event_date_projection_event_date_uuid_fkey FOREIGN KEY (event_date_uuid) REFERENCES uranus.event_date(uuid) ON DELETE CASCADE;


--
-- Name: event_date_projection event_date_projection_event_uuid_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.event_date_projection
    ADD CONSTRAINT event_date_projection_event_uuid_fkey FOREIGN KEY (event_uuid) REFERENCES uranus.event(uuid) ON DELETE CASCADE;


--
-- Name: event_date event_date_space_uuid_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.event_date
    ADD CONSTRAINT event_date_space_uuid_fkey FOREIGN KEY (space_uuid) REFERENCES uranus.space(uuid) ON DELETE SET NULL;


--
-- Name: event_date event_date_venue_uuid_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.event_date
    ADD CONSTRAINT event_date_venue_uuid_fkey FOREIGN KEY (venue_uuid) REFERENCES uranus.venue(uuid) ON DELETE SET NULL;


--
-- Name: event_filter event_filter_user_uuid_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.event_filter
    ADD CONSTRAINT event_filter_user_uuid_fkey FOREIGN KEY (user_uuid) REFERENCES uranus."user"(uuid) ON DELETE CASCADE;


--
-- Name: event_link event_link_event_uuid_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.event_link
    ADD CONSTRAINT event_link_event_uuid_fkey FOREIGN KEY (event_uuid) REFERENCES uranus.event(uuid) ON DELETE CASCADE;


--
-- Name: event event_modified_by_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.event
    ADD CONSTRAINT event_modified_by_fkey FOREIGN KEY (modified_by) REFERENCES uranus."user"(uuid) ON DELETE SET NULL;


--
-- Name: event event_org_uuid_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.event
    ADD CONSTRAINT event_org_uuid_fkey FOREIGN KEY (org_uuid) REFERENCES uranus.organization(uuid) ON DELETE CASCADE;


--
-- Name: event_projection event_projection_event_uuid_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.event_projection
    ADD CONSTRAINT event_projection_event_uuid_fkey FOREIGN KEY (event_uuid) REFERENCES uranus.event(uuid) ON DELETE CASCADE;


--
-- Name: event event_space_uuid_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.event
    ADD CONSTRAINT event_space_uuid_fkey FOREIGN KEY (space_uuid) REFERENCES uranus.space(uuid) ON DELETE SET NULL;


--
-- Name: event_type_link event_type_link_event_uuid_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.event_type_link
    ADD CONSTRAINT event_type_link_event_uuid_fkey FOREIGN KEY (event_uuid) REFERENCES uranus.event(uuid) ON DELETE CASCADE;


--
-- Name: event event_venue_uuid_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.event
    ADD CONSTRAINT event_venue_uuid_fkey FOREIGN KEY (venue_uuid) REFERENCES uranus.venue(uuid) ON DELETE SET NULL;


--
-- Name: favorite_list favorite_list_org_uuid_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.favorite_list
    ADD CONSTRAINT favorite_list_org_uuid_fkey FOREIGN KEY (org_uuid) REFERENCES uranus.organization(uuid) ON DELETE CASCADE;


--
-- Name: organization_access_grants fk_dst_org; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.organization_access_grants
    ADD CONSTRAINT fk_dst_org FOREIGN KEY (dst_org_uuid) REFERENCES uranus.organization(uuid) ON DELETE CASCADE;


--
-- Name: organization_access_grants fk_src_org; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.organization_access_grants
    ADD CONSTRAINT fk_src_org FOREIGN KEY (src_org_uuid) REFERENCES uranus.organization(uuid) ON DELETE CASCADE;


--
-- Name: legal_form_i18n legal_form_i18n_key_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.legal_form_i18n
    ADD CONSTRAINT legal_form_i18n_key_fkey FOREIGN KEY (key) REFERENCES uranus.legal_form(key) ON DELETE CASCADE;


--
-- Name: license_i18n license_i18n_key_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.license_i18n
    ADD CONSTRAINT license_i18n_key_fkey FOREIGN KEY (key) REFERENCES uranus.license(key) ON DELETE CASCADE;


--
-- Name: link_type_i18n link_type_i18n_key_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.link_type_i18n
    ADD CONSTRAINT link_type_i18n_key_fkey FOREIGN KEY (key) REFERENCES uranus.link_type(key) ON DELETE CASCADE;


--
-- Name: organization_access_grants organization_access_grants_dst_org_uuid_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.organization_access_grants
    ADD CONSTRAINT organization_access_grants_dst_org_uuid_fkey FOREIGN KEY (dst_org_uuid) REFERENCES uranus.organization(uuid) ON DELETE CASCADE;


--
-- Name: organization_access_grants organization_access_grants_src_org_uuid_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.organization_access_grants
    ADD CONSTRAINT organization_access_grants_src_org_uuid_fkey FOREIGN KEY (src_org_uuid) REFERENCES uranus.organization(uuid) ON DELETE CASCADE;


--
-- Name: organization organization_created_by_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.organization
    ADD CONSTRAINT organization_created_by_fkey FOREIGN KEY (created_by) REFERENCES uranus."user"(uuid) ON DELETE SET NULL;


--
-- Name: organization organization_holding_org_uuid_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.organization
    ADD CONSTRAINT organization_holding_org_uuid_fkey FOREIGN KEY (holding_org_uuid) REFERENCES uranus.organization(uuid) ON DELETE SET NULL;


--
-- Name: organization_member_link organization_member_link_invited_by_user_uuid_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.organization_member_link
    ADD CONSTRAINT organization_member_link_invited_by_user_uuid_fkey FOREIGN KEY (invited_by_user_uuid) REFERENCES uranus."user"(uuid) ON DELETE SET NULL;


--
-- Name: organization_member_link organization_member_link_org_uuid_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.organization_member_link
    ADD CONSTRAINT organization_member_link_org_uuid_fkey FOREIGN KEY (org_uuid) REFERENCES uranus.organization(uuid) ON DELETE CASCADE;


--
-- Name: organization_member_link organization_member_link_user_uuid_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.organization_member_link
    ADD CONSTRAINT organization_member_link_user_uuid_fkey FOREIGN KEY (user_uuid) REFERENCES uranus."user"(uuid) ON DELETE CASCADE;


--
-- Name: organization organization_modified_by_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.organization
    ADD CONSTRAINT organization_modified_by_fkey FOREIGN KEY (modified_by) REFERENCES uranus."user"(uuid) ON DELETE SET NULL;


--
-- Name: password_reset password_reset_user_uuid_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.password_reset
    ADD CONSTRAINT password_reset_user_uuid_fkey FOREIGN KEY (user_uuid) REFERENCES uranus."user"(uuid) ON DELETE CASCADE;


--
-- Name: pluto_cache pluto_cache_pluto_image_uuid_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.pluto_cache
    ADD CONSTRAINT pluto_cache_pluto_image_uuid_fkey FOREIGN KEY (pluto_image_uuid) REFERENCES uranus.pluto_image(uuid) ON DELETE CASCADE;


--
-- Name: pluto_image pluto_image_created_by_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.pluto_image
    ADD CONSTRAINT pluto_image_created_by_fkey FOREIGN KEY (created_by) REFERENCES uranus."user"(uuid) ON DELETE SET NULL;


--
-- Name: pluto_image_link pluto_image_link_pluto_image_uuid_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.pluto_image_link
    ADD CONSTRAINT pluto_image_link_pluto_image_uuid_fkey FOREIGN KEY (pluto_image_uuid) REFERENCES uranus.pluto_image(uuid) ON DELETE CASCADE;


--
-- Name: portal2 portal2_created_by_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.portal2
    ADD CONSTRAINT portal2_created_by_fkey FOREIGN KEY (created_by) REFERENCES uranus."user"(uuid) ON DELETE SET NULL;


--
-- Name: portal2 portal2_geometry_uuid_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.portal2
    ADD CONSTRAINT portal2_geometry_uuid_fkey FOREIGN KEY (geometry_uuid) REFERENCES uranus.portal_geometry(uuid) ON DELETE RESTRICT;


--
-- Name: portal2 portal2_modified_by_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.portal2
    ADD CONSTRAINT portal2_modified_by_fkey FOREIGN KEY (modified_by) REFERENCES uranus."user"(uuid) ON DELETE SET NULL;


--
-- Name: portal_geometry portal_geometry_created_by_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.portal_geometry
    ADD CONSTRAINT portal_geometry_created_by_fkey FOREIGN KEY (created_by) REFERENCES uranus."user"(uuid) ON DELETE SET NULL;


--
-- Name: portal_geometry portal_geometry_modified_by_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.portal_geometry
    ADD CONSTRAINT portal_geometry_modified_by_fkey FOREIGN KEY (modified_by) REFERENCES uranus."user"(uuid) ON DELETE SET NULL;


--
-- Name: portal_geometry portal_geometry_parent_uuid_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.portal_geometry
    ADD CONSTRAINT portal_geometry_parent_uuid_fkey FOREIGN KEY (parent_uuid) REFERENCES uranus.portal_geometry(uuid) ON DELETE SET NULL;


--
-- Name: portal_geometry portal_geometry_portal_uuid_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.portal_geometry
    ADD CONSTRAINT portal_geometry_portal_uuid_fkey FOREIGN KEY (portal_uuid) REFERENCES uranus.portal2(uuid) ON DELETE CASCADE;


--
-- Name: portal_org_allowlist portal_org_allowlist_created_by_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.portal_org_allowlist
    ADD CONSTRAINT portal_org_allowlist_created_by_fkey FOREIGN KEY (created_by) REFERENCES uranus."user"(uuid) ON DELETE SET NULL;


--
-- Name: portal_org_allowlist portal_org_allowlist_modified_by_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.portal_org_allowlist
    ADD CONSTRAINT portal_org_allowlist_modified_by_fkey FOREIGN KEY (modified_by) REFERENCES uranus."user"(uuid) ON DELETE SET NULL;


--
-- Name: portal_org_blocklist portal_org_blocklist_created_by_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.portal_org_blocklist
    ADD CONSTRAINT portal_org_blocklist_created_by_fkey FOREIGN KEY (created_by) REFERENCES uranus."user"(uuid) ON DELETE SET NULL;


--
-- Name: portal_org_blocklist portal_org_blocklist_modified_by_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.portal_org_blocklist
    ADD CONSTRAINT portal_org_blocklist_modified_by_fkey FOREIGN KEY (modified_by) REFERENCES uranus."user"(uuid) ON DELETE SET NULL;


--
-- Name: refresh_token refresh_token_user_uuid_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.refresh_token
    ADD CONSTRAINT refresh_token_user_uuid_fkey FOREIGN KEY (user_uuid) REFERENCES uranus."user"(uuid) ON DELETE CASCADE;


--
-- Name: social_account social_account_org_uuid_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.social_account
    ADD CONSTRAINT social_account_org_uuid_fkey FOREIGN KEY (org_uuid) REFERENCES uranus.organization(uuid) ON DELETE CASCADE;


--
-- Name: social_post social_post_created_by_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.social_post
    ADD CONSTRAINT social_post_created_by_fkey FOREIGN KEY (created_by) REFERENCES uranus."user"(uuid) ON DELETE SET NULL;


--
-- Name: social_post social_post_org_uuid_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.social_post
    ADD CONSTRAINT social_post_org_uuid_fkey FOREIGN KEY (org_uuid) REFERENCES uranus.organization(uuid) ON DELETE CASCADE;


--
-- Name: social_post_target social_post_target_social_account_uuid_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.social_post_target
    ADD CONSTRAINT social_post_target_social_account_uuid_fkey FOREIGN KEY (social_account_uuid) REFERENCES uranus.social_account(uuid) ON DELETE RESTRICT;


--
-- Name: social_post_target social_post_target_social_post_uuid_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.social_post_target
    ADD CONSTRAINT social_post_target_social_post_uuid_fkey FOREIGN KEY (social_post_uuid) REFERENCES uranus.social_post(uuid) ON DELETE CASCADE;


--
-- Name: social_publication social_publication_target_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.social_publication
    ADD CONSTRAINT social_publication_target_fkey FOREIGN KEY (social_post_target_uuid, social_post_uuid, social_account_uuid) REFERENCES uranus.social_post_target(uuid, social_post_uuid, social_account_uuid) ON DELETE RESTRICT;


--
-- Name: space space_created_by_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.space
    ADD CONSTRAINT space_created_by_fkey FOREIGN KEY (created_by) REFERENCES uranus."user"(uuid) ON DELETE SET NULL;


--
-- Name: space_feature_link space_feature_link_feature_name_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.space_feature_link
    ADD CONSTRAINT space_feature_link_feature_name_fkey FOREIGN KEY (key) REFERENCES uranus.space_feature(key);


--
-- Name: space space_modified_by_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.space
    ADD CONSTRAINT space_modified_by_fkey FOREIGN KEY (modified_by) REFERENCES uranus."user"(uuid) ON DELETE SET NULL;


--
-- Name: space_type_i18n space_type_i18n_key_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.space_type_i18n
    ADD CONSTRAINT space_type_i18n_key_fkey FOREIGN KEY (key) REFERENCES uranus.space_type(key) ON DELETE CASCADE;


--
-- Name: space space_venue_uuid_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.space
    ADD CONSTRAINT space_venue_uuid_fkey FOREIGN KEY (venue_uuid) REFERENCES uranus.venue(uuid) ON DELETE CASCADE;


--
-- Name: todo todo_user_uuid_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.todo
    ADD CONSTRAINT todo_user_uuid_fkey FOREIGN KEY (user_uuid) REFERENCES uranus."user"(uuid) ON DELETE CASCADE;


--
-- Name: user_event_link user_event_link_event_uuid_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.user_event_link
    ADD CONSTRAINT user_event_link_event_uuid_fkey FOREIGN KEY (event_uuid) REFERENCES uranus.event(uuid) ON DELETE CASCADE;


--
-- Name: user_event_link user_event_link_user_uuid_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.user_event_link
    ADD CONSTRAINT user_event_link_user_uuid_fkey FOREIGN KEY (user_uuid) REFERENCES uranus."user"(uuid) ON DELETE CASCADE;


--
-- Name: venue venue_created_by_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.venue
    ADD CONSTRAINT venue_created_by_fkey FOREIGN KEY (created_by) REFERENCES uranus."user"(uuid) ON DELETE SET NULL;


--
-- Name: venue venue_modified_by_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.venue
    ADD CONSTRAINT venue_modified_by_fkey FOREIGN KEY (modified_by) REFERENCES uranus."user"(uuid) ON DELETE SET NULL;


--
-- Name: venue venue_org_uuid_fkey; Type: FK CONSTRAINT; Schema: uranus; Owner: -
--

ALTER TABLE ONLY uranus.venue
    ADD CONSTRAINT venue_org_uuid_fkey FOREIGN KEY (org_uuid) REFERENCES uranus.organization(uuid) ON DELETE CASCADE;


--
-- PostgreSQL database dump complete
--

