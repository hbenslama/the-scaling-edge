-- P069. Clés d'idempotence d'une API de paiement.
CREATE TABLE idempotency_keys (
  account     text NOT NULL,             -- une clé n'a de sens que pour son compte
  key         text NOT NULL,
  fingerprint bytea NOT NULL,            -- empreinte du corps de la requête
  status      int,                       -- NULL : traitement en cours
  response    jsonb,
  created_at  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (account, key)
);

-- 1. Réserver la clé. Une ligne rendue : c'est à nous de traiter.
PREPARE reserve(text, text, bytea) AS
INSERT INTO idempotency_keys (account, key, fingerprint) VALUES ($1, $2, $3)
ON CONFLICT DO NOTHING RETURNING key;

-- 2. Sinon, lire la suite à donner : autre corps, en cours, ou réponse à rejouer.
PREPARE look(text, text, bytea) AS
SELECT CASE WHEN fingerprint <> $3 THEN '422 corps différent'
            WHEN status IS NULL THEN '409 en cours'
            ELSE status::text || ' ' || response::text END AS answer
  FROM idempotency_keys WHERE account = $1 AND key = $2;

-- 3. Enregistrer la réponse, une fois.
PREPARE finish(text, text, int, jsonb) AS
UPDATE idempotency_keys SET status = $3, response = $4
 WHERE account = $1 AND key = $2 AND status IS NULL;

-- 4. Purge quotidienne.
-- DELETE FROM idempotency_keys WHERE created_at < now() - interval '24 hours';
