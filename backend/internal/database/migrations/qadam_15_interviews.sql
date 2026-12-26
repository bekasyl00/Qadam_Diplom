CREATE TABLE interview_revisions (
    owner_id text NOT NULL,
    draft_id text NOT NULL,
    revision bigint NOT NULL CHECK (revision > 0),
    answers jsonb NOT NULL,
    PRIMARY KEY (owner_id, draft_id, revision)
);
