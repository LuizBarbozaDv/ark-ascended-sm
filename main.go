package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend
var assets embed.FS

// instanceID impede duas cópias abertas (o autoteste usa outro, para rodar junto).
var instanceID = "ark-ascended-sm-6c1f0e2a"

func main() {
	afterSelfUpdate()
	// Pasta de dados: %APPDATA%\ArkAscendedSM, ou a da variável ARKSM_DATA.
	// (Variável de ambiente em vez de flag: o modo dev do Wails usa os argumentos.)
	dataDir := os.Getenv("ARKSM_DATA")
	if dataDir == "" {
		base, err := os.UserConfigDir()
		if err != nil {
			log.Fatal(err)
		}
		dataDir = filepath.Join(base, "ArkAscendedSM")
		// Herda os dados do nome antigo do projeto (ArkPanel), se existirem.
		old := filepath.Join(base, "ArkPanel")
		if _, err := os.Stat(dataDir); os.IsNotExist(err) {
			if _, err := os.Stat(old); err == nil {
				_ = os.Rename(old, dataDir)
			}
		}
	}
	store, err := OpenStore(dataDir)
	if err != nil {
		log.Fatal(err)
	}
	if os.Getenv("ARKSM_DATA") == "" {
		store.importVirtualized() // dados gravados quando o painel foi aberto de dentro de outro app
	}
	defer store.Close()
	app := NewApp(store)

	err = wails.Run(&options.App{
		Title:            "Ark Ascended SM",
		Width:            1280,
		Height:           820,
		MinWidth:         900,
		MinHeight:        600,
		BackgroundColour: &options.RGBA{R: 15, G: 18, B: 20, A: 255},
		AssetServer:      &assetserver.Options{Assets: assets},
		OnStartup:        app.startup,
		OnDomReady:       app.domReady,
		OnBeforeClose:    app.beforeClose,
		Bind:             []interface{}{app},
		// Uma instância só: duas cópias do painel brigariam pelos mesmos servidores.
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: instanceID,
			OnSecondInstanceLaunch: func(options.SecondInstanceData) {
				app.focus()
			},
		},
		Windows: &windows.Options{Theme: windows.Dark},
	})
	if err != nil {
		log.Fatal(err)
	}
}
