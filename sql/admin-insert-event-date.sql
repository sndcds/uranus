INSERT INTO {{schema}}.event_date (
    uuid,
    event_uuid,
    release_status,
    venue_uuid,
    space_uuid,
    start_date,
    start_time,
    end_date,
    end_time,
    entry_time,
    duration,
    all_day,
    created_by
)

VALUES (
    $1::uuid,
    $2::uuid,
    $3,
    $4::uuid,
    $5::uuid,
    $6,
    $7,
    $8,
    $9,
    $10,
    $11,
    $12,
    $13::uuid
)