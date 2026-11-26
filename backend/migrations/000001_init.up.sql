BEGIN;

CREATE TABLE users (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email text NOT NULL UNIQUE,
    password text NOT NULL,
    nickname text NOT NULL,
    birthday date
);

CREATE TABLE friendships (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    friend_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    status text NOT NULL DEFAULT 'applied' CHECK (status IN ('applied', 'accepted')),
    CHECK (user_id <> friend_id)
);

CREATE UNIQUE INDEX friendships_pair_unique
ON friendships (LEAST(user_id, friend_id), GREATEST(user_id, friend_id));

COMMIT;
