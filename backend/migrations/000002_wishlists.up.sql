CREATE TABLE wishlists (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title text NOT NULL CHECK (btrim(title) <> ''),
    description text NOT NULL DEFAULT '',
    share_token uuid NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    booking_visibility_mode text NOT NULL DEFAULT 'hidden' CHECK (booking_visibility_mode IN ('hidden','visible'))
);

