SELECT
    o.uuid,
    o.name,
    o.city,
    o.country,
    oml.permissions

FROM {{schema}}.organization o

JOIN {{schema}}.organization_member_link oml
    ON oml.org_uuid = o.uuid

WHERE oml.user_uuid = $1
    AND oml.has_joined = TRUE
    AND oml.permissions <> 0

ORDER BY LOWER(o.name)