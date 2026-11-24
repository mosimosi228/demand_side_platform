DROP INDEX IF EXISTS idx_auction_users_user_id;
DROP TABLE IF EXISTS auction_users;
ALTER TABLE auctions DROP COLUMN IF EXISTS is_private;
