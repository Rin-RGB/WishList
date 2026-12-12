BEGIN;

CREATE FUNCTION prevent_booked_wish_deletion() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF EXISTS (SELECT 1 FROM wish_items WHERE wish_id = OLD.id AND booked_by IS NOT NULL) THEN
        RAISE EXCEPTION 'wish contains booked items'
            USING ERRCODE = '23514', CONSTRAINT = 'wish_has_active_booking';
    END IF;
    RETURN OLD;
END;
$$;

CREATE TRIGGER protect_booked_wish
BEFORE DELETE ON wishes
FOR EACH ROW EXECUTE FUNCTION prevent_booked_wish_deletion();

COMMIT;
