-- +goose Up
CREATE TABLE accounts (
  id            uuid PRIMARY KEY DEFAULT uuidv7(),
  username      text NOT NULL,
  password_hash text NOT NULL,
  created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX accounts_username_lower_uq ON accounts (lower(username));

CREATE TABLE characters (
  id          uuid PRIMARY KEY DEFAULT uuidv7(),
  account_id  uuid NOT NULL UNIQUE REFERENCES accounts (id) ON DELETE CASCADE,
  name        text NOT NULL,
  race        smallint NOT NULL CHECK (race BETWEEN 1 AND 3),
  map_id      integer NOT NULL DEFAULT 1,
  pos_x       integer NOT NULL,
  pos_y       integer NOT NULL,
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX characters_name_lower_uq ON characters (lower(name));

-- +goose Down
DROP TABLE characters;
DROP TABLE accounts;
