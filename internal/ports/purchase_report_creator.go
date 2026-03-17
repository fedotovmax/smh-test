package ports

import (
	"context"

	"github.com/fedotovmax/smh-test/internal/models"
)

type PurchaseReportCreator interface {
	CreatePurchaseReport(ctx context.Context, input string) (models.PurchaseReport, error)
}
