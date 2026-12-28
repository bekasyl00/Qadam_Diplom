-- Leadership and public URLs are provisioned by the project administrator.
-- Neither team membership nor a customer manager invitation grants leadership.
CREATE TABLE portfolio_leads (
    offer_id uuid NOT NULL,
    account_id uuid NOT NULL,
    PRIMARY KEY (offer_id, account_id),
    FOREIGN KEY (offer_id, account_id) REFERENCES delivery_members
);
CREATE TABLE portfolio_stages (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    offer_id uuid NOT NULL,
    version bigint NOT NULL,
    criterion_id uuid NOT NULL,
    account_id uuid NOT NULL,
    public_links jsonb NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(public_links) = 'array'),
    UNIQUE (offer_id, version, criterion_id, account_id),
    FOREIGN KEY (offer_id, version, criterion_id) REFERENCES delivery_criteria,
    FOREIGN KEY (offer_id, account_id) REFERENCES delivery_members
);

CREATE FUNCTION portfolio_on_acceptance() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO portfolio_stages (offer_id, version, criterion_id, account_id)
    SELECT NEW.offer_id, NEW.version, NEW.criterion_id, account_id
    FROM delivery_members
    WHERE offer_id = NEW.offer_id AND side = 'team'
      AND project_role = 'participant' AND revoked_at IS NULL
    ON CONFLICT DO NOTHING;
    RETURN NEW;
END;
$$;
CREATE TRIGGER portfolio_acceptance AFTER INSERT OR UPDATE OF verdict ON delivery_attempts
    FOR EACH ROW WHEN (NEW.verdict = 'Принято') EXECUTE FUNCTION portfolio_on_acceptance();

INSERT INTO portfolio_stages (offer_id, version, criterion_id, account_id)
SELECT x.offer_id, x.version, x.criterion_id, m.account_id
FROM delivery_attempts x JOIN delivery_members m USING (offer_id)
WHERE x.verdict = 'Принято' AND m.side = 'team'
  AND m.project_role = 'participant' AND m.revoked_at IS NULL
ON CONFLICT DO NOTHING;

CREATE VIEW portfolio_accepted AS
SELECT s.*, p.snapshot->>'title' AS title, d.definition->>'result' AS result,
       x.checked, t.technologies, o.task_id
FROM portfolio_stages s
JOIN delivery_projects p ON p.offer_id=s.offer_id AND (p.state->>'Version')::bigint=s.version
JOIN delivery_criteria d ON (d.offer_id,d.version,d.criterion_id)=(s.offer_id,s.version,s.criterion_id)
JOIN delivery_attempts x ON (x.offer_id,x.version,x.criterion_id)=(s.offer_id,s.version,s.criterion_id)
JOIN delivery_members author ON author.offer_id=s.offer_id AND author.account_id=s.account_id
JOIN offers o ON o.id=s.offer_id
JOIN teams t ON t.id=o.team_id
WHERE o.status='accepted' AND x.verdict='Принято' AND x.checked IS NOT NULL
  AND author.side='team' AND author.project_role='participant' AND author.revoked_at IS NULL;
