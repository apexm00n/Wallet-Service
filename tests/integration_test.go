package tests

import (
	"context"
	"database/sql"
	"sync"
	"testing"
	"time"

	"wallet-service/internal/repository"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

func setupTestDB(t *testing.T) (*pgxpool.Pool, func()) {
	ctx := context.Background()

	// запускаем postgres контейнер для тестов
	postgresContainer, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("test_wallet"),
		postgres.WithUsername("test"),
		postgres.WithPassword("test"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second)),
	)
	require.NoError(t, err)

	connStr, err := postgresContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	// создаём таблицу
	db, err := sql.Open("pgx", connStr)
	require.NoError(t, err)
	defer db.Close()

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS wallets (
			id         UUID PRIMARY KEY,
			balance    BIGINT NOT NULL DEFAULT 0 CHECK (balance >= 0),
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);
	`)
	require.NoError(t, err)

	// создаём пул соединений
	pool, err := pgxpool.New(ctx, connStr)
	require.NoError(t, err)

	cleanup := func() {
		pool.Close()
		require.NoError(t, postgresContainer.Terminate(ctx))
	}

	return pool, cleanup
}

func TestRepository_Create(t *testing.T) {
	pool, cleanup := setupTestDB(t)
	defer cleanup()

	repo := repository.New(pool, 5*time.Second)
	ctx := context.Background()
	walletID := uuid.New()

	// создание кошелька
	err := repo.Create(ctx, walletID)
	assert.NoError(t, err)

	// попытка создать второй раз - должна быть ошибка
	err = repo.Create(ctx, walletID)
	assert.Error(t, err)
	assert.Equal(t, repository.ErrWalletAlreadyExists, err)
}

func TestRepository_Deposit(t *testing.T) {
	pool, cleanup := setupTestDB(t)
	defer cleanup()

	repo := repository.New(pool, 5*time.Second)
	ctx := context.Background()
	walletID := uuid.New()

	// создаём кошелёк
	err := repo.Create(ctx, walletID)
	require.NoError(t, err)

	// пополняем на 1000
	err = repo.Deposit(ctx, walletID, 1000)
	assert.NoError(t, err)

	// проверяем баланс
	balance, err := repo.GetBalance(ctx, walletID)
	assert.NoError(t, err)
	assert.Equal(t, int64(1000), balance)

	// пополняем ещё на 500
	err = repo.Deposit(ctx, walletID, 500)
	assert.NoError(t, err)

	balance, err = repo.GetBalance(ctx, walletID)
	assert.NoError(t, err)
	assert.Equal(t, int64(1500), balance)
}

func TestRepository_Withdraw(t *testing.T) {
	pool, cleanup := setupTestDB(t)
	defer cleanup()

	repo := repository.New(pool, 5*time.Second)
	ctx := context.Background()
	walletID := uuid.New()

	// создаём кошелёк и пополняем
	err := repo.Create(ctx, walletID)
	require.NoError(t, err)
	err = repo.Deposit(ctx, walletID, 1000)
	require.NoError(t, err)

	// снимаем 300
	err = repo.Withdraw(ctx, walletID, 300)
	assert.NoError(t, err)

	balance, err := repo.GetBalance(ctx, walletID)
	assert.NoError(t, err)
	assert.Equal(t, int64(700), balance)

	// пытаемся снять больше, чем есть
	err = repo.Withdraw(ctx, walletID, 1000)
	assert.Error(t, err)
	assert.Equal(t, repository.ErrInsufficientFunds, err)

	// баланс не изменился
	balance, err = repo.GetBalance(ctx, walletID)
	assert.NoError(t, err)
	assert.Equal(t, int64(700), balance)
}

func TestRepository_ConcurrentDeposits(t *testing.T) {
	pool, cleanup := setupTestDB(t)
	defer cleanup()

	repo := repository.New(pool, 5*time.Second)
	ctx := context.Background()
	walletID := uuid.New()

	err := repo.Create(ctx, walletID)
	require.NoError(t, err)

	// проверка конкурентности: 100 горутин, каждая делает 10 deposit по 10
	const goroutines = 100
	const depositsPerGoroutine = 10
	const amount = 10

	var wg sync.WaitGroup
	wg.Add(goroutines)

	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < depositsPerGoroutine; j++ {
				err := repo.Deposit(ctx, walletID, amount)
				require.NoError(t, err)
			}
		}()
	}

	wg.Wait()

	// проверяем итоговый баланс
	balance, err := repo.GetBalance(ctx, walletID)
	assert.NoError(t, err)
	expectedBalance := int64(goroutines * depositsPerGoroutine * amount)
	assert.Equal(t, expectedBalance, balance)
}

func TestRepository_GetBalance_WalletNotFound(t *testing.T) {
	pool, cleanup := setupTestDB(t)
	defer cleanup()

	repo := repository.New(pool, 5*time.Second)
	ctx := context.Background()
	nonExistentID := uuid.New()

	balance, err := repo.GetBalance(ctx, nonExistentID)
	assert.Error(t, err)
	assert.Equal(t, repository.ErrWalletNotFound, err)
	assert.Equal(t, int64(0), balance)
}

func TestRepository_Deposit_WalletNotFound(t *testing.T) {
	pool, cleanup := setupTestDB(t)
	defer cleanup()

	repo := repository.New(pool, 5*time.Second)
	ctx := context.Background()
	nonExistentID := uuid.New()

	err := repo.Deposit(ctx, nonExistentID, 100)
	assert.Error(t, err)
	assert.Equal(t, repository.ErrWalletNotFound, err)
}

func TestRepository_GetWallet(t *testing.T) {
	pool, cleanup := setupTestDB(t)
	defer cleanup()

	repo := repository.New(pool, 5*time.Second)
	ctx := context.Background()
	walletID := uuid.New()

	// создаём и пополняем
	err := repo.Create(ctx, walletID)
	require.NoError(t, err)
	err = repo.Deposit(ctx, walletID, 500)
	require.NoError(t, err)

	// получаем кошелёк
	wallet, err := repo.GetWallet(ctx, walletID)
	assert.NoError(t, err)
	assert.NotNil(t, wallet)
	assert.Equal(t, walletID, wallet.ID)
	assert.Equal(t, int64(500), wallet.Balance)
}
