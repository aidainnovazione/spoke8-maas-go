package otp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type OTPClient struct {
	config OTPConfig
}

func NewOTPClient(config OTPConfig) *OTPClient {
	return &OTPClient{
		config: config,
	}
}

func (c *OTPClient) OperatorID(routeGtfsID string) (string, error) {
	query := fmt.Sprintf(`{ line(id:"%s") { operator { id } } }`, routeGtfsID)
	payload := map[string]string{"query": query}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("failed to marshal payload: %w", err)
	}

	resp, err := http.Post(c.config.Url, "application/json", bytes.NewBuffer(payloadBytes))
	if err != nil {
		return "", fmt.Errorf("http post failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	var jsonResp map[string]interface{}
	if err := json.Unmarshal(body, &jsonResp); err != nil {
		return "", fmt.Errorf("failed to unmarshal response: %w", err)
	}

	// Safely extract operator.id
	data, ok := jsonResp["data"].(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("response missing 'data'")
	}

	line, ok := data["line"].(map[string]interface{})
	if !ok || line == nil {
		return "", fmt.Errorf("response missing 'line'")
	}

	operator, ok := line["operator"].(map[string]interface{})
	if !ok || operator == nil {
		return "", fmt.Errorf("response missing 'operator'")
	}

	id, ok := operator["id"].(string)
	if !ok {
		return "", fmt.Errorf("operator 'id' not found or not a string")
	}

	return id, nil
}
