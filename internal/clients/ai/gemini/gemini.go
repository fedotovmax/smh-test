package gemini

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/fedotovmax/smh-test/internal/http"
	"github.com/fedotovmax/smh-test/internal/models"
	"google.golang.org/genai"
)

type Client struct {
	apikey string
	conn   *genai.Client
}

func New(ctx context.Context, apikey string) (*Client, error) {

	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apikey,
		Backend: genai.BackendGeminiAPI,
	})

	if err != nil {
		return nil, fmt.Errorf("failed to create Gemini client: %w", err)
	}

	return &Client{apikey: apikey, conn: client}, nil
}

func (c *Client) CreatePurchaseReport(ctx context.Context, input string) (models.PurchaseReport, error) {
	parts := []*genai.Part{
		genai.NewPartFromText(`Ты финансовый ассистент. Преобразуй текст в JSON.
          Пример формата:
          {
            "stores": [
              {
                "store_name": "название",
                "items": [{"name": "товар", "quantity": 1, "price": 100, "total": 100}],
                "store_total": 100
              }
            ],
            "grand_total": 100
          }
          Выдавай ТОЛЬКО чистый JSON. Если данных не хватает для восприятия информации корректо, верни строку unknown.`),
	}

	result, err := c.conn.Models.GenerateContent(
		ctx,
		gemini31FlashLitePreview,
		genai.Text(input),
		&genai.GenerateContentConfig{
			ResponseMIMEType: http.ContentTypeJSON,
			SystemInstruction: &genai.Content{
				Parts: parts,
			},
		},
	)
	if err != nil {
		return models.PurchaseReport{}, fmt.Errorf("failed to create purchase report: %w", err)
	}

	var report models.PurchaseReport

	if err := json.Unmarshal([]byte(result.Text()), &report); err != nil {
		return models.PurchaseReport{}, fmt.Errorf("failed to unmarshal purchase report: %w", err)
	}

	return report, nil
}
