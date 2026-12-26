CREATE TABLE delivery_reviews (
  offer_id uuid REFERENCES delivery_projects,
  author text NOT NULL,
  side text NOT NULL CHECK (side IN ('business','team')),
  rating smallint NOT NULL CHECK (rating BETWEEN 1 AND 5),
  comment text NOT NULL CHECK (btrim(comment) <> ''),
  submitted_at timestamptz NOT NULL DEFAULT now(),
  reply text,
  moderation text NOT NULL DEFAULT 'visible' CHECK (moderation IN ('visible','reported','removed')),
  PRIMARY KEY (offer_id,author),
  UNIQUE (offer_id,side)
);
CREATE VIEW released_delivery_reviews AS
SELECT r.offer_id, r.side, r.rating, r.comment, r.reply
FROM delivery_reviews r JOIN delivery_projects p USING (offer_id)
WHERE p.closed_at IS NOT NULL AND r.moderation='visible'
AND (now() >= p.closed_at + interval '168 hours' OR EXISTS (
  SELECT 1 FROM delivery_reviews other WHERE other.offer_id=r.offer_id AND other.side<>r.side
));

CREATE OR REPLACE FUNCTION delivery_feedback(uuid,text) RETURNS jsonb LANGUAGE sql STABLE AS $$
  SELECT coalesce(jsonb_object_agg(r.side,jsonb_strip_nulls(jsonb_build_object(
    'rating',r.rating,'text',r.comment,'reply',r.reply))),'{}')
  FROM delivery_reviews r WHERE r.offer_id=$1 AND r.moderation='visible'
    AND (r.side=$2 OR EXISTS(SELECT 1 FROM released_delivery_reviews v
      WHERE v.offer_id=r.offer_id AND v.side=r.side))
$$;
