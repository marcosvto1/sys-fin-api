package mcp

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gitlab.com/marcosvto/sys-fin-api/internal/usecase/dtos"
)

const testBearer = "test-token-0123456789-abcdef-abcdef"

type recordingTransactionTool struct {
	calls []CreateTransactionInput
}

func (f *recordingTransactionTool) Execute(input CreateTransactionInput) CreateTransactionResponse {
	f.calls = append(f.calls, input)
	return CreateTransactionResponse{Data: &dtos.TransactionOutput{ID: 42}}
}

type recordingListTool struct {
	calls            []ListTransactionInput
	unexpectedWallet int
}

func (f *recordingListTool) Execute(input ListTransactionInput) ListTransactionResponse {
	f.calls = append(f.calls, input)
	wallet := input.Filters.WalletId
	if f.unexpectedWallet != 0 {
		wallet = f.unexpectedWallet
	}
	return ListTransactionResponse{Data: &dtos.FindOutput[dtos.TransactionOutput]{
		Items: []dtos.TransactionOutput{{ID: 123, WalletId: wallet}},
	}}
}

type recordingWalletListTool struct {
	calls int
}

func (f *recordingWalletListTool) Execute(input ListWalletInput) ListWalletResponse {
	f.calls++
	return ListWalletResponse{Data: []dtos.WalletOutput{{ID: 7, Name: "Wallet A"}, {ID: 99, Name: "Wallet Z"}}}
}

type recordingCategoryListTool struct {
	calls int
}

func (f *recordingCategoryListTool) Execute(input ListCategoryInput) ListCategoryResponse {
	f.calls++
	return ListCategoryResponse{Data: []dtos.CategoryOutput{{ID: 1, Name: "Food"}, {ID: 2, Name: "Bills"}}}
}

func TestStreamableHTTP(t *testing.T) {
	fake := &recordingTransactionTool{}
	listFake := &recordingListTool{}
	walletFake := &recordingWalletListTool{}
	categoryFake := &recordingCategoryListTool{}
	h, err := NewHTTPHandler(NewRegistry(fake, listFake, walletFake, categoryFake), testBearer, "7, 8")
	if err != nil {
		t.Fatal(err)
	}
	send := func(auth, origin, payload string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		req.Header.Set("MCP-Protocol-Version", "2025-03-26")
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	init := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"test","version":"1.0.0"}}}`
	for _, token := range []string{"", "Bearer invalid"} {
		r := send(token, "", init)
		if r.Code != http.StatusUnauthorized || r.Header().Get("WWW-Authenticate") != "Bearer" {
			t.Fatalf("want Bearer 401, got %d %s", r.Code, r.Body)
		}
	}
	bearer := "Bearer " + testBearer
	if r := send(bearer, "https://untrusted.example", init); r.Code != http.StatusForbidden {
		t.Fatalf("want 403 for browser origin, got %d %s", r.Code, r.Body)
	}
	if r := send(bearer, "", init); r.Code != http.StatusOK || !strings.Contains(r.Body.String(), "\"serverInfo\"") {
		t.Fatalf("initialize failed: %d %s", r.Code, r.Body)
	}
	if r := send(bearer, "", `{"jsonrpc":"2.0","method":"notifications/initialized"}`); r.Code != http.StatusAccepted {
		t.Fatalf("initialized notification failed: %d %s", r.Code, r.Body)
	}
	list := send(bearer, "", `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)
	if body := list.Body.String(); list.Code != http.StatusOK || !strings.Contains(body, "\"create_transaction\"") ||
		!strings.Contains(body, "\"list_transactions\"") || !strings.Contains(body, "\"list_wallets\"") ||
		!strings.Contains(body, "\"list_categories\"") || !strings.Contains(body, "\"readOnlyHint\":true") ||
		strings.Contains(body, "auth_token") || strings.Contains(body, testBearer) || strings.Contains(body, "\"paid\"") {
		t.Fatalf("unexpected tool discovery: HTTP %d", list.Code)
	}

	call := func(wallet string) json.RawMessage {
		t.Helper()
		r := send(bearer, "", strings.ReplaceAll(`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"create_transaction","arguments":{"transaction":{"transaction_type":"DEBIT","description":"test","short_description":"t","category_id":5,"wallet_id":WALLET,"transaction_at":"2026-01-01","amount":2.5}}}}`, "WALLET", wallet))
		var reply struct{ Result json.RawMessage }
		if r.Code != http.StatusOK || json.Unmarshal(r.Body.Bytes(), &reply) != nil || reply.Result == nil {
			t.Fatalf("call failed: %d %s", r.Code, r.Body)
		}
		return reply.Result
	}
	if denied := call("9"); !strings.Contains(string(denied), "\"isError\":true") || len(fake.calls) != 0 {
		t.Fatalf("out-of-scope wallet was not rejected: %s", denied)
	}
	if result := call("7"); !strings.Contains(string(result), "\"id\":42") || len(fake.calls) != 1 {
		t.Fatalf("allowed tool call failed: %s", result)
	}
	if input := fake.calls[0]; input.AuthToken != testBearer || input.Transaction.WalletId != 7 {
		t.Fatalf("unexpected arguments passed to existing tool")
	}

	listCall := func(filters string) string {
		t.Helper()
		rec := send(bearer, "", `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"list_transactions","arguments":{"filters":`+filters+`}}}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("list call failed: HTTP %d %s", rec.Code, rec.Body)
		}
		return rec.Body.String()
	}
	for _, filters := range []string{
		`{"wallet_id":9,"page_number":1,"page_size":10}`,
		`{"wallet_id":0,"page_number":1,"page_size":10}`,
		`{"wallet_id":-1,"page_number":1,"page_size":10}`,
		`{"wallet_id":7,"page_number":1,"page_size":101}`,
		`{"wallet_id":7,"page_number":10001,"page_size":10}`,
	} {
		if body := listCall(filters); !strings.Contains(body, "\"isError\":true") || len(listFake.calls) != 0 {
			t.Fatalf("unsafe list query reached the tool: %s", body)
		}
	}
	if body := listCall(`{"page_number":1,"page_size":10}`); !strings.Contains(body, "\"isError\":true") && !strings.Contains(body, "\"error\":") {
		t.Fatalf("listing without a wallet was not rejected: %s", body)
	}
	if len(listFake.calls) != 0 {
		t.Fatal("missing wallet reached the list tool")
	}
	filters := `{"wallet_id":8,"page_number":2,"page_size":10,"month":"12","year":"2026","category_id":3}`
	if body := listCall(filters); !strings.Contains(body, "\"id\":123") || len(listFake.calls) != 1 {
		t.Fatalf("allowed listing failed: %s", body)
	}
	got := listFake.calls[0]
	if got.AuthToken != testBearer || got.Filters != (dtos.FindTransactionInput{
		WalletId: 8, PageNumber: 2, PageSize: 10, Month: "12", Year: "2026", CategoryId: 3,
	}) {
		t.Fatal("list arguments were not forwarded with the scoped wallet")
	}
	listFake.unexpectedWallet = 7
	if body := listCall(filters); !strings.Contains(body, "\"isError\":true") || strings.Contains(body, "\"id\":123") {
		t.Fatal("response included another wallet's transaction")
	}

	walletsCall := send(bearer, "", `{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"list_wallets","arguments":{}}}`)
	if body := walletsCall.Body.String(); walletsCall.Code != http.StatusOK || !strings.Contains(body, "\"id\":7") || strings.Contains(body, "\"id\":99") {
		t.Fatalf("wallet listing did not enforce MCP wallet scope: %s", body)
	}
	if walletFake.calls != 1 {
		t.Fatal("wallet listing tool was not called")
	}

	categoriesCall := send(bearer, "", `{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"list_categories","arguments":{}}}`)
	if body := categoriesCall.Body.String(); categoriesCall.Code != http.StatusOK || !strings.Contains(body, "\"Food\"") || !strings.Contains(body, "\"Bills\"") {
		t.Fatalf("category listing failed: %s", body)
	}
	if categoryFake.calls != 1 {
		t.Fatal("category listing tool was not called")
	}
}

func TestStreamableHTTPRequiresConfiguration(t *testing.T) {
	registry := NewRegistry(&recordingTransactionTool{}, &recordingListTool{}, &recordingWalletListTool{}, &recordingCategoryListTool{})
	for _, bad := range []struct{ token, wallets string }{{"", "7"}, {"short", "7"}, {testBearer, ""}, {testBearer, "7,0"}, {testBearer, "no"}} {
		if _, err := NewHTTPHandler(registry, bad.token, bad.wallets); err == nil {
			t.Fatal("accepted invalid token or wallet configuration")
		}
	}
}
