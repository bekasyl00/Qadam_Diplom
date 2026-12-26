-- Capture the confirmed brief at selection. Existing accepted offers need
-- verified historical snapshots before they can be imported.
CREATE TABLE delivery_projects (
  offer_id uuid PRIMARY KEY REFERENCES offers(id),
  snapshot jsonb NOT NULL,
  revision bigint NOT NULL DEFAULT 1,
  scope_version bigint NOT NULL DEFAULT 1,
  state jsonb NOT NULL DEFAULT '{}',
  closed_at timestamptz,
  result smallint CHECK (result BETWEEN 0 AND 100)
);

CREATE TABLE delivery_criteria (
  offer_id uuid REFERENCES delivery_projects,
  version bigint NOT NULL,
  criterion_id uuid NOT NULL,
  definition jsonb NOT NULL,
  position bigint GENERATED ALWAYS AS IDENTITY,
  PRIMARY KEY (offer_id, version, criterion_id)
);
CREATE TABLE delivery_attempts (
  offer_id uuid NOT NULL,
  version bigint NOT NULL,
  criterion_id uuid NOT NULL,
  attempt integer NOT NULL CHECK (attempt > 0),
  evidence text NOT NULL CHECK (btrim(evidence) <> ''),
  submitted_by text NOT NULL,
  sent timestamptz NOT NULL DEFAULT now(),
  checked_by text,
  checked timestamptz,
  verdict text CHECK (verdict IN ('Принято','Частично','Доработать')),
  reason text,
  CHECK (verdict IS NULL OR verdict = 'Принято' OR coalesce(btrim(reason),'') <> ''),
  PRIMARY KEY (offer_id,version,criterion_id,attempt),
  FOREIGN KEY (offer_id,version,criterion_id) REFERENCES delivery_criteria
);
CREATE UNIQUE INDEX delivery_one_open_attempt ON delivery_attempts
  (offer_id,version,criterion_id) WHERE verdict IS NULL OR verdict = 'Принято';
CREATE TABLE delivery_approvals (
  offer_id uuid REFERENCES delivery_projects,
  version bigint NOT NULL,
  side text NOT NULL CHECK (side IN ('business','team')),
  account_id uuid NOT NULL,
  approved_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (offer_id,version,side),
  UNIQUE (offer_id,version,account_id)
);

CREATE FUNCTION delivery_changes(uuid) RETURNS jsonb LANGUAGE sql STABLE AS
$$ SELECT '[]'::jsonb $$;
CREATE FUNCTION delivery_feedback(uuid,text) RETURNS jsonb LANGUAGE sql STABLE AS
$$ SELECT '{}'::jsonb $$;

-- The owner and accepted team have explicit actor bindings. Invitations
-- outside these bindings are handled separately.
CREATE FUNCTION delivery_initial_members() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF to_regclass('qadam_actor_bindings') IS NOT NULL THEN
    INSERT INTO delivery_members(offer_id,account_id,side)
    SELECT NEW.offer_id,b.account_id,b.role FROM offers o JOIN tasks t ON t.id=o.task_id
    JOIN qadam_actor_bindings b ON
      (b.role='team' AND b.actor_id=o.team_id) OR (b.role='business' AND b.actor_id=t.owner_id)
    WHERE o.id=NEW.offer_id AND b.revoked_at IS NULL;
  END IF;
  RETURN NEW;
END;
$$;
CREATE TRIGGER delivery_members_at_selection AFTER INSERT ON delivery_projects
FOR EACH ROW EXECUTE FUNCTION delivery_initial_members();
