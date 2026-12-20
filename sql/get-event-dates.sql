WITH target_event AS (
    SELECT *
    FROM {{schema}}.event
    WHERE uuid = $1::uuid
)
SELECT
    ed.uuid AS event_date_uuid,
    ed.event_uuid,

    CASE
        WHEN ed.release_status IS NULL OR ed.release_status = 'inherited'
            THEN e.release_status
            ELSE ed.release_status
        END AS release_status,

    TO_CHAR(ed.start_date, 'YYYY-MM-DD') AS start_date,
    TO_CHAR(ed.start_time, 'HH24:MI') AS start_time,
    TO_CHAR(ed.end_date, 'YYYY-MM-DD') AS end_date,
    TO_CHAR(ed.end_time, 'HH24:MI') AS end_time,
    TO_CHAR(ed.entry_time, 'HH24:MI') AS entry_time,
    ed.duration,
    ed.all_day,

    -- Venue logic: prefer event_date.venue_uuid, fallback to event.venue_uuid
    v.uuid AS venue_uuid,
    v.name AS venue_name,
    v.street AS venue_street,
    v.house_number AS venue_house_number,
    v.postal_code AS venue_postal_code,
    v.city AS venue_city,
    v.country AS venue_country,
    v.state AS venue_state,
    ST_X(v.point) AS venue_lon,
    ST_Y(v.point) AS venue_lat,
    v.web_link AS venue_link,
    v.slug AS venue_slug,
    venue_logos,

    -- Space logic: take from event_date only if event_date.venue_uuid exists, else NULL
    s.uuid AS space_uuid,
    s.name AS space_name,
    s.total_capacity AS space_total_capacity,
    s.seating_capacity AS space_seating_capacity,
    s.building_level AS space_building_level,
    s.web_link AS space_link,
    s.accessibility_flags::text AS accessibility_flags,
    s.accessibility_summary AS accessibility_summary,
    ed.accessibility_info AS accessibility_info

FROM {{schema}}.event_date ed

JOIN target_event e
    ON ed.event_uuid = e.uuid

-- Venue fallback
LEFT JOIN {{schema}}.venue v
    ON v.uuid = COALESCE(ed.venue_uuid, e.venue_uuid)

-- Space fallback
LEFT JOIN {{schema}}.space s
    ON s.uuid =
        CASE
            WHEN ed.venue_uuid IS NOT NULL
                THEN ed.space_uuid
            ELSE e.space_uuid
        END

LEFT JOIN LATERAL(
    SELECT
        COALESCE(
            jsonb_object_agg(
                pil.identifier,
                jsonb_build_object(
                    'uuid', pi.uuid::text,
                    'url', format('{{base_api_url}}/api/image/%s', pi.uuid)
                )
            ),
            '{}'::jsonb
        ) AS venue_logos

    FROM {{schema}}.pluto_image_link pil

    JOIN {{schema}}.pluto_image pi
        ON pi.uuid = pil.pluto_image_uuid

    WHERE pil.context = 'venue'
        AND pil.context_uuid = v.uuid
        AND pil.identifier = ANY(
            ARRAY[
                'main_logo',
                'light_theme_logo',
                'dark_theme_logo'
            ]
        )
) venue_logos ON TRUE

ORDER BY ed.start_date, ed.start_time