-- P067. Leader election: the lease is taken by a conditional write.
CREATE TABLE leases (name text PRIMARY KEY, holder text NOT NULL, expires timestamptz NOT NULL, token bigint NOT NULL);

-- One row returned: we hold the lease, with its fencing token. No row: someone else holds it.
-- now() is the database's time: the instances' clocks do not matter.
PREPARE acquire(text, text, interval) AS
INSERT INTO leases AS l VALUES ($1, $2, now() + $3, 1)
ON CONFLICT (name) DO UPDATE
   SET holder = excluded.holder,
       expires = excluded.expires,
       token = CASE WHEN l.holder = excluded.holder AND l.expires > now() THEN l.token ELSE l.token + 1 END
 WHERE l.expires <= now() OR l.holder = excluded.holder
RETURNING token;
