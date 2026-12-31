-- P030. Idempotent consumer: the trace and the effect in the same transaction.
CREATE TABLE processed_messages (id text PRIMARY KEY, processed_at timestamptz NOT NULL DEFAULT now());
CREATE TABLE gift_cards (id text PRIMARY KEY, balance int NOT NULL CHECK (balance >= 0));
INSERT INTO gift_cards VALUES ('gc-12', 10000);

-- Returns true if the effect was applied, false if the message was a duplicate.
CREATE FUNCTION debit(msg text, card text, cents int) RETURNS boolean LANGUAGE plpgsql AS $$
BEGIN
  INSERT INTO processed_messages (id) VALUES (msg) ON CONFLICT (id) DO NOTHING;
  IF NOT FOUND THEN
    RETURN false;
  END IF;
  UPDATE gift_cards SET balance = balance - cents WHERE id = card;
  RETURN true;
END $$;
