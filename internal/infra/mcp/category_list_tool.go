package mcp

import (
	"errors"

	"gitlab.com/marcosvto/sys-fin-api/internal/usecase"
	"gitlab.com/marcosvto/sys-fin-api/pkg/errorable"
)

type CategoryListTool struct {
	FindCategoriesUseCase usecase.IFindCategories
	AuthToken             string
}

func NewCategoryListTool(findCategoriesUC usecase.IFindCategories, authToken string) *CategoryListTool {
	return &CategoryListTool{
		FindCategoriesUseCase: findCategoriesUC,
		AuthToken:             authToken,
	}
}

func (tool *CategoryListTool) Execute(input ListCategoryInput) ListCategoryResponse {
	if err := tool.validateAuth(input.AuthToken); err != nil {
		return ListCategoryResponse{Errors: []ErrorOutput{toErrorOutput(err)}}
	}

	output, err := tool.FindCategoriesUseCase.Execute()
	if err != nil {
		return ListCategoryResponse{Errors: []ErrorOutput{toErrorOutput(err)}}
	}

	return ListCategoryResponse{Data: output}
}

func (tool *CategoryListTool) validateAuth(authToken string) error {
	if tool.AuthToken == "" {
		return nil
	}

	if authToken != tool.AuthToken {
		return errors.New(errorable.UNAUTHORIZED)
	}

	return nil
}
