package mcp

import "gitlab.com/marcosvto/sys-fin-api/internal/usecase/dtos"

// CreateTransactionTool defines the transport contract for MCP transaction creation.
type CreateTransactionTool interface {
	Execute(input CreateTransactionInput) CreateTransactionResponse
}

// ListTransactionTool defines the transport contract for MCP transaction listing.
type ListTransactionTool interface {
	Execute(input ListTransactionInput) ListTransactionResponse
}

// ListWalletTool defines the transport contract for MCP wallet listing.
type ListWalletTool interface {
	Execute(input ListWalletInput) ListWalletResponse
}

// ListCategoryTool defines the transport contract for MCP category listing.
type ListCategoryTool interface {
	Execute(input ListCategoryInput) ListCategoryResponse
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

// ListTransactionInput is the MCP payload contract for transaction listing.
type ListTransactionInput struct {
	AuthToken string                    `json:"auth_token"`
	Filters   dtos.FindTransactionInput `json:"filters"`
}

// ListTransactionResponse is the normalized MCP response contract.
type ListTransactionResponse struct {
	Data   *dtos.FindOutput[dtos.TransactionOutput] `json:"data,omitempty"`
	Errors []ErrorOutput                            `json:"errors,omitempty"`
}

// ListWalletInput is the MCP payload contract for wallet listing.
type ListWalletInput struct {
	AuthToken string `json:"auth_token"`
}

// ListWalletResponse is the normalized MCP response contract.
type ListWalletResponse struct {
	Data   []dtos.WalletOutput `json:"data,omitempty"`
	Errors []ErrorOutput       `json:"errors,omitempty"`
}

// ListCategoryInput is the MCP payload contract for category listing.
type ListCategoryInput struct {
	AuthToken string `json:"auth_token"`
}

// ListCategoryResponse is the normalized MCP response contract.
type ListCategoryResponse struct {
	Data   []dtos.CategoryOutput `json:"data,omitempty"`
	Errors []ErrorOutput         `json:"errors,omitempty"`
}
