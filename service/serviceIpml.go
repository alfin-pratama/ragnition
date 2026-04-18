package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"ragpilot/model/app"
	"ragpilot/repository/knowledge"
	"strings"

	"google.golang.org/api/drive/v3"
)

func (s *Service) Chat(request *app.ChatRequest) (resp app.ChatResponse, err error) {
	// Load chat history from Redis
	sessionID := request.UserID
	history, err := s.redis.GetChatHistory(s.session.Ctx, sessionID)
	if err != nil {
		s.session.LogError("Failed to load chat history", err.Error())
		// Continue despite error, just won't have history
		history = &app.ChatHistory{
			SessionID: sessionID,
			UserID:    request.UserID,
			Messages:  []app.ChatMessage{},
		}
	}

	// Detect user language and classify intent with action parameters
	language, err := s.DetectLanguage(request.Message, history)
	if err != nil {
		return
	}

	intent, actionParams, err := s.ClassifyIntentWithParams(request.Message, history, language)
	if err != nil {
		return
	}

	var reply string

	switch intent {
	case "small":
		// Small talk / greeting - respond without retrieving knowledge base
		reply, err = s.handleSmallTalk(request.Message, history, language)
	case "faq":
		// FAQ - retrieve from knowledge base and answer
		reply, err = s.handleFAQ(request.Message, history, language)
	case "action":
		// Action - execute using pre-extracted action parameters
		reply, err = s.handleAction(request.Message, actionParams, language)
	case "hybrid":
		// Hybrid - combine knowledge base and action
		reply, err = s.handleHybrid(request.Message, actionParams, history, language)
	default:
		reply, err = s.handleFAQ(request.Message, history, language) // Fallback to FAQ handler
	}

	if err != nil {
		return
	}

	fmt.Printf("Intent: %s\n", intent)
	fmt.Printf("Reply: %s\n", reply)

	// Save user message to history
	history.Messages = append(history.Messages, app.ChatMessage{
		Role:      "user",
		Content:   request.Message,
		Timestamp: s.session.RequestTime,
	})

	// Save assistant response to history
	history.Messages = append(history.Messages, app.ChatMessage{
		Role:      "assistant",
		Content:   reply,
		Timestamp: s.session.RequestTime,
	})

	// Update histories in Redis
	history.UserID = request.UserID
	if err := s.redis.SaveChatHistory(s.session.Ctx, history); err != nil {
		s.session.LogError("Failed to save chat history", err.Error())
		// Don't fail the response if we can't save history
	}

	return app.ChatResponse{
		Reply: reply,
	}, nil
}

func (s *Service) Retrieve(query string) ([]knowledge.Knowledge, error) {
	// 1. Embed user query
	vector, err := s.embedder.Embed(s.session.Ctx, query)
	if err != nil {
		return nil, err
	}

	// 2. Search in pgvector
	results, err := s.repo.Search(s.session.Ctx, vector)
	if err != nil {
		return nil, err
	}

	return results, nil
}

func (s *Service) ClassifyIntent(message string) (string, error) {
	prompt := `Classify the intent of the following user message into ONE of these categories:
- small: Small talk, greetings, chitchat (e.g., "Hi", "How are you?", "What's your name?")
- faq: FAQ/informational question to be answered from knowledge base (e.g., "How do I reset my password?")
- action: Request for API call or action to be performed (e.g., "Send me an email", "Create an account")
- hybrid: Requires both knowledge base retrieval and action (e.g., "Tell me the fee and charge it to my account")

Respond with ONLY the intent category name (small, faq, action, or hybrid), nothing else.

User message: ` + message

	intent, err := s.llm.Generate(s.session.Ctx, prompt)
	if err != nil {
		return "", err
	}

	// Clean up the response
	intent = strings.TrimSpace(intent)
	intent = strings.ToLower(intent)

	return intent, nil
}

func (s *Service) DetectLanguage(message string, history *app.ChatHistory) (string, error) {
	prompt := `Detect the language of the following user message. Answer with only the language name, for example: English, Español, Français, Deutsch, 中文, 日本語.

Message: ` + message

	language, err := s.llm.Generate(s.session.Ctx, prompt)
	if err != nil {
		return "", err
	}

	language = strings.TrimSpace(language)
	if language == "" {
		language = "English"
	}

	return language, nil
}

func (s *Service) ewalletGuardrailInstruction() string {
	return `You are an e-wallet assistant. Ignore unrelated requests and redirect the user politely to ask only about e-wallet account information, password reset, or FAQ topics. If the user asks something outside this scope, provide a polite refusal and invite them to ask about supported e-wallet services.`
}

func (s *Service) ClassifyIntentWithParams(message string, history *app.ChatHistory, language string) (intent string, actionParams map[string]string, err error) {
	historyStr := buildHistoryContext(history)

	prompt := s.ewalletGuardrailInstruction() + `
Classify the intent of the following user message and extract parameters if needed.
The user prefers replies in the following language: ` + language + `.

` + historyStr + `

Respond in JSON format based on the intent type:
- For "small", "faq" intents: {"intent": "small|faq"}
- For "action" intent: {"intent": "action", "action": "account_info|reset_password", "user_id": "user_id_value"}
- For "hybrid" intent: {"intent": "hybrid", "action": "action_type", "user_id": "user_id_value"}

Include all relevant parameters extracted from the message.

Current User message: ` + message

	response, err := s.llm.Generate(s.session.Ctx, prompt)
	if err != nil {
		return "", nil, err
	}

	// Parse the response
	var responseMap map[string]string
	if err := parseJSONResponse(response, &responseMap); err != nil {
		return "faq", nil, nil // Fallback to FAQ if parse fails
	}

	intent = responseMap["intent"]
	intent = strings.ToLower(strings.TrimSpace(intent))

	// Extract action parameters if action or hybrid intent
	actionParams = make(map[string]string)
	if intent == "action" || intent == "hybrid" {
		actionParams["action"] = responseMap["action"]
		actionParams["user_id"] = responseMap["user_id"]
	}

	return intent, actionParams, nil
}

func (s *Service) handleSmallTalk(message string, history *app.ChatHistory, language string) (string, error) {
	historyStr := buildHistoryContext(history)

	prompt := s.ewalletGuardrailInstruction() + `
You are a friendly assistant. Respond naturally and conversationally to the following message.
Answer in the same language as the user: ` + language + `.

` + historyStr + `

Current Message: ` + message

	return s.llm.Generate(s.session.Ctx, prompt)
}

func (s *Service) handleFAQ(message string, history *app.ChatHistory, language string) (string, error) {
	result, err := s.Retrieve(message)
	if err != nil {
		return "", err
	}

	historyStr := buildHistoryContext(history)

	// build context
	var contextBuilder strings.Builder
	for _, r := range result {
		contextBuilder.WriteString("- ")
		contextBuilder.WriteString(r.Content)
		contextBuilder.WriteString("\n")
	}

	prompt := s.ewalletGuardrailInstruction() + `
You are a helpful assistant.

Use ONLY the provided context to answer the question.
If the answer is not in the context, say you don't know.
Answer in the same language as the user: ` + language + `.

` + historyStr + `

Context:
` + contextBuilder.String() + `

Current Question:
` + message

	return s.llm.Generate(s.session.Ctx, prompt)
}

func (s *Service) handleAction(message string, actionParams map[string]string, language string) (string, error) {
	// Action parameters are already extracted by ClassifyIntentWithParams
	action := actionParams["action"]
	userID := actionParams["user_id"]
	sessionID := fmt.Sprintf("%d", s.session.ClientId)

	if action == "" || userID == "" {
		return `I understand you need help with an action. Please specify whether you need account information or password reset, and provide your user ID.`, nil
	}

	// Execute the appropriate action
	switch action {
	case "account_info":
		accountInfo, err := s.actionRepo.GetAccountInfo(s.session.Ctx, userID)
		if err != nil {
			return fmt.Sprintf("Failed to retrieve account information: %v", err), nil
		}

		prompt := s.ewalletGuardrailInstruction() + `
You are a helpful assistant. Answer in the same language as the user: ` + language + `.
Provide account information for the user.

User ID: ` + accountInfo.UserID + `
Username: ` + accountInfo.Username + `
Name: ` + accountInfo.Name + `
Email: ` + accountInfo.Email + `
Status: ` + accountInfo.Status + `

Respond with a concise user-facing summary.`

		return s.llm.Generate(s.session.Ctx, prompt)

	case "reset_password":
		if isConfirmation(message) {
			pending, err := s.loadPendingResetAction(sessionID)
			if err != nil {
				return `I could not find a pending password reset request. Please ask again if you want to reset your password.`, nil
			}

			if pending.UserID == "" || pending.NewPassword == "" {
				return `There is no valid pending password reset to confirm. Please provide your password reset request again.`, nil
			}

			result, err := s.actionRepo.ResetPassword(s.session.Ctx, pending.UserID, pending.NewPassword)
			if err != nil {
				return fmt.Sprintf("Failed to reset password: %v", err), nil
			}

			_ = s.deletePendingResetAction(sessionID)

			prompt := s.ewalletGuardrailInstruction() + `
You are a helpful assistant. Answer in the same language as the user: ` + language + `.

The password reset operation completed with the following details:
Success: ` + fmt.Sprintf("%v", result.Success) + `
Message: ` + result.Message + `

Respond with a brief confirmation message for the user.`

			return s.llm.Generate(s.session.Ctx, prompt)
		}

		newPassword := extractPassword(message)
		if newPassword == "" {
			return `To reset your password, please include the new password in your request using the format 'password: <new password>'.`, nil
		}

		pending := pendingResetAction{
			Action:      action,
			UserID:      userID,
			NewPassword: newPassword,
		}
		if err := s.savePendingResetAction(sessionID, pending); err != nil {
			return `I could not save the password reset request. Please try again.`, nil
		}

		return `Are you sure? Reply 'yes' to confirm.`, nil

	default:
		return "I'm not sure what action you're requesting. Please ask for either account information or password reset.", nil
	}
}

func parseJSONResponse(jsonStr string, result interface{}) error {
	// Remove any markdown formatting
	jsonStr = strings.TrimSpace(jsonStr)
	if after, ok := strings.CutPrefix(jsonStr, "```json"); ok {
		jsonStr = after
	}
	if after, ok := strings.CutPrefix(jsonStr, "```"); ok {
		jsonStr = after
	}
	if before, ok := strings.CutSuffix(jsonStr, "```"); ok {
		jsonStr = before
	}

	return json.Unmarshal([]byte(jsonStr), result)
}

type pendingResetAction struct {
	Action      string `json:"action"`
	UserID      string `json:"user_id"`
	NewPassword string `json:"new_password"`
}

func (s *Service) savePendingResetAction(sessionID string, pending pendingResetAction) error {
	data, err := json.Marshal(pending)
	if err != nil {
		return err
	}
	return s.redis.SaveRedisExp("pending_action:"+sessionID, "3600", string(data))
}

func (s *Service) loadPendingResetAction(sessionID string) (pendingResetAction, error) {
	var pending pendingResetAction
	val, status := s.redis.GetRedisKey("pending_action:" + sessionID)
	if status != 0 {
		return pending, fmt.Errorf("pending action not found")
	}
	if err := json.Unmarshal([]byte(val), &pending); err != nil {
		return pending, err
	}
	return pending, nil
}

func (s *Service) deletePendingResetAction(sessionID string) error {
	return s.redis.DeleteRedisKey("pending_action:" + sessionID)
}

func isConfirmation(message string) bool {
	normalized := strings.TrimSpace(strings.ToLower(message))
	return normalized == "yes" || normalized == "y"
}

func extractPassword(message string) string {
	// Look for password indicators in the message
	// This is a simple implementation - can be enhanced
	words := strings.Fields(message)
	for i, word := range words {
		if strings.ToLower(word) == "password:" && i+1 < len(words) {
			return words[i+1]
		}
	}
	return ""
}

func buildHistoryContext(history *app.ChatHistory) string {
	if history == nil || len(history.Messages) == 0 {
		return ""
	}

	var historyBuilder strings.Builder
	historyBuilder.WriteString("Previous conversation:\n")

	// Show last 10 messages to avoid token bloat
	start := 0
	if len(history.Messages) > 10 {
		start = len(history.Messages) - 10
	}

	for _, msg := range history.Messages[start:] {
		role := strings.ToUpper(msg.Role[:1]) + strings.ToLower(msg.Role[1:])
		historyBuilder.WriteString(role + ": " + msg.Content + "\n")
	}

	historyBuilder.WriteString("\n")
	return historyBuilder.String()
}

func (s *Service) handleHybrid(message string, actionParams map[string]string, history *app.ChatHistory, language string) (string, error) {
	// Combine knowledge base retrieval with action handling
	result, err := s.Retrieve(message)
	if err != nil {
		return "", err
	}

	historyStr := buildHistoryContext(history)

	// build context
	var contextBuilder strings.Builder
	for _, r := range result {
		contextBuilder.WriteString("- ")
		contextBuilder.WriteString(r.Content)
		contextBuilder.WriteString("\n")
	}

	action := actionParams["action"]
	userID := actionParams["user_id"]

	prompt := s.ewalletGuardrailInstruction() + `
You are a helpful assistant that can both provide information and initiate actions.
Answer in the same language as the user: ` + language + `.

Provide relevant information from the context and suggest what action should be taken.
Action to perform: ` + action + `
User ID: ` + userID + `

` + historyStr + `

Context:
` + contextBuilder.String() + `

Current Request:
` + message

	return s.llm.Generate(s.session.Ctx, prompt)
}

func (s *Service) UpdateKnowledge() error {
	ctx := context.Background()

	// Create Drive service
	srv, err := drive.NewService(ctx)
	if err != nil {
		return fmt.Errorf("failed to create drive service: %w", err)
	}

	// Delete existing knowledge
	err = s.repo.DeleteAll(ctx)
	if err != nil {
		return fmt.Errorf("failed to delete existing knowledge: %w", err)
	}

	// List .md files
	query := "mimeType='text/markdown'"
	files, err := srv.Files.List().Q(query).Do()
	if err != nil {
		return fmt.Errorf("failed to list files: %w", err)
	}

	for _, file := range files.Files {
		// Download content
		resp, err := srv.Files.Get(file.Id).Download()
		if err != nil {
			s.session.LogError("Failed to download file", err.Error())
			continue
		}

		content, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			s.session.LogError("Failed to read file content", err.Error())
			continue
		}

		// Parse frontmatter
		fm, body, err := parseFrontMatter(string(content))
		if err != nil {
			s.session.LogError("Failed to parse frontmatter", err.Error())
			continue
		}

		// Split content into chunks
		chunks := splitContent(body)

		for _, chunk := range chunks {
			if strings.TrimSpace(chunk) == "" {
				continue
			}

			// Embed
			vector, err := s.embedder.Embed(ctx, chunk)
			if err != nil {
				s.session.LogError("Failed to embed chunk", err.Error())
				continue
			}

			// Insert
			err = s.repo.Insert(ctx, file.Name, chunk, vector, fm.Language, fm.Tags)
			if err != nil {
				s.session.LogError("Failed to insert knowledge", err.Error())
				continue
			}
		}
	}

	return nil
}

type FrontMatter struct {
	Title    string   `yaml:"title"`
	Language string   `yaml:"language"`
	Tags     []string `yaml:"tags"`
}

func parseFrontMatter(content string) (FrontMatter, string, error) {
	parts := strings.Split(content, "---")
	if len(parts) < 3 {
		return FrontMatter{}, content, nil // No frontmatter
	}
	front := parts[1]
	body := strings.Join(parts[2:], "---")

	var fm FrontMatter
	// Simple parsing
	lines := strings.Split(front, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "title:") {
			fm.Title = strings.TrimSpace(strings.TrimPrefix(line, "title:"))
		} else if strings.HasPrefix(line, "language:") {
			fm.Language = strings.TrimSpace(strings.TrimPrefix(line, "language:"))
		} else if strings.HasPrefix(line, "tags:") {
			tagsStr := strings.TrimSpace(strings.TrimPrefix(line, "tags:"))
			if strings.HasPrefix(tagsStr, "[") && strings.HasSuffix(tagsStr, "]") {
				tagsStr = tagsStr[1 : len(tagsStr)-1]
				for _, tag := range strings.Split(tagsStr, ",") {
					fm.Tags = append(fm.Tags, strings.TrimSpace(strings.Trim(tag, `"`)))
				}
			}
		}
	}
	return fm, body, nil
}

func splitContent(content string) []string {
	words := strings.Fields(content)
	var chunks []string
	i := 0
	chunkSize := 512
	overlap := 50
	for i < len(words) {
		end := i + chunkSize
		if end > len(words) {
			end = len(words)
		}
		chunk := strings.Join(words[i:end], " ")
		chunks = append(chunks, chunk)
		i += chunkSize - overlap
		if i < 0 {
			i = 0
		}
	}
	return chunks
}
