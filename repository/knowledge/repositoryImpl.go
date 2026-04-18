package knowledge

import (
	"context"
	"fmt"
	"ragpilot/helper"
	"ragpilot/model/database"
)

func (r *KnowledgeRepository) Insert(ctx context.Context, source string, content string, embedding []float32, language string, tags []string) (err error) {

	vecStr := helper.ToPgVector(embedding)
	_, err = r.Pgx.Exec(ctx,
		"INSERT INTO knowledge_chunks (source, content, embedding, language, tags) VALUES ($1, $2, $3, $4, $5)",
		source, content, vecStr, language, tags,
	)
	return
}

func (r *KnowledgeRepository) Search(ctx context.Context, embedding []float32) (results []Knowledge, err error) {
	vecStr := helper.ToPgVector(embedding)
	rows, err := r.Pgx.Query(ctx,
		`SELECT id, source, content, embedding <-> $1 AS distance, language, tags
         FROM knowledge_chunks
         ORDER BY distance
         LIMIT 3`,
		vecStr,
	)
	if err != nil {
		fmt.Println(err.Error())
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var k Knowledge
		if err := rows.Scan(&k.ID, &k.Source, &k.Content, &k.Distance, &k.Language, &k.Tags); err != nil {
			return nil, err
		}
		if k.Distance < 0.5 { // Adjust threshold as needed
			results = append(results, k)
		} else {
			fmt.Printf("Skipping result with distance %.4f\n", k.Distance)
		}
	}

	return results, nil
}

func (r *KnowledgeRepository) GetClient(username string) (client database.Client, err error) {
	query := `
		SELECT id, username, name, password_hash
		FROM clients
		WHERE username = $1
		LIMIT 1
	`

	if err = r.Pgx.QueryRow(r.session.Ctx, query, username).Scan(
		&client.Id,
		&client.Username,
		&client.Name,
		&client.PasswordHash,
	); err != nil {
		return
	}

	return
}
func (r *KnowledgeRepository) DeleteAll(ctx context.Context) error {
	_, err := r.Pgx.Exec(ctx, "DELETE FROM knowledge_chunks")
	return err
}
