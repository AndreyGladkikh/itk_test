CREATE TABLE wallets (
    id uuid PRIMARY KEY DEFAULT GEN_RANDOM_UUID(),
    balance_amount bigint NOT NULL
)
;
