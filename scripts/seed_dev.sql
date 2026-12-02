INSERT INTO circuitos (id, codigo, nombre) VALUES
 ('11111111-1111-1111-1111-111111111111','barinas','Circuito Judicial Penal de Barinas'),
 ('22222222-2222-2222-2222-222222222222','caracas','Circuito Judicial Penal de Caracas');

INSERT INTO usuarios (id, circuit_id, username, password_hash, rol) VALUES
 ('aaaaaaaa-0000-0000-0000-000000000001','11111111-1111-1111-1111-111111111111','jrecepcion','dev-hash-sustituir-por-bcrypt','recepcion'),
 ('aaaaaaaa-0000-0000-0000-000000000002','22222222-2222-2222-2222-222222222222','crecepcion','dev-hash-sustituir-por-bcrypt','recepcion');

INSERT INTO imputados (circuit_id, tipo_documento, documento, nombres, apellidos) VALUES
 ('11111111-1111-1111-1111-111111111111','V','12345678','Juan','Pérez'),
 ('22222222-2222-2222-2222-222222222222','V','87654321','María','López');

INSERT INTO expedientes (circuit_id, imputado_id, codigo_causa, delito)
SELECT '11111111-1111-1111-1111-111111111111', id, 'LP01-P-2026-000001', 'Hurto calificado'
  FROM imputados WHERE documento = '12345678';
INSERT INTO expedientes (circuit_id, imputado_id, codigo_causa, delito)
SELECT '22222222-2222-2222-2222-222222222222', id, 'LP01-P-2026-000002', 'Estafa'
  FROM imputados WHERE documento = '87654321';

INSERT INTO presentaciones (circuit_id, expediente_id, creado_por, fecha_presentacion, sala)
SELECT '11111111-1111-1111-1111-111111111111', e.id, 'aaaaaaaa-0000-0000-0000-000000000001', now() + interval '2 hours', 'Sala 1'
  FROM expedientes e WHERE e.codigo_causa = 'LP01-P-2026-000001';
INSERT INTO presentaciones (circuit_id, expediente_id, creado_por, fecha_presentacion, sala)
SELECT '22222222-2222-2222-2222-222222222222', e.id, 'aaaaaaaa-0000-0000-0000-000000000002', now() + interval '3 hours', 'Sala 2'
  FROM expedientes e WHERE e.codigo_causa = 'LP01-P-2026-000002';