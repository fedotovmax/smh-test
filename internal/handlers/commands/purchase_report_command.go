package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"strings"
	"time"

	"github.com/fedotovmax/smh-test/internal/http"
	"github.com/fedotovmax/smh-test/internal/models"
	"github.com/fedotovmax/smh-test/internal/ports"
)

type PurchaseReportCommand struct {
	purchaseReportCreator ports.PurchaseReportCreator
	savePath              string
	reportName            string
}

func NewPurchaseReportCommand(purchaseReportCreator ports.PurchaseReportCreator, savePath, reportName string) *PurchaseReportCommand {
	return &PurchaseReportCommand{
		purchaseReportCreator: purchaseReportCreator,
		savePath:              savePath,
		reportName:            reportName,
	}
}

func (c *PurchaseReportCommand) Execute(inputPath string) (string, error) {

	data, err := c.readInputFile(inputPath)

	if err != nil {
		return "", err
	}

	reportCtx, cancelReportCtx := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelReportCtx()

	report, err := c.purchaseReportCreator.CreatePurchaseReport(reportCtx, data)

	if err != nil {
		return "", err
	}

	savedPath, err := c.saveReportInJsonFormat(report)

	if err != nil {
		return "", err
	}

	return savedPath, nil
}

func (c *PurchaseReportCommand) readInputFile(inputPath string) (string, error) {

	bytes, err := os.ReadFile(inputPath)
	if err != nil {
		return "", fmt.Errorf("failed to read input file: %w", err)
	}

	if len(bytes) == 0 {
		return "", nil
	}

	mimeType := http.GetContentType(bytes)

	isText := strings.HasPrefix(mimeType, http.ContentTypeTextLike)

	if !isText {
		return "", fmt.Errorf("file type should be text: %s", mimeType)
	}

	return string(bytes), nil
}

func (c *PurchaseReportCommand) saveReportInJsonFormat(report models.PurchaseReport) (string, error) {

	savePath := path.Join(c.savePath, c.reportName) + ".json"

	bytes, err := json.Marshal(report)

	if err != nil {
		return "", fmt.Errorf("failed to marshal report to json: %w", err)
	}

	err = os.WriteFile(savePath, bytes, 0644)

	if err != nil {
		return "", fmt.Errorf("failed to write report to file: %w", err)
	}

	return savePath, nil
}
