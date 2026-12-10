-- Esquema inicial.
-- Cada carga de una lista crea una "importación" con sus productos. Solo una
-- importación por proveedor está activa; las anteriores se conservan para poder
-- volver atrás.

CREATE TABLE importaciones (
    id           INTEGER PRIMARY KEY,
    proveedor    TEXT    NOT NULL,
    archivo      TEXT    NOT NULL,
    hoja         TEXT    NOT NULL,
    fecha_lista  TEXT,                       -- AAAA-MM-DD, si se detectó
    importada_en TEXT    NOT NULL,           -- RFC 3339
    resumen      TEXT    NOT NULL DEFAULT '{}', -- JSON con los conteos
    activa       INTEGER NOT NULL DEFAULT 0
);

CREATE UNIQUE INDEX importaciones_una_activa
    ON importaciones (proveedor) WHERE activa = 1;

CREATE TABLE productos (
    id             INTEGER PRIMARY KEY,
    importacion_id INTEGER NOT NULL REFERENCES importaciones (id) ON DELETE CASCADE,
    posicion       INTEGER NOT NULL,          -- orden en la lista original
    codigo         TEXT    NOT NULL DEFAULT '',
    nombre         TEXT    NOT NULL,
    rubro          TEXT    NOT NULL DEFAULT '',
    categoria      TEXT    NOT NULL DEFAULT '',
    costo_centavos INTEGER,                   -- NULL si no tiene precio
    estado         TEXT    NOT NULL CHECK (estado IN ('disponible', 'sin_stock', 'sin_precio')),
    fila           INTEGER NOT NULL           -- fila del Excel original
);

CREATE INDEX productos_por_importacion ON productos (importacion_id, posicion);

CREATE TABLE configuracion (
    clave TEXT PRIMARY KEY,
    valor TEXT NOT NULL
);
