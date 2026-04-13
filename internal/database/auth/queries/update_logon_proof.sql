UPDATE account
SET
    session_key_auth = $1,
    last_ip = $2,
    last_login = NOW(),
    locale = $3,
    failed_logins = 0,
    os = $4,
    timezone_offset = $5
WHERE
    UPPER(username) = UPPER($6)
