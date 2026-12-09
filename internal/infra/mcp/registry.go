package mcp

type Registry struct {
	TransactionCreate CreateTransactionTool
	TransactionList   ListTransactionTool
}

func NewRegistry(transactionCreate CreateTransactionTool, transactionList ListTransactionTool) *Registry {
	return &Registry{
		TransactionCreate: transactionCreate,
		TransactionList:   transactionList,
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
	return count
}
