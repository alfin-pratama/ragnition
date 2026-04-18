package embedding

import (
	"context"
	"log"

	"google.golang.org/genai"
)

type Embedder struct {
	client *genai.Client
	model  string
}

func New() *Embedder {
	client, err := genai.NewClient(context.Background(), &genai.ClientConfig{
		Project:  "tama-7007",
		Location: "us-central1",
		Backend:  genai.BackendVertexAI,
	})
	if err != nil {
		log.Fatal("failed to init gemini client:", err.Error())
	}

	return &Embedder{
		client: client,
		model:  "text-embedding-005",
	}
}

func (e *Embedder) Embed(ctx context.Context, input string) ([]float32, error) {
	contents := genai.Text(input)
	resp, err := e.client.Models.EmbedContent(ctx, e.model, contents, nil)
	if err != nil {
		return nil, err
	}

	if len(resp.Embeddings) == 0 || resp.Embeddings[0] == nil {
		return nil, err
	}

	return resp.Embeddings[0].Values, nil
}
