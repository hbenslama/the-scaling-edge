-- P067. Élection de chef : le bail se prend par une écriture conditionnelle.
CREATE TABLE leases (name text PRIMARY KEY, holder text NOT NULL, expires timestamptz NOT NULL, token bigint NOT NULL);

-- Une ligne rendue : on tient le bail, avec son jeton de clôture. Aucune ligne : un autre le tient.
-- now() est l'heure de la base : les horloges des instances ne comptent pas.
PREPARE acquire(text, text, interval) AS
INSERT INTO leases AS l VALUES ($1, $2, now() + $3, 1)
ON CONFLICT (name) DO UPDATE
   SET holder = excluded.holder,
       expires = excluded.expires,
       token = CASE WHEN l.holder = excluded.holder AND l.expires > now() THEN l.token ELSE l.token + 1 END
 WHERE l.expires <= now() OR l.holder = excluded.holder
RETURNING token;
