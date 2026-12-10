package mcp

type Registry struct {
	TransactionCreate CreateTransactionTool
	TransactionList   ListTransactionTool
	WalletList        ListWalletTool
	CategoryList      ListCategoryTool
}

func NewRegistry(
	transactionCreate CreateTransactionTool,
	transactionList ListTransactionTool,
	walletList ListWalletTool,
	categoryList ListCategoryTool,
) *Registry {
	return &Registry{
		TransactionCreate: transactionCreate,
		TransactionList:   transactionList,
		WalletList:        walletList,
		CategoryList:      categoryList,
	}
}

func (r *Registry) Count() int {
	count := 0
	if r != nil && r.TransactionCreate != nil {
		count++
	}
	if r != nil && r.TransactionList != nil {
		count++
	}
	if r != nil && r.WalletList != nil {
		count++
	}
	if r != nil && r.CategoryList != nil {
		count++
	}
	return count
}
