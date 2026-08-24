package llm

import (
	"context"
	"fmt"
	"net/http"

	"github.com/sashabaranov/go-openai"
)

// OpenRouterClient maneja la comunicación con cualquier modelo en OpenRouter
type OpenRouterClient struct {
	client *openai.Client
	model  string
}

// CustomTransport añade los headers requeridos por OpenRouter a cada petición HTTP
type OpenRouterTransport struct {
	Transport http.RoundTripper
	SiteURL   string
	SiteName  string
}

func (t *OpenRouterTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if t.SiteURL != "" {
		req.Header.Set("HTTP-Referer", t.SiteURL)
	}
	if t.SiteName != "" {
		req.Header.Set("X-Title", t.SiteName)
	}
	return t.Transport.RoundTrip(req)
}

// NewOpenRouterClient crea una instancia configurada para OpenRouter
// Si model está vacío, usa por defecto un modelo 100% gratuito
func NewOpenRouterClient(apiKey string, model string) *OpenRouterClient {
	if model == "" {
		model = "google/gemini-2.5-flash"
	}

	config := openai.DefaultConfig(apiKey)
	// Base URL oficial de OpenRouter
	config.BaseURL = "https://openrouter.ai/api/v1"

	// Configurar transporte HTTP para los encabezados opcionales de OpenRouter
	config.HTTPClient = &http.Client{
		Transport: &OpenRouterTransport{
			Transport: http.DefaultTransport,
			SiteURL:   "http://localhost:3000", // Tu app URL
			SiteName:  "Lingo App",            // Nombre de tu proyecto
		},
	}

	return &OpenRouterClient{
		client: openai.NewClientWithConfig(config),
		model:  model,
	}
}

// Complete envía un prompt simple y retorna el texto de respuesta
func (c *OpenRouterClient) Complete(ctx context.Context, prompt string) (string, error) {
	req := openai.ChatCompletionRequest{
		Model: c.model,
		Messages: []openai.ChatCompletionMessage{
			{
				Role:    openai.ChatMessageRoleUser,
				Content: prompt,
			},
		},
		Temperature: 0.7,
		// Sin este límite OpenRouter reserva el contexto completo y rechaza
		// la petición con 402 si el saldo no lo cubre.
		MaxTokens: 2048,
	}

	resp, err := c.client.CreateChatCompletion(ctx, req)
	if err != nil {
		return "", fmt.Errorf("error llamando a OpenRouter: %w", err)
	}

	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("openrouter no devolvió ninguna respuesta")
	}

	return resp.Choices[0].Message.Content, nil
}