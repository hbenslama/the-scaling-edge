-- P096. Accès croisé : aucune table du schéma ne doit montrer la ligne d'un autre client.
-- La liste vient du catalogue de la base : une table oubliée fait échouer le test.
CREATE FUNCTION unprotected_tables(sch text) RETURNS SETOF text LANGUAGE sql AS $$
  SELECT c.relname::text
    FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
   WHERE n.nspname = sch AND c.relkind IN ('r', 'p')
     AND NOT (c.relrowsecurity AND c.relforcerowsecurity
              AND EXISTS (SELECT 1 FROM pg_policy p WHERE p.polrelid = c.oid)
              AND EXISTS (SELECT 1 FROM pg_attribute a WHERE a.attrelid = c.oid AND a.attname = 'tenant_id' AND a.attnotnull))
   ORDER BY 1
$$;

-- À lancer avec le rôle de l'application, une fois deux clients de test insérés partout.
CREATE FUNCTION leaking_tables(sch text, me text) RETURNS SETOF text LANGUAGE plpgsql AS $$
DECLARE t text; mine int; others int;
BEGIN
  PERFORM set_config('app.tenant_id', me, true);
  FOR t IN SELECT tablename FROM pg_tables WHERE schemaname = sch ORDER BY 1 LOOP
    EXECUTE format('SELECT count(*) FILTER (WHERE tenant_id = $1), count(*) FILTER (WHERE tenant_id <> $1) FROM %I.%I', sch, t)
       INTO mine, others USING me;
    IF others > 0 THEN RETURN NEXT t || ': fuite'; END IF;
    IF mine = 0 THEN RETURN NEXT t || ': aucune ligne de test'; END IF;
  END LOOP;
END $$;
