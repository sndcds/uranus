SELECT
    p.uuid,
    p.name,
    p.description,
    oml.permissions

FROM {{schema}}.portal p

LEFT JOIN {{schema}}.organization_member_link oml
    ON oml.org_uuid = p.org_uuid
    AND oml.user_uuid = $2::uuid
    AND oml.has_joined = TRUE

WHERE p.org_uuid = $1::uuid
