SELECT
    a.src_org_uuid,
    a.dst_org_uuid,
    srco.name AS src_org_name,
    dsto.name AS dst_org_name,
    a.permissions,

    EXISTS (
        SELECT 1
        FROM {{schema}}.organization_member_link oml
        WHERE oml.user_uuid = $1::uuid
            AND oml.org_uuid = a.src_org_uuid
            AND oml.has_joined = TRUE
    ) AS src_access,

    EXISTS (
        SELECT 1
        FROM {{schema}}.organization_member_link oml
        WHERE oml.user_uuid = $1::uuid
            AND oml.org_uuid = a.dst_org_uuid
            AND oml.has_joined = TRUE
    ) AS dst_access

FROM {{schema}}.organization_access_grants a

JOIN {{schema}}.organization srco
    ON srco.uuid = a.src_org_uuid

JOIN {{schema}}.organization dsto
    ON dsto.uuid = a.dst_org_uuid

WHERE a.src_org_uuid IN (
    SELECT org_uuid
    FROM {{schema}}.organization_member_link
    WHERE user_uuid = $1::uuid
        AND has_joined = TRUE
)
OR a.dst_org_uuid IN (
    SELECT org_uuid
    FROM {{schema}}.organization_member_link
    WHERE user_uuid = $1::uuid
        AND has_joined = TRUE
);