CREATE TABLE change_requests (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  offer_id uuid NOT NULL REFERENCES delivery_projects,
  base_version bigint NOT NULL,
  field text NOT NULL CHECK (field IN ('scope','deadline')),
  before_value text NOT NULL,
  after_value text NOT NULL,
  reason text NOT NULL,
  impact text NOT NULL,
  author text NOT NULL,
  author_side text NOT NULL CHECK (author_side IN ('business','team')),
  created_at timestamptz NOT NULL DEFAULT now(),
  decided_by text CHECK (decided_by <> author),
  decision text CHECK (decision IN ('accepted','rejected','conflict')),
  reply text,
  decided_at timestamptz
);

CREATE OR REPLACE FUNCTION delivery_changes(uuid) RETURNS jsonb LANGUAGE sql STABLE AS $$
  SELECT coalesce(jsonb_agg(jsonb_strip_nulls(jsonb_build_object(
    'id',id,'version',base_version,'author',author_side,'created',created_at,
    'field',field,'before',before_value,'after',after_value,'reason',reason,'impact',impact,
    'decision',CASE decision WHEN 'accepted' THEN 'Принято' WHEN 'rejected' THEN 'Отклонено'
      WHEN 'conflict' THEN 'Конфликт' END,
    'by',CASE WHEN decided_by IS NULL THEN NULL WHEN author_side='business' THEN 'team' ELSE 'business' END,
    'reply',reply,'date',decided_at)) ORDER BY id),'[]')
  FROM change_requests WHERE offer_id=$1
$$;
