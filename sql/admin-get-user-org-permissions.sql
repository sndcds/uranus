SELECT
    oml.permissions::bigint AS perm

FROM {{schema}}.organization_member_link oml

WHERE oml.user_uuid = $1::uuid
    AND oml.org_uuid = $2::uuid
    AND oml.has_joined = TRUE