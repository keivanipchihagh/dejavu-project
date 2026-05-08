-- Migrate Order/Position/Trade ids inside backtests JSONB from uuid strings
-- to per-backtest sequential int32. The Go models switched from
-- uuid.UUID to int32 for these inner ids; the existing rows still
-- carry uuid strings inside the JSONB blob and would fail to unmarshal
-- under the new struct (json field type mismatch).
--
-- Idempotent: rewrites only entries whose ids are still strings. Rows
-- already migrated (numeric ids) are skipped.
--
-- Stop artemis before running: backtest writers must not race the rewrite.

DO $$
DECLARE
    r              RECORD;
    new_positions  JSONB;
    new_orders     JSONB;
    pos            JSONB;
    ord            JSONB;
    trade          JSONB;
    new_pos        JSONB;
    new_ord        JSONB;
    new_trades     JSONB;
    pos_seq        INTEGER;
    ord_seq        INTEGER;
    trade_seq      INTEGER;
BEGIN
    FOR r IN SELECT id, positions, orders FROM backtests
    LOOP
        -- Skip rows already migrated. We detect by inspecting the first
        -- position's id type; if it's a number we're done.
        IF jsonb_typeof(r.positions->0->'id') = 'number' THEN
            CONTINUE;
        END IF;

        new_positions := '[]'::jsonb;
        new_orders    := '[]'::jsonb;
        pos_seq       := 0;
        ord_seq       := 0;
        trade_seq     := 0;

        -- Walk positions: replace id, entry_order.id, entry_order.trades[*].id,
        -- exit_order.id (if present), exit_order.trades[*].id.
        FOR pos IN SELECT * FROM jsonb_array_elements(COALESCE(r.positions, '[]'::jsonb))
        LOOP
            pos_seq := pos_seq + 1;
            new_pos := jsonb_set(pos, '{id}', to_jsonb(pos_seq));

            -- entry_order
            IF pos ? 'entry_order' AND jsonb_typeof(pos->'entry_order') = 'object' THEN
                ord_seq := ord_seq + 1;
                new_ord := jsonb_set(pos->'entry_order', '{id}', to_jsonb(ord_seq));
                new_trades := '[]'::jsonb;
                FOR trade IN SELECT * FROM jsonb_array_elements(COALESCE(new_ord->'trades', '[]'::jsonb))
                LOOP
                    trade_seq := trade_seq + 1;
                    new_trades := new_trades || jsonb_build_array(jsonb_set(trade, '{id}', to_jsonb(trade_seq)));
                END LOOP;
                new_ord := jsonb_set(new_ord, '{trades}', new_trades);
                new_pos := jsonb_set(new_pos, '{entry_order}', new_ord);
            END IF;

            -- exit_order (may be null/absent for open positions)
            IF pos ? 'exit_order' AND jsonb_typeof(pos->'exit_order') = 'object' THEN
                ord_seq := ord_seq + 1;
                new_ord := jsonb_set(pos->'exit_order', '{id}', to_jsonb(ord_seq));
                new_trades := '[]'::jsonb;
                FOR trade IN SELECT * FROM jsonb_array_elements(COALESCE(new_ord->'trades', '[]'::jsonb))
                LOOP
                    trade_seq := trade_seq + 1;
                    new_trades := new_trades || jsonb_build_array(jsonb_set(trade, '{id}', to_jsonb(trade_seq)));
                END LOOP;
                new_ord := jsonb_set(new_ord, '{trades}', new_trades);
                new_pos := jsonb_set(new_pos, '{exit_order}', new_ord);
            END IF;

            new_positions := new_positions || jsonb_build_array(new_pos);
        END LOOP;

        -- Walk top-level orders[] the same way (independent counter is
        -- fine — orders[] is a flat audit log; no cross-references).
        ord_seq   := 0;
        trade_seq := 0;
        FOR ord IN SELECT * FROM jsonb_array_elements(COALESCE(r.orders, '[]'::jsonb))
        LOOP
            ord_seq := ord_seq + 1;
            new_ord := jsonb_set(ord, '{id}', to_jsonb(ord_seq));
            new_trades := '[]'::jsonb;
            FOR trade IN SELECT * FROM jsonb_array_elements(COALESCE(new_ord->'trades', '[]'::jsonb))
            LOOP
                trade_seq := trade_seq + 1;
                new_trades := new_trades || jsonb_build_array(jsonb_set(trade, '{id}', to_jsonb(trade_seq)));
            END LOOP;
            new_ord := jsonb_set(new_ord, '{trades}', new_trades);
            new_orders := new_orders || jsonb_build_array(new_ord);
        END LOOP;

        UPDATE backtests
           SET positions = new_positions,
               orders    = new_orders
         WHERE id = r.id;
    END LOOP;
END
$$;
