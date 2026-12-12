BEGIN;
CREATE TABLE wishes (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 wishlist_id uuid NOT NULL REFERENCES wishlists(id) ON DELETE CASCADE,
 title text NOT NULL CHECK (btrim(title) <> ''),
 description text NOT NULL DEFAULT '',
 image text,
 product_link text,
 amount_minor bigint CHECK (amount_minor >= 0),
 currency text CHECK (currency ~ '^[A-Z]{3}$'),
 CHECK ((amount_minor IS NULL) = (currency IS NULL))
);
CREATE TABLE wish_items (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 wish_id uuid NOT NULL REFERENCES wishes(id) ON DELETE CASCADE,
 title text NOT NULL CHECK (btrim(title) <> ''),
 position integer NOT NULL CHECK (position BETWEEN 1 AND 20),
 booked_by uuid REFERENCES users(id) ON DELETE SET NULL,
 UNIQUE (wish_id, position)
);
COMMIT;
