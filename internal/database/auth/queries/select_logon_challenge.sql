SELECT
    a.id,
    a.username,
    a.locked::INT::BOOLEAN,
    a.lock_country,
    a.last_ip,
    a.failed_logins,
    a.totp_secret,
    a.salt,
    a.verifier,
    COALESCE((ab.unbandate > EXTRACT(EPOCH FROM NOW()) OR ab.unbandate=ab.bandate), FALSE) AS is_banned,
    COALESCE((ab.unbandate=ab.bandate), FALSE) AS is_banned_permanently,
    aa.security_level
FROM account a
LEFT JOIN account_access aa ON a.id = aa.account_id
LEFT JOIN account_banned ab ON ab.id = a.id AND ab.active=1
WHERE UPPER(a.username)=$1
