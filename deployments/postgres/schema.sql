-- PostgreSQL schema for Blossam Gateway cluster mode

CREATE TABLE IF NOT EXISTS config_snapshots (
    id          UUID PRIMARY KEY,
    version     INTEGER NOT NULL,
    checksum    TEXT NOT NULL,
    payload     JSONB NOT NULL,
    created_by  TEXT NOT NULL DEFAULT 'admin',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    active      BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE INDEX IF NOT EXISTS idx_config_snapshots_active ON config_snapshots(active) WHERE active = TRUE;

CREATE TABLE IF NOT EXISTS audit_logs (
    id          BIGSERIAL PRIMARY KEY,
    actor       TEXT NOT NULL,
    action      TEXT NOT NULL,
    resource    TEXT NOT NULL,
    diff        JSONB,
    client_ip   TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS api_keys (
    id          UUID PRIMARY KEY,
    key_hash    TEXT UNIQUE NOT NULL,
    owner       TEXT NOT NULL,
    scopes      TEXT[] NOT NULL DEFAULT '{}',
    expires_at  TIMESTAMPTZ,
    revoked_at  TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
