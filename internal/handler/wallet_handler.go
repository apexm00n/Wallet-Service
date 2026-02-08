package handler

import (
	"errors"
	"wallet-service/internal/domain"
	"wallet-service/internal/handler/dto"
	"wallet-service/internal/repository"
	"wallet-service/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type WalletHandler struct {
	svc service.WalletService
}

func New(svc service.WalletService) *WalletHandler {
	return &WalletHandler{svc: svc}
}


func (h *WalletHandler) PostWallet(c *fiber.Ctx) error {
	var req dto.WalletRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: "invalid json"})
	}

	err := h.svc.ProcessOperation(c.Context(), req.WalletID, domain.OperationType(req.OperationType), req.Amount)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidAmount), errors.Is(err, service.ErrInvalidOperationType):
			return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: err.Error()})
		case errors.Is(err, repository.ErrWalletNotFound):
			return c.Status(fiber.StatusNotFound).JSON(dto.ErrorResponse{Error: "wallet not found"})
		case errors.Is(err, repository.ErrInsufficientFunds):
			return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: "insufficient funds"})
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{Error: "internal error"})
		}
	}

	return c.SendStatus(fiber.StatusOK)
}

func (h *WalletHandler) GetWallet(c *fiber.Ctx) error {
	idStr := c.Params("id")
	walletID, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: "invalid uuid"})
	}

	balance, err := h.svc.GetBalance(c.Context(), walletID)
	if err != nil {
		if errors.Is(err, repository.ErrWalletNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(dto.ErrorResponse{Error: "wallet not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{Error: "internal error"})
	}

	return c.JSON(dto.BalanceResponse{
		WalletID: walletID,
		Balance:  balance,
	})
}

func (h *WalletHandler) CreateWallet(c *fiber.Ctx) error {
	var req dto.CreateWalletRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: "invalid json"})
	}

	if req.WalletID == uuid.Nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: "invalid uuid"})
	}

	err := h.svc.Create(c.Context(), req.WalletID)
	if err != nil {
		if errors.Is(err, repository.ErrWalletAlreadyExists) {
			return c.Status(fiber.StatusConflict).JSON(dto.ErrorResponse{Error: "wallet already exists"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{Error: "internal error"})
	}

	return c.Status(fiber.StatusCreated).JSON(req)
}