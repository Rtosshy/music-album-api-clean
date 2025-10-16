package action

import (
	"time"

	"music-album-api-clean/entity"
	"music-album-api-clean/pkg/logger"
	"music-album-api-clean/usecase"
)

var AlbumName string

type AlbumAction struct {
	albumUseCase usecase.AlbumUseCase
}

func NewAlbumAction(albumUseCase usecase.AlbumUseCase) *AlbumAction {
	return &AlbumAction{
		albumUseCase: albumUseCase,
	}
}

func (a *AlbumAction) CreateAlbum(title, categoryName string) (*entity.Album, error) {
	category, err := entity.NewCategory(categoryName)
	if err != nil {
		return nil, err
	}
	album := &entity.Album{
		Title:       title,
		ReleaseDate: time.Now(),
		Category:    *category,
	}

	createdAlbum, err := a.albumUseCase.Create(album)
	if err != nil {
		logger.Error(err.Error())
		return nil, err
	}

	return createdAlbum, nil
}
