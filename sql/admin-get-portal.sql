SELECT
    p.org_uuid,
    p.slug,
    p.name,
    p.description,
    p.filter,
    p.config,
    p.geometry_uuid,
    p.geographic_filter,
    p.org_filter

FROM {{schema}}.portal p

JOIN {{schema}}.organization_member_link oml
    ON oml.org_uuid = p.org_uuid
    AND oml.user_uuid = $2::uuid
    AND oml.has_joined = TRUE
    AND (oml.permissions & 0x200000000) <> 0

WHERE p.uuid = $1::uuid