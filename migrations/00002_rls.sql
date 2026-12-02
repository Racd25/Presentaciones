-- +goose Up
-- Rol de aplicación: mínimo privilegio. NO superusuario, NO dueño, NO bypass.
-- ⚠️ Password SOLO de desarrollo local. En producción: secreto rotado o Managed Identity.
CREATE ROLE app_runtime LOGIN PASSWORD 'dev_app_cambia_esto'
    NOSUPERUSER NOCREATEDB NOCREATEROLE NOBYPASSRLS;

GRANT USAGE ON SCHEMA public TO app_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO app_runtime;
ALTER DEFAULT PRIVILEGES IN SCHEMA public
    GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO app_runtime;

ALTER TABLE usuarios       ENABLE ROW LEVEL SECURITY;
ALTER TABLE imputados      ENABLE ROW LEVEL SECURITY;
ALTER TABLE expedientes    ENABLE ROW LEVEL SECURITY;
ALTER TABLE presentaciones ENABLE ROW LEVEL SECURITY;
ALTER TABLE biometrias     ENABLE ROW LEVEL SECURITY;

-- FORCE: la política aplica incluso al dueño de la tabla.
-- (El superusuario del contenedor SÍ la salta: por eso la app jamás se conecta como 'judicial'.)
ALTER TABLE usuarios       FORCE ROW LEVEL SECURITY;
ALTER TABLE imputados      FORCE ROW LEVEL SECURITY;
ALTER TABLE expedientes    FORCE ROW LEVEL SECURITY;
ALTER TABLE presentaciones FORCE ROW LEVEL SECURITY;
ALTER TABLE biometrias     FORCE ROW LEVEL SECURITY;

-- Fail-closed: sin app.circuit_id seteado, current_setting devuelve NULL => 0 filas.
CREATE POLICY tenant_isolation ON usuarios
    USING (circuit_id = current_setting('app.circuit_id', true)::uuid)
    WITH CHECK (circuit_id = current_setting('app.circuit_id', true)::uuid);
CREATE POLICY tenant_isolation ON imputados
    USING (circuit_id = current_setting('app.circuit_id', true)::uuid)
    WITH CHECK (circuit_id = current_setting('app.circuit_id', true)::uuid);
CREATE POLICY tenant_isolation ON expedientes
    USING (circuit_id = current_setting('app.circuit_id', true)::uuid)
    WITH CHECK (circuit_id = current_setting('app.circuit_id', true)::uuid);
CREATE POLICY tenant_isolation ON presentaciones
    USING (circuit_id = current_setting('app.circuit_id', true)::uuid)
    WITH CHECK (circuit_id = current_setting('app.circuit_id', true)::uuid);
CREATE POLICY tenant_isolation ON biometrias
    USING (circuit_id = current_setting('app.circuit_id', true)::uuid)
    WITH CHECK (circuit_id = current_setting('app.circuit_id', true)::uuid);

-- +goose Down
DROP POLICY IF EXISTS tenant_isolation ON usuarios, imputados, expedientes, presentaciones, biometrias;
ALTER TABLE usuarios, imputados, expedientes, presentaciones, biometrias DISABLE ROW LEVEL SECURITY;
REVOKE ALL ON ALL TABLES IN SCHEMA public FROM app_runtime;
DROP ROLE IF EXISTS app_runtime;