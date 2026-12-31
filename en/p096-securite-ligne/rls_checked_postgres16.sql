CREATE TABLE orders (tenant_id text NOT NULL, id text, amount int);
ALTER TABLE orders ENABLE ROW LEVEL SECURITY;
ALTER TABLE orders FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON orders
  USING (tenant_id = current_setting('app.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('app.tenant_id', true));
CREATE ROLE app LOGIN;
GRANT SELECT, INSERT ON orders TO app;
SET ROLE app;
BEGIN; SELECT set_config('app.tenant_id', 'lyon', true);
INSERT INTO orders VALUES ('lyon','ord-1',90),('lyon','ord-2',45); COMMIT;
BEGIN; SELECT set_config('app.tenant_id', 'paris', true);
INSERT INTO orders VALUES ('paris','ord-3',300); COMMIT;
BEGIN; SELECT set_config('app.tenant_id', 'lyon', true);
SELECT count(*) AS lyon_sees FROM orders;
SAVEPOINT s; INSERT INTO orders VALUES ('paris','ord-4',1); ROLLBACK TO s;
COMMIT;
SELECT count(*) AS without_customer FROM orders;
