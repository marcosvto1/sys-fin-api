package mcp

import (
	"errors"
	"strings"
	"time"

	"gitlab.com/marcosvto/sys-fin-api/internal/usecase"
	"gitlab.com/marcosvto/sys-fin-api/internal/usecase/dtos"
	"gitlab.com/marcosvto/sys-fin-api/pkg/errorable"
)

type TransactionCreateTool struct {
	CreateTransactionUseCase usecase.ICreateTransaction
	AuthToken                string
}

func NewTransactionCreateTool(createTransactionUC usecase.ICreateTransaction, authToken string) *TransactionCreateTool {
	return &TransactionCreateTool{
		CreateTransactionUseCase: createTransactionUC,
		AuthToken:                authToken,
	}
}

func (tool *TransactionCreateTool) Execute(input CreateTransactionInput) CreateTransactionResponse {
	if err := tool.validateAuth(input.AuthToken); err != nil {
		return CreateTransactionResponse{Errors: []ErrorOutput{toErrorOutput(err)}}
	}

	validationErrors := validateCreateTransactionInput(input.Transaction)
	if len(validationErrors) > 0 {
		return CreateTransactionResponse{Errors: validationErrors}
	}

	output, err := tool.CreateTransactionUseCase.Execute(input.Transaction)
	if err != nil {
		return CreateTransactionResponse{Errors: []ErrorOutput{toErrorOutput(err)}}
	}

	return CreateTransactionResponse{Data: &output}
}

func (tool *TransactionCreateTool) validateAuth(authToken string) error {
	if tool.AuthToken == "" {
		return nil
	}

	if authToken != tool.AuthToken {
		return errors.New(errorable.UNAUTHORIZED)
	}

	return nil
}

func validateCreateTransactionInput(input dtos.CreateTransactionInput) []ErrorOutput {
	var validationErrors []ErrorOutput

	if strings.TrimSpace(input.TransactionType) == "" {
		validationErrors = append(validationErrors, toErrorOutput(errors.New(errorable.INVALID_VALUE_FIELD)))
	}

	if strings.TrimSpace(input.Description) == "" {
		validationErrors = append(validationErrors, toErrorOutput(errors.New(errorable.INVALID_VALUE_FIELD)))
	}

	if input.Amount <= 0 {
		validationErrors = append(validationErrors, toErrorOutput(errors.New(errorable.INVALID_VALUE_FIELD)))
	}

	if input.CategoryId <= 0 || input.WalletId <= 0 {
		validationErrors = append(validationErrors, toErrorOutput(errors.New(errorable.INVALID_VALUE_FIELD)))
	}

	if _, err := time.Parse("2006-01-02", input.TransactionAt); err != nil {
		validationErrors = append(validationErrors, toErrorOutput(errors.New(errorable.INVALID_VALUE_FIELD)))
	}

	return validationErrors
}

func toErrorOutput(err error) ErrorOutput {
	return ErrorOutput{
		Context: err.Error(),
		Message: errorable.Get(err.Error()),
	}
}
