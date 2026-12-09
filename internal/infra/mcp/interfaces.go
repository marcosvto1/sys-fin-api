package mcp

import "gitlab.com/marcosvto/sys-fin-api/internal/usecase/dtos"

// CreateTransactionTool defines the transport contract for MCP transaction creation.
type CreateTransactionTool interface {
	Execute(input CreateTransactionInput) CreateTransactionResponse
}

// CreateTransactionInput is the MCP payload contract for transaction creation.
type CreateTransactionInput struct {
	AuthToken   string                      `json:"auth_token"`
	Transaction dtos.CreateTransactionInput `json:"transaction"`
}

// ErrorOutput normalizes MCP errors with project context/message semantics.
type ErrorOutput struct {
	Context string `json:"context"`
	Message string `json:"message"`
}

// CreateTransactionResponse is the normalized MCP response contract.
type CreateTransactionResponse struct {
	Data   *dtos.TransactionOutput `json:"data,omitempty"`
	Errors []ErrorOutput           `json:"errors,omitempty"`
}
