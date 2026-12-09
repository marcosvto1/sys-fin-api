package mcp

import (
	"errors"
	"strconv"
	"strings"

	"gitlab.com/marcosvto/sys-fin-api/internal/usecase"
	"gitlab.com/marcosvto/sys-fin-api/internal/usecase/dtos"
	"gitlab.com/marcosvto/sys-fin-api/pkg/errorable"
)

type TransactionListTool struct {
	FindTransactionUseCase usecase.IFindTransaction
	AuthToken              string
}

func NewTransactionListTool(findTransactionUC usecase.IFindTransaction, authToken string) *TransactionListTool {
	return &TransactionListTool{
		FindTransactionUseCase: findTransactionUC,
		AuthToken:              authToken,
	}
}

func (tool *TransactionListTool) Execute(input ListTransactionInput) ListTransactionResponse {
	if err := tool.validateAuth(input.AuthToken); err != nil {
		return ListTransactionResponse{Errors: []ErrorOutput{toErrorOutput(err)}}
	}

	filters := normalizeFindTransactionInput(input.Filters)
	validationErrors := validateListTransactionInput(filters)
	if len(validationErrors) > 0 {
		return ListTransactionResponse{Errors: validationErrors}
	}

	output, err := tool.FindTransactionUseCase.Execute(filters)
	if err != nil {
		return ListTransactionResponse{Errors: []ErrorOutput{toErrorOutput(err)}}
	}

	return ListTransactionResponse{Data: &output}
}

func (tool *TransactionListTool) validateAuth(authToken string) error {
	if tool.AuthToken == "" {
		return nil
	}

	if authToken != tool.AuthToken {
		return errors.New(errorable.UNAUTHORIZED)
	}

	return nil
}

func normalizeFindTransactionInput(input dtos.FindTransactionInput) dtos.FindTransactionInput {
	if input.CategoryId == 0 {
		input.CategoryId = -1
	}
	if input.WalletId == 0 {
		input.WalletId = -1
	}
	if input.Id == 0 {
		input.Id = -1
	}
	return input
}

func validateListTransactionInput(input dtos.FindTransactionInput) []ErrorOutput {
	var validationErrors []ErrorOutput

	if input.PageNumber <= 0 {
		validationErrors = append(validationErrors, toErrorOutput(errors.New(errorable.INVALID_VALUE_FIELD)))
	}

	if input.PageSize <= 0 {
		validationErrors = append(validationErrors, toErrorOutput(errors.New(errorable.INVALID_VALUE_FIELD)))
	}

	if input.CategoryId != -1 && input.CategoryId <= 0 {
		validationErrors = append(validationErrors, toErrorOutput(errors.New(errorable.INVALID_VALUE_FIELD)))
	}

	if input.WalletId != -1 && input.WalletId <= 0 {
		validationErrors = append(validationErrors, toErrorOutput(errors.New(errorable.INVALID_VALUE_FIELD)))
	}

	month := strings.TrimSpace(input.Month)
	year := strings.TrimSpace(input.Year)
	if month != "" {
		monthInt, err := strconv.Atoi(month)
		if err != nil || len(month) != 2 || monthInt < 1 || monthInt > 12 {
			validationErrors = append(validationErrors, toErrorOutput(errors.New(errorable.INVALID_VALUE_FIELD)))
		}
		if year == "" {
			validationErrors = append(validationErrors, toErrorOutput(errors.New(errorable.INVALID_VALUE_FIELD)))
		}
	}

	if year != "" {
		yearInt, err := strconv.Atoi(year)
		if err != nil || len(year) != 4 || yearInt <= 0 {
			validationErrors = append(validationErrors, toErrorOutput(errors.New(errorable.INVALID_VALUE_FIELD)))
		}
		if month == "" {
			validationErrors = append(validationErrors, toErrorOutput(errors.New(errorable.INVALID_VALUE_FIELD)))
		}
	}

	return validationErrors
}
