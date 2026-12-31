-- P069. Idempotency keys of a payment API.
CREATE TABLE idempotency_keys (
  account     text NOT NULL,             -- a key only makes sense for its account
  key         text NOT NULL,
  fingerprint bytea NOT NULL,            -- hash of the request body
  status      int,                       -- NULL: in progress
  response    jsonb,
  created_at  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (account, key)
);

-- 1. Reserve the key. One row returned: it is ours to process.
PREPARE reserve(text, text, bytea) AS
INSERT INTO idempotency_keys (account, key, fingerprint) VALUES ($1, $2, $3)
ON CONFLICT DO NOTHING RETURNING key;

-- 2. Otherwise, read what to do: other body, in progress, or response to replay.
PREPARE look(text, text, bytea) AS
SELECT CASE WHEN fingerprint <> $3 THEN '422 different body'
            WHEN status IS NULL THEN '409 in progress'
            ELSE status::text || ' ' || response::text END AS answer
  FROM idempotency_keys WHERE account = $1 AND key = $2;

-- 3. Record the response, once.
PREPARE finish(text, text, int, jsonb) AS
UPDATE idempotency_keys SET status = $3, response = $4
 WHERE account = $1 AND key = $2 AND status IS NULL;

-- 4. Daily purge.
-- DELETE FROM idempotency_keys WHERE created_at < now() - interval '24 hours';
