package mcp

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"net/http"
	"strconv"
	"strings"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"gitlab.com/marcosvto/sys-fin-api/internal/usecase/dtos"
)

const (
	maxMCPRequestBytes = 64 << 10
	maxListPageSize    = 100
	maxListPageNumber  = 10000
)

type transactionArgs struct {
	Transaction transactionFields `json:"transaction" jsonschema:"Transaction to create; transaction_at uses YYYY-MM-DD"`
}

// The existing create use case does not set Paid; do not advertise that
// field to clients until the use case supports it.
type transactionFields struct {
	TransactionType  string  `json:"transaction_type"`
	Description      string  `json:"description"`
	ShortDescription string  `json:"short_description,omitempty"`
	CategoryID       int     `json:"category_id"`
	WalletID         int     `json:"wallet_id"`
	TransactionAt    string  `json:"transaction_at" jsonschema:"Transaction date in YYYY-MM-DD format"`
	Amount           float64 `json:"amount"`
}

type listArgs struct {
	Filters listFields `json:"filters"`
}

type listFields struct {
	WalletID   int    `json:"wallet_id" jsonschema:"ID of a wallet authorized for this MCP credential"`
	PageNumber int    `json:"page_number" jsonschema:"Page number from 1 to 10000"`
	PageSize   int    `json:"page_size" jsonschema:"Entries per page from 1 to 100"`
	Month      string `json:"month,omitempty" jsonschema:"Optional MM; send with year"`
	Year       string `json:"year,omitempty" jsonschema:"Optional YYYY; send with month"`
	CategoryID int    `json:"category_id,omitempty" jsonschema:"Optional category ID"`
}

// NewHTTPHandler exposes the existing transaction tools over MCP Streamable HTTP.
func NewHTTPHandler(registry *Registry, token, walletIDs string) (http.Handler, error) {
	if len(token) < 32 || strings.ContainsAny(token, " \t\n\r") {
		return nil, errors.New("MCP_AUTH_TOKEN must contain at least 32 non-whitespace characters and no spaces")
	}
	if registry == nil || registry.TransactionCreate == nil || registry.TransactionList == nil || registry.WalletList == nil || registry.CategoryList == nil {
		return nil, errors.New("MCP transaction tools are not configured")
	}
	wallets := make(map[int]struct{})
	for _, raw := range strings.Split(walletIDs, ",") {
		id, err := strconv.Atoi(strings.TrimSpace(raw))
		if err != nil || id <= 0 {
			return nil, errors.New("MCP_WALLET_IDS must be a comma-separated list of positive wallet IDs")
		}
		wallets[id] = struct{}{}
	}

	server := sdk.NewServer(&sdk.Implementation{Name: "sys-fin-api", Version: "1.0.0"}, nil)
	nonDestructive := false
	sdk.AddTool(server, &sdk.Tool{
		Name:        "create_transaction",
		Description: "Creates a financial transaction in an allowed wallet. Confirm the details before calling. Never retry blindly; a duplicate entry could be created.",
		Annotations: &sdk.ToolAnnotations{DestructiveHint: &nonDestructive, OpenWorldHint: &nonDestructive},
	}, func(_ context.Context, _ *sdk.CallToolRequest, args transactionArgs) (*sdk.CallToolResult, any, error) {
		if _, allowed := wallets[args.Transaction.WalletID]; !allowed {
			return nil, nil, errors.New("wallet_id is not authorized for this MCP credential")
		}
		tx := args.Transaction
		result := registry.TransactionCreate.Execute(CreateTransactionInput{
			AuthToken: token,
			Transaction: dtos.CreateTransactionInput{
				TransactionType: tx.TransactionType, Description: tx.Description,
				ShortDescription: tx.ShortDescription, CategoryId: tx.CategoryID,
				WalletId: tx.WalletID, TransactionAt: tx.TransactionAt, Amount: tx.Amount,
			},
		})
		if len(result.Errors) != 0 {
			return nil, nil, errors.New("transaction was not created; check required fields, date, category and wallet")
		}
		if result.Data == nil {
			return nil, nil, errors.New("transaction was not confirmed")
		}
		return nil, result.Data, nil
	})

	sdk.AddTool(server, &sdk.Tool{
		Name:        "list_transactions",
		Description: "Lists one page of transactions from a single authorized wallet. Does not change any data.",
		Annotations: &sdk.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: &nonDestructive},
	}, func(_ context.Context, _ *sdk.CallToolRequest, args listArgs) (*sdk.CallToolResult, any, error) {
		f := args.Filters
		if _, allowed := wallets[f.WalletID]; !allowed {
			return nil, nil, errors.New("wallet_id must identify an authorized wallet")
		}
		if f.PageNumber < 1 || f.PageNumber > maxListPageNumber || f.PageSize < 1 || f.PageSize > maxListPageSize {
			return nil, nil, errors.New("page_number must be 1–10000 and page_size 1–100")
		}
		result := registry.TransactionList.Execute(ListTransactionInput{
			AuthToken: token,
			Filters: dtos.FindTransactionInput{
				WalletId: f.WalletID, CategoryId: f.CategoryID,
				PageNumber: f.PageNumber, PageSize: f.PageSize,
				Month: strings.TrimSpace(f.Month), Year: strings.TrimSpace(f.Year),
			},
		})
		if len(result.Errors) != 0 || result.Data == nil {
			return nil, nil, errors.New("transactions could not be listed; check the filters or try again later")
		}
		for _, item := range result.Data.Items {
			if item.WalletId != f.WalletID {
				return nil, nil, errors.New("transaction response is outside the requested wallet")
			}
		}
		return nil, result.Data, nil
	})

	sdk.AddTool(server, &sdk.Tool{
		Name:        "list_wallets",
		Description: "Lists wallets allowed for this MCP credential. Does not change any data.",
		Annotations: &sdk.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: &nonDestructive},
	}, func(_ context.Context, _ *sdk.CallToolRequest, _ struct{}) (*sdk.CallToolResult, any, error) {
		result := registry.WalletList.Execute(ListWalletInput{AuthToken: token})
		if len(result.Errors) != 0 {
			return nil, nil, errors.New("wallets could not be listed; try again later")
		}
		allowed := make([]dtos.WalletOutput, 0, len(result.Data))
		for _, wallet := range result.Data {
			if _, ok := wallets[wallet.ID]; ok {
				allowed = append(allowed, wallet)
			}
		}
		return nil, allowed, nil
	})

	sdk.AddTool(server, &sdk.Tool{
		Name:        "list_categories",
		Description: "Lists all categories available for transaction classification. Does not change any data.",
		Annotations: &sdk.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: &nonDestructive},
	}, func(_ context.Context, _ *sdk.CallToolRequest, _ struct{}) (*sdk.CallToolResult, any, error) {
		result := registry.CategoryList.Execute(ListCategoryInput{AuthToken: token})
		if len(result.Errors) != 0 {
			return nil, nil, errors.New("categories could not be listed; try again later")
		}
		return nil, result.Data, nil
	})

	transport := sdk.NewStreamableHTTPHandler(func(*http.Request) *sdk.Server {
		return server
	}, &sdk.StreamableHTTPOptions{Stateless: true, JSONResponse: true})

	expected := sha256.Sum256([]byte(token))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Bearer-only CLI endpoint: browser-origin requests are not supported.
		if r.Header.Get("Origin") != "" {
			http.Error(w, "Origin not allowed", http.StatusForbidden)
			return
		}
		parts := strings.Fields(r.Header.Get("Authorization"))
		if len(r.Header.Values("Authorization")) != 1 || len(parts) != 2 ||
			!strings.EqualFold(parts[0], "Bearer") {
			rejectBearer(w)
			return
		}
		actual := sha256.Sum256([]byte(parts[1]))
		if subtle.ConstantTimeCompare(actual[:], expected[:]) != 1 {
			rejectBearer(w)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxMCPRequestBytes)
		transport.ServeHTTP(w, r)
	}), nil
}

func rejectBearer(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	http.Error(w, "Unauthorized", http.StatusUnauthorized)
}
