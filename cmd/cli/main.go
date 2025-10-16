package main

import (
	"os"
	"sort"

	"github.com/urfave/cli/v2"

	"music-album-api-clean/adapter/controller/cli/action"
	"music-album-api-clean/adapter/controller/cli/command"
	"music-album-api-clean/adapter/gateway"
	"music-album-api-clean/infrastructure/database"
	"music-album-api-clean/pkg/logger"
	"music-album-api-clean/usecase"
)

func main() {
	db, err := database.NewDatabaseSQLFactory(database.InstanceMySQL)
	if err != nil {
		logger.Fatal(err.Error())
	}

	albumRepository := gateway.NewAlbumRepository(db)
	albumUseCase := usecase.NewAlbumUseCase(albumRepository)
	albumAction := action.NewAlbumAction(albumUseCase)

	categoryRepository := gateway.NewCategoryRepository(db)
	categoryUseCase := usecase.NewCategoryUseCase(categoryRepository)
	categoryAction := action.NewCategoryAction(categoryUseCase)

	app := &cli.App{}
	command.SetAlbumCommand(app, albumAction)
	command.SetCategoryCommand(app, categoryAction)
	sort.Sort(cli.CommandsByName(app.Commands))
	sort.Sort(cli.FlagsByName(app.Flags))
	err = app.Run(os.Args)
	if err != nil {
		logger.Fatal(err.Error())
	}
}
