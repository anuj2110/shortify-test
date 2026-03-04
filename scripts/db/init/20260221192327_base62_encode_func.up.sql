CREATE OR REPLACE FUNCTION base62_encode(n BIGINT)
RETURNS TEXT
LANGUAGE plpgsql
IMMUTABLE
STRICT
AS $$
DECLARE
    alphabet CONSTANT TEXT := '0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz';
    base     CONSTANT INT  := 62;
    v        BIGINT := n;
    rem      INT;
    out_text TEXT   := '';
BEGIN
    IF v < 0 THEN
        RAISE EXCEPTION 'base62_encode only supports non-negative integers: %', n
            USING ERRCODE = '22003';
    END IF;

    IF v = 0 THEN
        RETURN '0';
    END IF;

    WHILE v > 0 LOOP
        rem := (v % base)::INT;
        out_text := substr(alphabet, rem + 1, 1) || out_text;
        v := v / base;
    END LOOP;

    RETURN out_text;
END;
$$;