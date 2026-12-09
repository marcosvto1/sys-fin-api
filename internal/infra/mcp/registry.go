package mcp

type Registry struct {
	TransactionCreate CreateTransactionTool
}

func NewRegistry(transactionCreate CreateTransactionTool) *Registry {
	return &Registry{
		TransactionCreate: transactionCreate,
	}
}

func (r *Registry) Count() int {
	count := 0
	if r != nil && r.TransactionCreate != nil {
		count++
	}
	return count
}
