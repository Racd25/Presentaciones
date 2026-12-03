-- +goose Up
DROP POLICY IF EXISTS tenant_isolation ON usuarios;
DROP POLICY IF EXISTS tenant_isolation ON imputados;
DROP POLICY IF EXISTS tenant_isolation ON expedientes;
DROP POLICY IF EXISTS tenant_isolation ON presentaciones;
DROP POLICY IF EXISTS tenant_isolation ON biometrias;

CREATE POLICY tenant_isolation ON usuarios
    USING (circuit_id = NULLIF(current_setting('app.circuit_id', true), '')::uuid)
    WITH CHECK (circuit_id = NULLIF(current_setting('app.circuit_id', true), '')::uuid);
CREATE POLICY tenant_isolation ON imputados
    USING (circuit_id = NULLIF(current_setting('app.circuit_id', true), '')::uuid)
    WITH CHECK (circuit_id = NULLIF(current_setting('app.circuit_id', true), '')::uuid);
CREATE POLICY tenant_isolation ON expedientes
    USING (circuit_id = NULLIF(current_setting('app.circuit_id', true), '')::uuid)
    WITH CHECK (circuit_id = NULLIF(current_setting('app.circuit_id', true), '')::uuid);
CREATE POLICY tenant_isolation ON presentaciones
    USING (circuit_id = NULLIF(current_setting('app.circuit_id', true), '')::uuid)
    WITH CHECK (circuit_id = NULLIF(current_setting('app.circuit_id', true), '')::uuid);
CREATE POLICY tenant_isolation ON biometrias
    USING (circuit_id = NULLIF(current_setting('app.circuit_id', true), '')::uuid)
    WITH CHECK (circuit_id = NULLIF(current_setting('app.circuit_id', true), '')::uuid);

-- +goose Down
DROP POLICY IF EXISTS tenant_isolation ON usuarios;
DROP POLICY IF EXISTS tenant_isolation ON imputados;
DROP POLICY IF EXISTS tenant_isolation ON expedientes;
DROP POLICY IF EXISTS tenant_isolation ON presentaciones;
DROP POLICY IF EXISTS tenant_isolation ON biometrias;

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