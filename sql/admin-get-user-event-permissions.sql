SELECT
    oml.permissions

FROM {{schema}}.event e

JOIN {{schema}}.organization_member_link oml
    ON oml.org_uuid = e.org_uuid
    AND oml.user_uuid = $1::uuid
    AND oml.has_joined = TRUE

WHERE e.uuid = $2::uuid