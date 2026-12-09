package mcp

import (
	"errors"
	"testing"

	"gitlab.com/marcosvto/sys-fin-api/internal/usecase/dtos"
	"gitlab.com/marcosvto/sys-fin-api/pkg/errorable"
)

type createTransactionUseCaseMock struct {
	called bool
	output dtos.TransactionOutput
	err    error
}

func (m *createTransactionUseCaseMock) Execute(input dtos.CreateTransactionInput) (dtos.TransactionOutput, error) {
	m.called = true
	if m.err != nil {
		return dtos.TransactionOutput{}, m.err
	}
	return m.output, nil
}

func TestTransactionCreateToolExecuteSuccess(t *testing.T) {
	uc := &createTransactionUseCaseMock{output: dtos.TransactionOutput{ID: 10, Description: "Compra"}}
	tool := NewTransactionCreateTool(uc, "token-123")

	response := tool.Execute(CreateTransactionInput{
		AuthToken: "token-123",
		Transaction: dtos.CreateTransactionInput{
			TransactionType: "debit",
			Description:     "Compra mercado",
			CategoryId:      1,
			WalletId:        1,
			TransactionAt:   "2026-05-23",
			Amount:          100,
		},
	})

	if !uc.called {
		t.Fatal("expected usecase to be called")
	}
	if len(response.Errors) > 0 {
		t.Fatalf("expected no errors, got %v", response.Errors)
	}
	if response.Data == nil || response.Data.ID != 10 {
		t.Fatalf("expected output data with id=10, got %+v", response.Data)
	}
}

func TestTransactionCreateToolExecuteUnauthorized(t *testing.T) {
	uc := &createTransactionUseCaseMock{}
	tool := NewTransactionCreateTool(uc, "token-123")

	response := tool.Execute(CreateTransactionInput{
		AuthToken: "invalid-token",
		Transaction: dtos.CreateTransactionInput{
			TransactionType: "debit",
			Description:     "Compra mercado",
			CategoryId:      1,
			WalletId:        1,
			TransactionAt:   "2026-05-23",
			Amount:          100,
		},
	})

	if uc.called {
		t.Fatal("expected usecase not to be called on unauthorized request")
	}
	if len(response.Errors) == 0 {
		t.Fatal("expected unauthorized error")
	}
	if response.Errors[0].Context != errorable.UNAUTHORIZED {
		t.Fatalf("expected unauthorized context, got %s", response.Errors[0].Context)
	}
}

func TestTransactionCreateToolExecuteValidationError(t *testing.T) {
	uc := &createTransactionUseCaseMock{}
	tool := NewTransactionCreateTool(uc, "")

	response := tool.Execute(CreateTransactionInput{
		Transaction: dtos.CreateTransactionInput{
			TransactionType: "",
			Description:     "",
			CategoryId:      0,
			WalletId:        0,
			TransactionAt:   "invalid-date",
			Amount:          0,
		},
	})

	if uc.called {
		t.Fatal("expected usecase not to be called when payload is invalid")
	}
	if len(response.Errors) == 0 {
		t.Fatal("expected validation errors")
	}
}

func TestTransactionCreateToolExecuteUseCaseError(t *testing.T) {
	uc := &createTransactionUseCaseMock{err: errors.New(errorable.FAILED_TO_CREATE_TRANSACTION)}
	tool := NewTransactionCreateTool(uc, "")

	response := tool.Execute(CreateTransactionInput{
		Transaction: dtos.CreateTransactionInput{
			TransactionType: "debit",
			Description:     "Compra mercado",
			CategoryId:      1,
			WalletId:        1,
			TransactionAt:   "2026-05-23",
			Amount:          100,
		},
	})

	if !uc.called {
		t.Fatal("expected usecase to be called")
	}
	if len(response.Errors) == 0 {
		t.Fatal("expected mapped usecase error")
	}
	if response.Errors[0].Context != errorable.FAILED_TO_CREATE_TRANSACTION {
		t.Fatalf("expected failed_to_create_transaction context, got %s", response.Errors[0].Context)
	}
}
