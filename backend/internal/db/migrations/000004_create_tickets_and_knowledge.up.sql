CREATE EXTENSION IF NOT EXISTS vector;

CREATE TABLE tickets (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id              UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    source              VARCHAR(50) NOT NULL,
    source_ticket_id    VARCHAR(255) NOT NULL,
    title               VARCHAR(500) NOT NULL,
    description         TEXT,
    resolution          TEXT,
    services            TEXT[] NOT NULL DEFAULT '{}',
    labels              TEXT[] NOT NULL DEFAULT '{}',
    severity            VARCHAR(50),
    occurred_at         TIMESTAMPTZ,
    resolved_at         TIMESTAMPTZ,
    raw_data            JSONB NOT NULL DEFAULT '{}',
    embedding           vector(1536),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(org_id, source, source_ticket_id)
);

CREATE TABLE rca_analyses (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id              UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    incident_id         UUID NOT NULL REFERENCES incidents(id) ON DELETE CASCADE,
    model_version       VARCHAR(100) NOT NULL,
    prompt_hash         VARCHAR(64),
    root_cause          TEXT,
    recommended_fix     TEXT,
    confidence          VARCHAR(50),
    similar_ticket_ids  UUID[] NOT NULL DEFAULT '{}',
    raw_response        TEXT,
    tokens_used         INTEGER,
    generated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE knowledge_graph_edges (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id          UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    source_node     VARCHAR(255) NOT NULL,
    target_node     VARCHAR(255) NOT NULL,
    node_type       VARCHAR(50) NOT NULL,
    co_occurrence   INTEGER NOT NULL DEFAULT 1,
    last_seen_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(org_id, source_node, target_node)
);

CREATE INDEX idx_tickets_org_id   ON tickets(org_id);
CREATE INDEX idx_tickets_embedding ON tickets
    USING ivfflat (embedding vector_cosine_ops)
    WITH (lists = 100);
CREATE INDEX idx_rca_incident_id  ON rca_analyses(incident_id);
CREATE INDEX idx_kg_edges_org_id  ON knowledge_graph_edges(org_id);
CREATE INDEX idx_kg_source_node   ON knowledge_graph_edges(org_id, source_node);