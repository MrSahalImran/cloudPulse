CREATE TABLE alerts (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id          UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    service_id      UUID REFERENCES services(id) ON DELETE SET NULL,
    source          VARCHAR(50) NOT NULL,
    source_alert_id VARCHAR(255),
    alert_type      VARCHAR(255) NOT NULL,
    severity        VARCHAR(50) NOT NULL,
    region          VARCHAR(100),
    payload         JSONB NOT NULL DEFAULT '{}',
    status          VARCHAR(50) NOT NULL DEFAULT 'open',
    fired_at        TIMESTAMPTZ NOT NULL,
    resolved_at     TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(org_id, source, source_alert_id)
);

CREATE TABLE incidents (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id          UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    title           VARCHAR(500) NOT NULL,
    severity        VARCHAR(50) NOT NULL,
    status          VARCHAR(50) NOT NULL DEFAULT 'open',
    started_at      TIMESTAMPTZ NOT NULL,
    resolved_at     TIMESTAMPTZ,
    resolved_by     UUID REFERENCES users(id) ON DELETE SET NULL,
    ttd_seconds     INTEGER,
    ttr_seconds     INTEGER,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE incident_alerts (
    incident_id UUID NOT NULL REFERENCES incidents(id) ON DELETE CASCADE,
    alert_id    UUID NOT NULL REFERENCES alerts(id) ON DELETE CASCADE,
    PRIMARY KEY (incident_id, alert_id)
);

CREATE INDEX idx_alerts_org_status   ON alerts(org_id, status);
CREATE INDEX idx_alerts_fired_at     ON alerts(fired_at DESC);
CREATE INDEX idx_alerts_service_id   ON alerts(service_id);
CREATE INDEX idx_incidents_org_id    ON incidents(org_id);
CREATE INDEX idx_incidents_status    ON incidents(org_id, status);