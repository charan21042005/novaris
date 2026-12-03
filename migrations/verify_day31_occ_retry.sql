-- ==============================================================================
-- NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
-- VERIFICATION HARNESS: Day 31 - Optimistic Concurrency Control (OCC) Retry Loop
-- FILE: migrations/verify_day31_occ_retry.sql
-- ==============================================================================
--
-- Objective (Phase 3, Day 31 — OCC Refinement):
--   Demonstrate PostgreSQL MVCC row-version conflict detection followed by an
--   automatic fresh-snapshot retry (`WHERE id = :id AND version = :v_fresh`) so
--   concurrent settlements NEVER drop data or lose updates!
-- ==============================================================================

\set ON_ERROR_STOP on

BEGIN;

DO $$
DECLARE
    v_user_id    UUID := '00000000-0000-0000-0000-000000000031';
    v_account_id UUID := 'a0000000-0000-0000-0000-000000000031';
    v_rows       INT;
    v_seen_ver   INT;
    v_final_bal  BIGINT;
    v_final_ver  INT;
BEGIN
    RAISE NOTICE '================================================================';
    RAISE NOTICE 'NOVARIS DAY 31: POSTGRESQL MVCC OCC AUTO-RETRY VERIFICATION';
    RAISE NOTICE '================================================================';

    DELETE FROM accounts WHERE id = v_account_id;
    INSERT INTO accounts (id, user_id, account_type, currency, balance_cents, version)
    VALUES (v_account_id, v_user_id, 'WALLET', 'USD', 50000, 1);

    -- 1. Concurrent Writer A wins on version = 1 -> version = 2 (-10000 cents):
    UPDATE accounts
    SET balance_cents = balance_cents - 10000,
        version       = version + 1,
        updated_at    = NOW()
    WHERE id = v_account_id AND version = 1 AND balance_cents >= 10000;

    -- 2. Writer B attempts commit with stale expected_version = 1 -> 0 rows affected!
    UPDATE accounts
    SET balance_cents = balance_cents - 15000,
        version       = version + 1,
        updated_at    = NOW()
    WHERE id = v_account_id AND version = 1 AND balance_cents >= 15000;
    GET DIAGNOSTICS v_rows = ROW_COUNT;

    IF v_rows <> 0 THEN
        RAISE EXCEPTION 'OCC FAILURE: Stale write unexpectedly modified % rows!', v_rows;
    END IF;
    RAISE NOTICE '[CONFLICT DETECTED] Writer B matched 0 rows on stale version=1 -> retrying cleanly!';

    -- 3. Automatic Retry-On-Conflict: Re-read fresh version (2) and re-execute CAS write!
    SELECT version INTO v_seen_ver FROM accounts WHERE id = v_account_id;
    UPDATE accounts
    SET balance_cents = balance_cents - 15000,
        version       = version + 1,
        updated_at    = NOW()
    WHERE id = v_account_id AND version = v_seen_ver AND balance_cents >= 15000;
    GET DIAGNOSTICS v_rows = ROW_COUNT;

    IF v_rows <> 1 THEN
        RAISE EXCEPTION 'RETRY FAILURE: Fresh retry on version=% affected % rows!', v_seen_ver, v_rows;
    END IF;

    SELECT balance_cents, version INTO v_final_bal, v_final_ver FROM accounts WHERE id = v_account_id;
    IF v_final_bal <> 25000 OR v_final_ver <> 3 THEN
        RAISE EXCEPTION 'DATA DRIFT: Expected bal=25000 & ver=3, got bal=% ver=%', v_final_bal, v_final_ver;
    END IF;

    RAISE NOTICE '[CONFLICT RESOLVED] Retry committed on version=2 -> final bal=% cents ($250.00), version=%!',
        v_final_bal, v_final_ver;
END $$;

COMMIT;
