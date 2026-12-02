-- Email addresses are unique without regard to case: Taro@example.com and taro@example.com are one
-- address, so they cannot belong to two accounts. Addresses are stored as entered and compared with
-- lower(). Stops, naming the addresses, if two accounts already differ only in case.
DO $$
DECLARE
    duplicates text;
BEGIN
    SELECT string_agg(address, ', ') INTO duplicates
      FROM (SELECT lower(email) AS address FROM users GROUP BY lower(email) HAVING count(*) > 1) d;
    IF duplicates IS NOT NULL THEN
        RAISE EXCEPTION '大文字と小文字だけが違うメールアドレスのアカウントがあります: %。どちらかのアドレスを変えてから起動してください', duplicates;
    END IF;
END $$;

ALTER TABLE users DROP CONSTRAINT users_email_key;
CREATE UNIQUE INDEX users_email_lower_key ON users (lower(email));

-- Consecutive sign-in failures are counted per address in any case.
DROP INDEX sign_in_attempts_email_attempted_at_idx;
CREATE INDEX sign_in_attempts_email_attempted_at_idx ON sign_in_attempts (lower(email), attempted_at);
