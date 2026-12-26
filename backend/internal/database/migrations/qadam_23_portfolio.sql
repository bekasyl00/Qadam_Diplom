CREATE TABLE portfolio_history (
    id text NOT NULL,
    revision integer NOT NULL CHECK (revision > 0),
    material jsonb NOT NULL,
    approved boolean NOT NULL,
    publication jsonb CHECK (publication IS NULL OR approved),
    PRIMARY KEY (id, revision)
);
