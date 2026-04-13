SELECT
    realmid,
    numchars
FROM
    realmcharacters
WHERE
    acctid = $1
