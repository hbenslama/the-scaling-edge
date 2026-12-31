-- P096. Cross access: no table of the schema may show another customer's row.
-- The list comes from the database catalog: a forgotten table fails the test.
CREATE FUNCTION unprotected_tables(sch text) RETURNS SETOF text LANGUAGE sql AS $$
  SELECT c.relname::text
    FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
   WHERE n.nspname = sch AND c.relkind IN ('r', 'p')
     AND NOT (c.relrowsecurity AND c.relforcerowsecurity
              AND EXISTS (SELECT 1 FROM pg_policy p WHERE p.polrelid = c.oid)
              AND EXISTS (SELECT 1 FROM pg_attribute a WHERE a.attrelid = c.oid AND a.attname = 'tenant_id' AND a.attnotnull))
   ORDER BY 1
$$;

-- Run with the application's role, once two test customers are inserted everywhere.
CREATE FUNCTION leaking_tables(sch text, me text) RETURNS SETOF text LANGUAGE plpgsql AS $$
DECLARE t text; mine int; others int;
BEGIN
  PERFORM set_config('app.tenant_id', me, true);
  FOR t IN SELECT tablename FROM pg_tables WHERE schemaname = sch ORDER BY 1 LOOP
    EXECUTE format('SELECT count(*) FILTER (WHERE tenant_id = $1), count(*) FILTER (WHERE tenant_id <> $1) FROM %I.%I', sch, t)
       INTO mine, others USING me;
    IF others > 0 THEN RETURN NEXT t || ': leak'; END IF;
    IF mine = 0 THEN RETURN NEXT t || ': no test row'; END IF;
  END LOOP;
END $$;
