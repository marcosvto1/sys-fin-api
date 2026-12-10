package mcp

import (
	"errors"

	"gitlab.com/marcosvto/sys-fin-api/internal/usecase"
	"gitlab.com/marcosvto/sys-fin-api/pkg/errorable"
)

type WalletListTool struct {
	FindWalletsUseCase usecase.IFindWallets
	AuthToken          string
}

func NewWalletListTool(findWalletsUC usecase.IFindWallets, authToken string) *WalletListTool {
	return &WalletListTool{
		FindWalletsUseCase: findWalletsUC,
		AuthToken:          authToken,
	}
}

func (tool *WalletListTool) Execute(input ListWalletInput) ListWalletResponse {
	if err := tool.validateAuth(input.AuthToken); err != nil {
		return ListWalletResponse{Errors: []ErrorOutput{toErrorOutput(err)}}
	}

	output, err := tool.FindWalletsUseCase.Execute()
	if err != nil {
		return ListWalletResponse{Errors: []ErrorOutput{toErrorOutput(err)}}
	}

	return ListWalletResponse{Data: output}
}

func (tool *WalletListTool) validateAuth(authToken string) error {
	if tool.AuthToken == "" {
		return nil
	}

	if authToken != tool.AuthToken {
		return errors.New(errorable.UNAUTHORIZED)
	}

	return nil
}
