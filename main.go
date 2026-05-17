package main

import (
	"embed"
	"log"

	"github.com/dataagent/desktop/internal/app"
	"github.com/dataagent/desktop/internal/service/connection"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// Create services
	connectionService := connection.NewService()

	// Create application instance with injected services
	appInstance := app.NewAppWithServices(connectionService)

	// Create the Wails application
	desktopApp := application.New(application.Options{
		Name:        "DataAgent Desktop",
		Description: "Natural Language Database Query Desktop Application",
		Services: []application.Service{
			application.NewService(appInstance),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	// Create the main window
	desktopApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "DataAgent Desktop",
		Width:            1400,
		Height:           900,
		MinWidth:         1024,
		MinHeight:        768,
		BackgroundColour: application.NewRGB(243, 244, 246),
		Mac: application.MacWindow{
			TitleBar: application.MacTitleBarHiddenInset,
		},
		URL: "/",
	})

	// Run the application
	if err := desktopApp.Run(); err != nil {
		log.Fatal(err)
	}
}
