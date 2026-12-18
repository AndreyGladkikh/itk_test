-- name: GetWallet :one
SELECT
    *
FROM
    wallets
WHERE
    id = $1
    -- FOR UPDATE
;

-- name: UpsertWallet :exec
INSERT INTO
    wallets (id, balance_amount)
VALUES
    ($1, $2)
ON CONFLICT (id) DO UPDATE
SET
    balance_amount = excluded.balance_amount
;

-- name: GetWalletBalance :one
SELECT
    balance_amount
FROM
    wallets
WHERE
    id = $1
;