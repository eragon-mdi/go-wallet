package sqlrepo

const checkWallet = `
SELECT 
	true
FROM
	wallets
WHERE 
	id = $1
`

const getBalance = `
SELECT id,
 	balance, last_update
FROM
	wallets
WHERE 
	id = $1`

const txIncreaseBalance = `
UPDATE wallets
SET balance = balance + $2,
    last_update = now()
WHERE id = $1
RETURNING id, balance, last_update
`

const txDecreaseBalance = `
UPDATE wallets
SET balance = balance - $2,
last_update = now()
WHERE id = $1 AND balance >= $2
RETURNING id, balance, last_update
`

const saveOperation = `
INSERT INTO operations 
	(id, wallet_id, type, amount, status, created_at, completed_at, balance_after)
VALUES 
	($1,$2,$3,$4,$5,$6,$7,$8)
`

const upsertOperation = `
INSERT INTO operations 
	(id, wallet_id, type, amount, status, created_at, completed_at, balance_after)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
ON CONFLICT (id) DO UPDATE
SET status = EXCLUDED.status,
	completed_at = EXCLUDED.completed_at,
	balance_after = EXCLUDED.balance_after
`

// To change for another realisation
// const txChangeBalanceStartSelectForUpdate = `
// SELECT
// 	balance
// FROM
// 	wallets
// WHERE
// 	id = $1
// FOR UPDATE
// `

// const txChangeBalanceEnd = `
// SELECT
// 	id, balance, last_update
// FROM
// 	wallets
// WHERE
// 	id = $1
// `

// const txDecreaseBalance = `
// UPDATE
// 	wallets
// SET
// 	balance = balance - $2,
// 	last_update = now()
// WHERE id = $1
// AND balance + $2 >= 0
// RETURNING
// 	id, balance, last_update
// `

// const txIncreaseBalance = `
// UPDATE
// 	wallets
// SET
// 	balance = balance + $2,
// 	last_update = now()
// WHERE id = $1
// AND
// RETURNING
// 	id, balance, last_update
// `
