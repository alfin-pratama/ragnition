package llm

import (
	"context"
	"log"

	"google.golang.org/genai"
)

type Gemini struct {
	client *genai.Client
	model  string
}

func NewGemini(apiKey string) *Gemini {
	client, err := genai.NewClient(context.Background(), &genai.ClientConfig{
		Project:  "tama-7007",
		Location: "us-central1",
		Backend:  genai.BackendVertexAI})
	if err != nil {
		log.Fatal(err.Error())
	}

	return &Gemini{
		client: client,
		model:  "gemini-2.5-flash",
	}
}

func (g *Gemini) Generate(ctx context.Context, prompt string) (string, error) {
	content := genai.Text(prompt)
	// res := g.client.Models.All(ctx)
	// for m, _ := range res {
	// 	log.Printf("Model: %s, Type: %s\n", m.Name)
	// }
	resp, err := g.client.Models.GenerateContent(ctx, g.model, content, nil)

	if err != nil {
		return "", err
	}

	return resp.Candidates[0].Content.Parts[0].Text, nil
}
