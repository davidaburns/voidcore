SELECT
    id,
    name,
    address,
    local_address,
    local_subnet_mask,
    port,
    icon,
    flag,
    timezone,
    allowed_security_level,
    population,
    game_build
FROM
    realmlist
WHERE
    flag != 3
ORDER BY
    name
