CREATE TABLE qadam_organizations (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  owner_actor uuid UNIQUE NOT NULL,
  verified_at timestamptz
);
ALTER TABLE delivery_members ADD COLUMN project_role text NOT NULL DEFAULT 'participant'
  CHECK (project_role IN ('participant','manager','teacher'));
CREATE TABLE qadam_invitations (
  offer_id uuid REFERENCES offers,
  target uuid REFERENCES qadam_accounts,
  invited_by uuid NOT NULL REFERENCES qadam_accounts,
  project_role text NOT NULL CHECK (project_role IN ('manager','teacher')),
  status text NOT NULL CHECK(status IN ('pending','accepted','revoked')),
  expires_at timestamptz NOT NULL DEFAULT (now()+interval '7 days'),
  PRIMARY KEY(offer_id,target),
  CHECK (target<>invited_by)
);
