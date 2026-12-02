-- +goose Up
CREATE TABLE circuitos (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    codigo     text NOT NULL UNIQUE,
    nombre     text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE usuarios (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    circuit_id    uuid NOT NULL REFERENCES circuitos(id),
    username      text NOT NULL,
    password_hash text NOT NULL,
    rol           text NOT NULL CHECK (rol IN ('admin','juez','fiscal','defensor','recepcion')),
    activo        boolean NOT NULL DEFAULT true,
    created_at    timestamptz NOT NULL DEFAULT now(),
    UNIQUE (circuit_id, username)
);

CREATE TABLE imputados (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    circuit_id     uuid NOT NULL REFERENCES circuitos(id),
    tipo_documento text NOT NULL DEFAULT 'V',
    documento      text NOT NULL,
    nombres        text NOT NULL,
    apellidos      text NOT NULL,
    created_at     timestamptz NOT NULL DEFAULT now(),
    UNIQUE (circuit_id, tipo_documento, documento)
);

CREATE TABLE expedientes (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    circuit_id   uuid NOT NULL REFERENCES circuitos(id),
    imputado_id  uuid NOT NULL REFERENCES imputados(id),
    codigo_causa text NOT NULL,
    delito       text,
    estatus      text NOT NULL DEFAULT 'activo',
    created_at   timestamptz NOT NULL DEFAULT now(),
    UNIQUE (circuit_id, codigo_causa)
);

CREATE TABLE presentaciones (
    id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    circuit_id         uuid NOT NULL REFERENCES circuitos(id),
    expediente_id      uuid NOT NULL REFERENCES expedientes(id),
    juez_id            uuid REFERENCES usuarios(id),
    fiscal_id          uuid REFERENCES usuarios(id),
    fecha_presentacion timestamptz NOT NULL,
    sala               text,
    estatus            text NOT NULL DEFAULT 'programada'
                       CHECK (estatus IN ('programada','realizada','anulada')),
    observaciones      text,
    creado_por         uuid NOT NULL REFERENCES usuarios(id),
    created_at         timestamptz NOT NULL DEFAULT now(),
    eliminado          boolean NOT NULL DEFAULT false,
    eliminado_por      uuid REFERENCES usuarios(id),
    eliminado_el       timestamptz
);

CREATE TABLE biometrias (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    circuit_id    uuid NOT NULL REFERENCES circuitos(id),
    imputado_id   uuid NOT NULL REFERENCES imputados(id),
    tipo          text NOT NULL CHECK (tipo IN ('huella','rostro')),
    template_hash text NOT NULL,
    metadata      jsonb NOT NULL DEFAULT '{}',
    capturado_por uuid NOT NULL REFERENCES usuarios(id),
    created_at    timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_presentaciones_fecha ON presentaciones (circuit_id, fecha_presentacion DESC);
CREATE INDEX idx_imputados_documento  ON imputados (circuit_id, documento);
CREATE INDEX idx_expedientes_imputado ON expedientes (imputado_id);
CREATE INDEX idx_biometrias_imputado  ON biometrias (imputado_id);

-- +goose Down
DROP TABLE IF EXISTS biometrias, presentaciones, expedientes, imputados, usuarios, circuitos;