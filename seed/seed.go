package seed

import (
	"context"
	"log"
	"ragpilot/pkg/embedding"
	"ragpilot/repository/knowledge"
)

func Seed(ctx context.Context, embedding *embedding.Embedder, repo knowledge.KnowledgeRepositoryInt) {
	data := []string{
		"To reset password, go to settings and click 'Forgot Password'.",
		"You can change your email in account settings.",
		"To top up balance, go to wallet and select top up.",
	}

	for _, text := range data {
		vec, err := embedding.Embed(ctx, text)
		if err != nil {
			log.Fatal(err)
		}

		err = repo.Insert(ctx, "seed", text, vec, "", []string{})
		if err != nil {
			log.Fatal(err)
		}
	}
}
