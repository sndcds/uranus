WITH event_dates AS (
    SELECT ed.*
    FROM {{schema}}.event_date ed
    JOIN {{schema}}.event e
        ON e.uuid = ed.event_uuid
    WHERE ed.start_date >= $3
        AND e.release_status IN (
            'released',
            'rescheduled',
            'deferred',
            'cancelled'
        )
),

resolved_events AS (
    SELECT
        ed.uuid AS event_date_uuid,
        COALESCE(ed.space_uuid, e.space_uuid) AS space_uuid,
        e.venue_uuid
    FROM event_dates ed
    JOIN {{schema}}.event e
        ON e.uuid = ed.event_uuid
),

space_event_counts AS (
    SELECT
        s.uuid AS space_uuid,
        s.venue_uuid,
        s.name AS space_name,
        COUNT(re.event_date_uuid) AS event_count
    FROM {{schema}}.space s
    LEFT JOIN resolved_events re
        ON re.space_uuid = s.uuid
    GROUP BY s.uuid, s.venue_uuid, s.name
),

venue_event_counts AS (
    SELECT
        re.venue_uuid,
        COUNT(re.event_date_uuid) AS event_count
    FROM resolved_events re
    WHERE re.venue_uuid IS NOT NULL
    GROUP BY re.venue_uuid
),

venue_spaces AS (
    SELECT
        sec.venue_uuid,
        jsonb_agg(
            jsonb_build_object (
                'space_uuid', sec.space_uuid,
                'space_name', sec.space_name,
                'event_count', sec.event_count
            )
            ORDER BY sec.space_name
        ) AS spaces
    FROM space_event_counts sec
    GROUP BY sec.venue_uuid
),

venue_images AS (
    SELECT
        context_uuid AS venue_uuid,
        MAX(
            CASE WHEN identifier = 'main_logo'
                THEN pluto_image_uuid::text
            END
        ) AS main_logo_uuid,
        MAX(
            CASE WHEN identifier = 'dark_theme_logo'
                THEN pluto_image_uuid::text
            END
        ) AS dark_theme_logo_uuid,
        MAX(
            CASE WHEN identifier = 'light_theme_logo'
                THEN pluto_image_uuid::text
            END
        ) AS light_theme_logo_uuid
    FROM {{schema}}.pluto_image_link
    WHERE context = 'venue'
    GROUP BY context_uuid
),

permissions AS (
    SELECT
        v.uuid AS venue_uuid,
        COALESCE(
            MAX(oml.permissions),
            0
        ) AS permissions
    FROM {{schema}}.venue v
    JOIN {{schema}}.organization o
        ON o.uuid = v.org_uuid

    LEFT JOIN {{schema}}.organization_member_link oml
        ON oml.org_uuid = o.uuid
        AND oml.user_uuid = $2::uuid
        AND oml.has_joined = TRUE

    GROUP BY v.uuid
)

SELECT
    v.uuid AS venue_uuid,
    v.scope AS venue_scope,
    v.name AS venue_name,
    COALESCE(vec.event_count, 0) AS event_count,

    vi.main_logo_uuid,
    vi.dark_theme_logo_uuid,
    vi.light_theme_logo_uuid,

    COALESCE(
        vs.spaces,
        '[]'::jsonb
    ) AS spaces,

    p.permissions

FROM {{schema}}.organization o

JOIN {{schema}}.venue v
    ON v.org_uuid = o.uuid

LEFT JOIN venue_images vi
    ON vi.venue_uuid = v.uuid

LEFT JOIN venue_spaces vs
    ON vs.venue_uuid = v.uuid

LEFT JOIN venue_event_counts vec
    ON vec.venue_uuid = v.uuid

LEFT JOIN permissions p
    ON p.venue_uuid = v.uuid

WHERE o.uuid = $1::uuid