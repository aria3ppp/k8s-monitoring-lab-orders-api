-- MANUAL GATE. Do not run until:
--   1. v1 traffic has been zero for a full soak period.
--   2. A fresh CNPG backup exists.
--   3. The app release that removed the v1 route is live.
--
-- This is irreversible; rollback is restore-from-backup or a forward fix.
ALTER TABLE orders DROP COLUMN IF EXISTS customer_name;
DROP INDEX IF EXISTS orders_customer_name_idx;
