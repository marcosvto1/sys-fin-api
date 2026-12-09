package mcp

import (
	"errors"
	"testing"

	"gitlab.com/marcosvto/sys-fin-api/internal/usecase/dtos"
	"gitlab.com/marcosvto/sys-fin-api/pkg/errorable"
)

type findTransactionUseCaseMock struct {
	called       bool
	received     dtos.FindTransactionInput
	output       dtos.FindOutput[dtos.TransactionOutput]
	err          error
}

func (m *findTransactionUseCaseMock) Execute(input dtos.FindTransactionInput) (dtos.FindOutput[dtos.TransactionOutput], error) {
	m.called = true
	m.received = input
	if m.err != nil {
		return dtos.FindOutput[dtos.TransactionOutput]{}, m.err
	}
	return m.output, nil
}

func TestTransactionListToolExecuteSuccess(t *testing.T) {
	uc := &findTransactionUseCaseMock{output: dtos.FindOutput[dtos.TransactionOutput]{
		Items: []dtos.TransactionOutput{{ID: 10, Description: "Compra"}},
	}}
	tool := NewTransactionListTool(uc, "token-123")

	response := tool.Execute(ListTransactionInput{
		AuthToken: "token-123",
		Filters: dtos.FindTransactionInput{
			PageNumber: 1,
			PageSize:   10,
		},
	})

	if !uc.called {
		t.Fatal("expected usecase to be called")
	}
	if len(response.Errors) > 0 {
		t.Fatalf("expected no errors, got %v", response.Errors)
	}
	if response.Data == nil || len(response.Data.Items) != 1 {
		t.Fatalf("expected one transaction in output, got %+v", response.Data)
	}
	if uc.received.CategoryId != -1 || uc.received.WalletId != -1 {
		t.Fatalf("expected default filters category_id and wallet_id to be -1, got %+v", uc.received)
	}
}

func TestTransactionListToolExecuteUnauthorized(t *testing.T) {
	uc := &findTransactionUseCaseMock{}
	tool := NewTransactionListTool(uc, "token-123")

	response := tool.Execute(ListTransactionInput{
		AuthToken: "invalid-token",
		Filters: dtos.FindTransactionInput{
			PageNumber: 1,
			PageSize:   10,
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

func TestTransactionListToolExecuteValidationError(t *testing.T) {
	uc := &findTransactionUseCaseMock{}
	tool := NewTransactionListTool(uc, "")

	response := tool.Execute(ListTransactionInput{
		Filters: dtos.FindTransactionInput{
			PageNumber: 0,
			PageSize:   0,
			Month:      "13",
			Year:       "2026",
		},
	})

	if uc.called {
		t.Fatal("expected usecase not to be called when payload is invalid")
	}
	if len(response.Errors) == 0 {
		t.Fatal("expected validation errors")
	}
}

func TestTransactionListToolExecuteUseCaseError(t *testing.T) {
	uc := &findTransactionUseCaseMock{err: errors.New(errorable.INTERNAL_ERROR)}
	tool := NewTransactionListTool(uc, "")

	response := tool.Execute(ListTransactionInput{
		Filters: dtos.FindTransactionInput{
			PageNumber: 1,
			PageSize:   10,
		},
	})

	if !uc.called {
		t.Fatal("expected usecase to be called")
	}
	if len(response.Errors) == 0 {
		t.Fatal("expected mapped usecase error")
	}
	if response.Errors[0].Context != errorable.INTERNAL_ERROR {
		t.Fatalf("expected internal_error context, got %s", response.Errors[0].Context)
	}
}
