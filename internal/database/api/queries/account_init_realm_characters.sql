INSERT INTO realmcharacters (realm_id, acct_id, num_chars)
SELECT *
FROM realmlist, account
LEFT JOIN realmcharacters ON acct_id = account.id
WHERE acct_id IS NULL
