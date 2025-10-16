package gateway

import (
	"music-album-api-clean/entity"

	"gorm.io/gorm"
)

type CategoryRepository interface {
	GetOrCreateCategory(category *entity.Category) (*entity.Category, error)
}

type categoryRepository struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) CategoryRepository {
	return &categoryRepository{db: db}
}

func (c *categoryRepository) GetOrCreateCategory(category *entity.Category) (*entity.Category, error) {
	var getOrCreatedCategory entity.Category
	tx := c.db.FirstOrCreate(&getOrCreatedCategory, category)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return &getOrCreatedCategory, nil
}
