package usecase

import (
	"music-album-api-clean/adapter/gateway"
	"music-album-api-clean/entity"
)

type CategoryUseCase interface {
	GetOrCreate(category *entity.Category) (*entity.Category, error)
}

type categoryUseCase struct {
	categoryRepository gateway.CategoryRepository
}

func NewCategoryUseCase(categoryRepository gateway.CategoryRepository) *categoryUseCase {
	return &categoryUseCase{categoryRepository: categoryRepository}
}

func (c *categoryUseCase) GetOrCreate(category *entity.Category) (*entity.Category, error) {
	return c.categoryRepository.GetOrCreateCategory(category)
}
