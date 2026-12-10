BEGIN;
DROP TABLE notifications, comments, ad_product_categories, ad_categories, ad_products;
ALTER TABLE users DROP COLUMN notifications_enabled, DROP COLUMN is_admin;
COMMIT;
