package app

import (
	"context"
	"fmt"
	"time"

	"github.com/fedotovmax/smh-test/internal/clients/ai/gemini"
	"github.com/fedotovmax/smh-test/internal/config"
	"github.com/fedotovmax/smh-test/internal/flags"
	"github.com/fedotovmax/smh-test/internal/handlers/commands"
)

type App struct {
	config *config.Config
	flags  *flags.Flags
}

func NewApp(config *config.Config, flags *flags.Flags) *App {
	return &App{
		config: config,
		flags:  flags,
	}
}

func (a *App) Run() error {

	geminiConnectCtx, cancelGeminiConnect := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelGeminiConnect()

	geminiClient, err := gemini.New(geminiConnectCtx, a.config.AiAPIKey)

	if err != nil {
		return err
	}

	purchaseReportCommand := commands.NewPurchaseReportCommand(geminiClient, a.flags.PurchasesPath, a.flags.FileName)

	savedPath, err := purchaseReportCommand.Execute(a.flags.InputPath)

	if err != nil {
		return err
	}

	fmt.Println("Report saved at:", savedPath)

	return nil
}
