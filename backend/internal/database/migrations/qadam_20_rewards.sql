CREATE TABLE delivery_rewards (
  offer_id uuid NOT NULL,
  version bigint NOT NULL,
  criterion_id uuid NOT NULL,
  attempt integer NOT NULL,
  points integer NOT NULL CHECK (points BETWEEN 1 AND 100),
  awarded_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (offer_id,criterion_id),
  FOREIGN KEY (offer_id,version,criterion_id,attempt) REFERENCES delivery_attempts
);

CREATE FUNCTION reward_delivery_attempt() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  INSERT INTO delivery_rewards(offer_id,version,criterion_id,attempt,points)
  SELECT offer_id,version,criterion_id,NEW.attempt,(definition->>'weight')::int
  FROM delivery_criteria WHERE offer_id=NEW.offer_id AND version=NEW.version
    AND criterion_id=NEW.criterion_id ON CONFLICT DO NOTHING;
  RETURN NEW;
END;
$$;
CREATE TRIGGER award_accepted_delivery AFTER UPDATE OF verdict ON delivery_attempts
FOR EACH ROW WHEN (NEW.verdict='Принято' AND OLD.verdict IS NULL)
EXECUTE FUNCTION reward_delivery_attempt();

INSERT INTO delivery_rewards(offer_id,version,criterion_id,attempt,points)
SELECT offer_id,version,criterion_id,attempt,(definition->>'weight')::int
FROM delivery_criteria JOIN delivery_attempts USING(offer_id,version,criterion_id)
WHERE verdict='Принято' ON CONFLICT DO NOTHING;
