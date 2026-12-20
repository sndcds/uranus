SELECT
    COALESCE(oml.permissions, 0) AS permissions

FROM {{schema}}.venue v

LEFT JOIN {{schema}}.organization_member_link oml
    ON oml.org_uuid = v.org_uuid
    AND oml.user_uuid = $1::uuid
    AND oml.has_joined = TRUE

WHERE v.uuid = $2::uuid