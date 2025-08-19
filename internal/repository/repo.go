package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	DB *pgxpool.Pool
}

func New(dbURL string) (*Repo, error) {
	cfg, err := pgxpool.ParseConfig(dbURL)
	if err != nil {
		return nil, err
	}
	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		return nil, err
	}
	return &Repo{DB: pool}, nil
}

type LargeTransfer struct {
	TxHash      string
	From        string
	To          string
	AmountWei   string
	BlockNumber int64
	CreatedAt   time.Time
}

func (r *Repo) InsertLargeTransfer(ctx context.Context, lt LargeTransfer) error {
	_, err := r.DB.Exec(ctx, `
		INSERT INTO large_transfers (tx_hash, from_address, to_address, amount_wei, block_number)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (tx_hash) DO NOTHING
	`, lt.TxHash, lt.From, lt.To, lt.AmountWei, lt.BlockNumber)
	return err
}

func (r *Repo) ListLargeTransfers(ctx context.Context, limit, offset int) ([]LargeTransfer, error) {
	rows, err := r.DB.Query(ctx, `
		SELECT tx_hash, from_address, to_address, amount_wei, block_number, created_at
		FROM large_transfers
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []LargeTransfer
	for rows.Next() {
		var x LargeTransfer
		if err := rows.Scan(&x.TxHash, &x.From, &x.To, &x.AmountWei, &x.BlockNumber, &x.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}
