INSERT INTO account (username, salt, verifier, reg_mail, email, joindate)
VALUES
    ($1, $2, $3, $4, $5, CURRENT_TIMESTAMP);
