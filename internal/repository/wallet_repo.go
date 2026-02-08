package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"wallet-service/internal/domain"
)

var (
	ErrWalletNotFound      = errors.New("wallet not found")
	ErrInsufficientFunds   = errors.New("insufficient funds")
	ErrWalletAlreadyExists = errors.New("wallet already exists")
)

type WalletRepository interface {
	Deposit(ctx context.Context, walletID uuid.UUID, amount int64) error
	Withdraw(ctx context.Context, walletID uuid.UUID, amount int64) error
	GetBalance(ctx context.Context, walletID uuid.UUID) (int64, error)
	GetWallet(ctx context.Context, walletID uuid.UUID) (*domain.Wallet, error)
	Exists(ctx context.Context, walletID uuid.UUID) (bool, error)
	Create(ctx context.Context, walletID uuid.UUID) error
}

type walletRepo struct {
	pool    *pgxpool.Pool
	timeout time.Duration
}

func New(pool *pgxpool.Pool, queryTimeout time.Duration) WalletRepository {
	return &walletRepo{pool: pool, timeout: queryTimeout}
}

func (r *walletRepo) Deposit(ctx context.Context, walletID uuid.UUID, amount int64) error {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()
	result, err := r.pool.Exec(ctx,
		`UPDATE wallets SET balance = balance + $1, updated_at = now() WHERE id = $2`,
		amount, walletID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrWalletNotFound
	}
	return nil
}

func (r *walletRepo) Withdraw(ctx context.Context, walletID uuid.UUID, amount int64) error {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()
	result, err := r.pool.Exec(ctx,
		`UPDATE wallets SET balance = balance - $1, updated_at = now() 
		 WHERE id = $2 AND balance >= $1`,
		amount, walletID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		exists, err := r.Exists(ctx, walletID)
		if err != nil {
			return err
		}
		if !exists {
			return ErrWalletNotFound
		}
		return ErrInsufficientFunds
	}
	return nil
}

func (r *walletRepo) GetBalance(ctx context.Context, walletID uuid.UUID) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()
	var balance int64
	err := r.pool.QueryRow(ctx,
		`SELECT balance FROM wallets WHERE id = $1`, walletID).Scan(&balance)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, ErrWalletNotFound
		}
		return 0, err
	}
	return balance, nil
}

func (r *walletRepo) GetWallet(ctx context.Context, walletID uuid.UUID) (*domain.Wallet, error) {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()
	var w domain.Wallet
	err := r.pool.QueryRow(ctx,
		`SELECT id, balance, created_at, updated_at FROM wallets WHERE id = $1`,
		walletID).Scan(&w.ID, &w.Balance, &w.CreatedAt, &w.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrWalletNotFound
		}
		return nil, err
	}
	return &w, nil
}

func (r *walletRepo) Exists(ctx context.Context, walletID uuid.UUID) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()
	var exists bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM wallets WHERE id = $1)`, walletID).Scan(&exists)
	return exists, err
}

func (r *walletRepo) Create(ctx context.Context, walletID uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()
	result, err := r.pool.Exec(ctx,
		`INSERT INTO wallets (id, balance) VALUES ($1, 0) ON CONFLICT (id) DO NOTHING`,
		walletID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrWalletAlreadyExists
	}
	return nil
}
