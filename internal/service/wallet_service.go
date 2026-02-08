package service

import (
	"context"
	"errors"
	"wallet-service/internal/domain"
	"wallet-service/internal/repository"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

var (
	ErrInvalidAmount        = errors.New("amount must be positive")
	ErrInvalidOperationType = errors.New("invalid operation type")
)

type WalletService interface {
	Create(ctx context.Context, walletID uuid.UUID) error
	ProcessOperation(ctx context.Context, walletID uuid.UUID, opType domain.OperationType, amount int64) error
	GetBalance(ctx context.Context, walletID uuid.UUID) (int64, error)
	GetWallet(ctx context.Context, walletID uuid.UUID) (*domain.Wallet, error)
}

type walletService struct {
	repo repository.WalletRepository
	log  zerolog.Logger
}

func New(repo repository.WalletRepository, log zerolog.Logger) WalletService {
	return &walletService{repo: repo, log: log}
}

func (s *walletService) Create(ctx context.Context, walletID uuid.UUID) error {
	return s.repo.Create(ctx, walletID)
}

func (s *walletService) ProcessOperation(ctx context.Context, walletID uuid.UUID, opType domain.OperationType, amount int64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}
	switch opType {
	case domain.OperationDeposit:
		return s.deposit(ctx, walletID, amount)
	case domain.OperationWithdraw:
		return s.withdraw(ctx, walletID, amount)
	default:
		return ErrInvalidOperationType
	}
}

func (s *walletService) deposit(ctx context.Context, walletID uuid.UUID, amount int64) error {
	return s.repo.Deposit(ctx, walletID, amount)
}

func (s *walletService) withdraw(ctx context.Context, walletID uuid.UUID, amount int64) error {
	return s.repo.Withdraw(ctx, walletID, amount)
}

func (s *walletService) GetBalance(ctx context.Context, walletID uuid.UUID) (int64, error) {
	return s.repo.GetBalance(ctx, walletID)
}

func (s *walletService) GetWallet(ctx context.Context, walletID uuid.UUID) (*domain.Wallet, error) {
	return s.repo.GetWallet(ctx, walletID)
}
