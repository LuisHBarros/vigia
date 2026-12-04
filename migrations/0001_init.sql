-- +goose Up
CREATE TABLE checks (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name        text        NOT NULL UNIQUE,
    type        text        NOT NULL,
    target      text        NOT NULL,
    interval_ms integer     NOT NULL,
    timeout_ms  integer     NOT NULL,
    enabled     boolean     NOT NULL DEFAULT true,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE results (
    check_id   bigint      NOT NULL REFERENCES checks (id) ON DELETE CASCADE,
    at         timestamptz NOT NULL,
    status     text        NOT NULL,
    latency_ms integer     NOT NULL,
    error      text
);

CREATE INDEX ON results (check_id, at DESC);

-- +goose Down
DROP TABLE results;
DROP TABLE checks;
