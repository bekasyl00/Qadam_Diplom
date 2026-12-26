CREATE TABLE qadam_accounts (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  issuer text NOT NULL,
  subject text NOT NULL,
  disabled boolean NOT NULL DEFAULT false,
  UNIQUE (issuer,subject)
);
CREATE TABLE qadam_sessions (
  token_hash bytea PRIMARY KEY,
  account_id uuid NOT NULL REFERENCES qadam_accounts,
  device text NOT NULL,
  expires_at timestamptz NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  revoked_at timestamptz
);
CREATE INDEX qadam_session_owner ON qadam_sessions(account_id);
CREATE TABLE delivery_members (
  offer_id uuid REFERENCES offers,
  account_id uuid REFERENCES qadam_accounts,
  side text NOT NULL CHECK (side IN ('business','team')),
  revoked_at timestamptz,
  PRIMARY KEY (offer_id,account_id)
);

-- Provision actor bindings out of band. A verified mailbox grants no role.
CREATE TABLE qadam_actor_bindings (
  account_id uuid PRIMARY KEY REFERENCES qadam_accounts,
  role text NOT NULL CHECK (role IN ('business','team')),
  actor_id uuid NOT NULL,
  display_name text NOT NULL,
  revoked_at timestamptz
);
CREATE TABLE qadam_login_limits (
  source text PRIMARY KEY,
  started timestamptz NOT NULL DEFAULT now(),
  attempts int NOT NULL
);
