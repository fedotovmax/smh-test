package main

import (
	"fmt"

	"github.com/fedotovmax/smh-test/internal/app"
	"github.com/fedotovmax/smh-test/internal/config"
	"github.com/fedotovmax/smh-test/internal/flags"
)

const defaultConfigPath = ".env"

func main() {
	appDeps, err := loadDeps()

	if err != nil {
		fmt.Printf("Error loading dependencies: %v\n", err)
		fmt.Println("Exit application...")
		return
	}

	app := app.NewApp(appDeps.Config, appDeps.Flags)

	err = app.Run()

	if err != nil {
		fmt.Printf("Error running application: %v\n", err)
		fmt.Println("Exit application...")
		return
	}
}

type deps struct {
	Flags  *flags.Flags
	Config *config.Config
}

func loadDeps() (deps, error) {

	flags, err := flags.Load(defaultConfigPath)

	if err != nil {
		return deps{}, fmt.Errorf("failed to load flags: %w", err)
	}

	cfg, err := config.New(flags.ConfigPath)

	if err != nil {
		return deps{}, fmt.Errorf("failed to load config: %w", err)
	}

	return deps{
		Flags:  flags,
		Config: cfg,
	}, nil

}
