SELECT
    fl.uuid,
    fl.name,
    fl.description

FROM {{schema}}.favorite_list fl

JOIN {{schema}}.organization_member_link oml
    ON oml.org_uuid = fl.org_uuid
    AND oml.user_uuid = $2::uuid
    AND oml.has_joined = TRUE

WHERE fl.org_uuid = $1::uuid