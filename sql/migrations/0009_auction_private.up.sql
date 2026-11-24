ALTER TABLE auctions
    ADD COLUMN is_private BOOLEAN NOT NULL DEFAULT false;

CREATE TABLE auction_users
(
    auction_id uuid        NOT NULL REFERENCES auctions (id) ON DELETE CASCADE,
    user_id    uuid        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (auction_id, user_id)
);

CREATE INDEX idx_auction_users_user_id ON auction_users (user_id);
