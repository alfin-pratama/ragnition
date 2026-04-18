package action

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// GetAccountInfo calls the external API to fetch account information
func (r *ActionRepository) GetAccountInfo(ctx context.Context, userID string) (AccountInfo, error) {
	url := fmt.Sprintf("https://api.example.com/account/%s", userID)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return AccountInfo{}, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer token") // Add your auth token here
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return AccountInfo{}, fmt.Errorf("API call failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return AccountInfo{}, fmt.Errorf("API error: status %d, body: %s", resp.StatusCode, string(body))
	}

	var accountInfo AccountInfo
	if err := json.NewDecoder(resp.Body).Decode(&accountInfo); err != nil {
		return AccountInfo{}, fmt.Errorf("failed to decode response: %w", err)
	}

	r.session.LogInfo(fmt.Sprintf("Retrieved account info for user: %s", userID))

	return accountInfo, nil
}

// ResetPassword calls the external API to reset a user's password
func (r *ActionRepository) ResetPassword(ctx context.Context, userID string, newPassword string) (ActionResult, error) {
	url := "https://api.example.com/auth/reset-password"

	payload := map[string]string{
		"user_id":      userID,
		"new_password": newPassword,
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return ActionResult{}, fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, strings.NewReader(string(payloadBytes)))
	if err != nil {
		return ActionResult{}, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer token") // Add your auth token here
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return ActionResult{}, fmt.Errorf("API call failed: %w", err)
	}
	defer resp.Body.Close()

	var result ActionResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return ActionResult{}, fmt.Errorf("failed to decode response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		result.Success = false
		result.Message = fmt.Sprintf("API error: status %d", resp.StatusCode)
	}

	if result.Success {
		r.session.LogInfo(fmt.Sprintf("Password reset successful for user: %s", userID))
	} else {
		r.session.LogError(fmt.Sprintf("Password reset failed for user: %s, reason: %s", userID, result.Message), nil)
	}

	return result, nil
}
