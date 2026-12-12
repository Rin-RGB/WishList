BEGIN;
DROP TRIGGER protect_booked_wish ON wishes;
DROP FUNCTION prevent_booked_wish_deletion();
COMMIT;
