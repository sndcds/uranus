SELECT
    v.uuid,
    v.name,
    v.city,
    v.country

FROM {{schema}}.venue v

WHERE v.org_uuid = $1

ORDER BY v.name