SELECT
    a.src_org_uuid,
    a.dst_org_uuid,
    srco.name AS src_org_name,
    dsto.name AS dst_org_name,
    a.permissions,

    EXISTS (
        SELECT 1
        FROM {{schema}}.organization_member_link oml
        WHERE oml.user_uuid = $2::uuid
            AND oml.org_uuid = a.src_org_uuid
            AND (oml.permissions & $3::bigint) <> 0
            AND oml.has_joined = TRUE
    ) AS has_src_access,

    EXISTS (
        SELECT 1
        FROM {{schema}}.organization_member_link oml
        WHERE oml.user_uuid = $2::uuid
            AND oml.org_uuid = a.dst_org_uuid
            AND (oml.permissions & $3::bigint) <> 0
            AND oml.has_joined = TRUE
    ) AS has_dst_access

FROM {{schema}}.organization_access_grants a

JOIN {{schema}}.organization srco
    ON srco.uuid = a.src_org_uuid

JOIN {{schema}}.organization dsto
    ON dsto.uuid = a.dst_org_uuid

WHERE (a.src_org_uuid = $1::uuid
    OR a.dst_org_uuid = $1::uuid)