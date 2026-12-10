package database

import (
	"reflect"
	"strings"
	"testing"
)

func TestTransactionFindQueries(t *testing.T) {
	for _, tt := range []struct {
		name    string
		options FindTransactionOptions
		where   string
		args    []any
		limit   string
	}{
		{"unfiltered", FindTransactionOptions{WalletId: -1, CategoryId: -1}, "", nil, "LIMIT $1 OFFSET $2"},
		{"wallet only", FindTransactionOptions{WalletId: 8, CategoryId: -1}, " WHERE t.wallet_id = $1", []any{8}, "LIMIT $2 OFFSET $3"},
		{"category only", FindTransactionOptions{WalletId: -1, CategoryId: 3}, " WHERE t.category_id = $1", []any{3}, "LIMIT $2 OFFSET $3"},
		{"wallet and category", FindTransactionOptions{WalletId: 8, CategoryId: 3}, " WHERE t.wallet_id = $1 AND t.category_id = $2", []any{8, 3}, "LIMIT $3 OFFSET $4"},
		{"all", FindTransactionOptions{Month: "12", Year: "2026", WalletId: 8, CategoryId: 3}, " WHERE to_char(t.transaction_at, 'MM') = $1 AND to_char(t.transaction_at, 'YYYY') = $2 AND t.wallet_id = $3 AND t.category_id = $4", []any{"12", "2026", 8, 3}, "LIMIT $5 OFFSET $6"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			rowsSQL, countSQL, rowsArgs, countArgs := transactionFindQueries(10, 10, tt.options)
			if !strings.HasSuffix(countSQL, "ON c.id = t.category_id"+tt.where) ||
				!strings.HasSuffix(rowsSQL, "ON c.id = t.category_id"+tt.where+" ORDER BY t.transaction_at DESC, t.id DESC "+tt.limit) {
				t.Errorf("queries have different filters or invalid pagination: %q; %q", rowsSQL, countSQL)
			}
			wantRowsArgs := append(append([]any(nil), tt.args...), 10, 10)
			if !reflect.DeepEqual(tt.args, countArgs) || !reflect.DeepEqual(wantRowsArgs, rowsArgs) {
				t.Errorf("query arguments differ: %v; %v", rowsArgs, countArgs)
			}
		})
	}
}
