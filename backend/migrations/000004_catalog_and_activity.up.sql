BEGIN;
ALTER TABLE users ADD COLUMN is_admin boolean NOT NULL DEFAULT false,
                  ADD COLUMN notifications_enabled boolean NOT NULL DEFAULT true;
CREATE TABLE ad_products (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    title text NOT NULL,
    description text NOT NULL DEFAULT '',
    image text,
    referral_link text NOT NULL,
    amount_minor bigint CHECK (amount_minor >= 0),
    currency text CHECK (currency ~ '^[A-Z]{3}$'),
    CHECK ((amount_minor IS NULL) = (currency IS NULL))
);
CREATE TABLE ad_categories (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    title text NOT NULL UNIQUE
);
CREATE TABLE ad_product_categories (
    product_id uuid NOT NULL REFERENCES ad_products ON DELETE CASCADE,
    category_id uuid NOT NULL REFERENCES ad_categories,
    PRIMARY KEY (product_id, category_id)
);
CREATE TABLE comments (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    wish_id uuid NOT NULL REFERENCES wishes ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES users ON DELETE CASCADE,
    text text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE notifications (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users ON DELETE CASCADE,
    kind text NOT NULL CHECK (kind IN ('friend_request','comment','birthday')),
    friendship_id uuid REFERENCES friendships ON DELETE CASCADE,
    comment_id uuid REFERENCES comments ON DELETE CASCADE,
    birthday_user_id uuid REFERENCES users ON DELETE CASCADE,
    birthday_date date,
    created_at timestamptz NOT NULL DEFAULT now(),
    is_read boolean NOT NULL DEFAULT false,
    UNIQUE (user_id,birthday_user_id,birthday_date)
);
COMMIT;
