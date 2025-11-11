package dsrm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maas-go/pkg/logger"
	"net/http"
	"net/url"
	"path"
	"time"
)

type DSRMClient struct {
	Config      DSRMConfig
	Client      *http.Client
	AccessToken string
	TokenExpiry time.Time
	logger      logger.Logger
}

func NewDSRMClient(config DSRMConfig, logger logger.Logger) *DSRMClient {
	return &DSRMClient{
		Config: config,
		Client: &http.Client{Timeout: 10 * time.Second},
		logger: logger,
	}
}

func (c *DSRMClient) Auth() error {
	if c.AccessToken != "" && time.Now().Before(c.TokenExpiry) {
		c.logger.Errorf("[Auth] Using cached access token")
		return nil
	}

	form := []byte(fmt.Sprintf(
		"client_id=%s&client_secret=%s&grant_type=client_credentials",
		c.Config.ClientId,
		c.Config.ClientSecret,
	))

	req, err := http.NewRequest(http.MethodPost, c.Config.AuthUrl, bytes.NewBuffer(form))
	if err != nil {
		c.logger.Errorf("[Auth] Failed to create request:", err)
		return fmt.Errorf("failed to create auth request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.Client.Do(req)
	if err != nil {
		c.logger.Errorf("[Auth] Request failed:", err)
		return fmt.Errorf("auth request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		c.logger.Errorf("[Auth] Failed, status: %d, body: %s\n", resp.StatusCode, string(body))
		return fmt.Errorf("auth failed with status: %d", resp.StatusCode)
	}

	var res struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		c.logger.Errorf("[Auth] Failed to decode response:", err)
		return fmt.Errorf("failed to decode auth response: %w", err)
	}

	if res.AccessToken == "" {
		c.logger.Errorf("[Auth] Received empty access token")
		return fmt.Errorf("received empty access token")
	}

	c.AccessToken = res.AccessToken
	c.TokenExpiry = time.Now().Add(time.Duration(res.ExpiresIn) * time.Second)

	c.logger.Printf("[Auth] DSRM Authenticated successfully")
	return nil
}

func (c *DSRMClient) AddTrip(trip map[string]interface{}) (string, string, error) {
	if err := c.Auth(); err != nil {
		c.logger.Errorf("[AddTrip] Authentication failed:", err)
		return "", "", fmt.Errorf("authentication failed: %w", err)
	}

	u, err := url.Parse(c.Config.Url)
	if err != nil {
		c.logger.Errorf("[AddTrip] Invalid base URL:", err)
		return "", "", fmt.Errorf("invalid base URL: %w", err)
	}
	u.Path = path.Join(u.Path, c.Config.Paths.RegisterTrip)

	data, err := json.Marshal(trip)
	if err != nil {
		c.logger.Errorf("[AddTrip] Failed to marshal payload:", err)
		return "", "", fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, u.String(), bytes.NewBuffer(data))
	if err != nil {
		c.logger.Errorf("[AddTrip] Failed to create request:", err)
		return "", "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.AccessToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.Client.Do(req)
	if err != nil {
		c.logger.Errorf("[AddTrip] Request failed:", err)
		return "", "", fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		c.logger.Errorf("[AddTrip] Failed, status: %d, body: %s\n", resp.StatusCode, string(body))
		return "", "", fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	// Parse response body
	var res struct {
		Payload struct {
			IdOggetto string `json:"idOggetto"`
			IdViaggio string `json:"idViaggio"`
		} `json:"payload"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		c.logger.Errorf("[AddTrip] Failed to decode response:", err)
		return "", "", fmt.Errorf("failed to decode response: %w", err)
	}

	if res.Payload.IdOggetto == "" || res.Payload.IdViaggio == "" {
		c.logger.Errorf("[AddTrip] Missing IdOggetto or IdViaggio in response")
		return "", "", fmt.Errorf("missing idOggetto or idViaggio in response")
	}

	return res.Payload.IdOggetto, res.Payload.IdViaggio, nil
}

func (c *DSRMClient) UpdateTrip(trip map[string]interface{}, idOggetto string) (string, string, error) {
	if err := c.Auth(); err != nil {
		c.logger.Errorf("[UpdateTrip] Authentication failed:", err)
		return "", "", fmt.Errorf("authentication failed: %w", err)
	}

	u, err := url.Parse(c.Config.Url)
	if err != nil {
		c.logger.Errorf("[UpdateTrip] Invalid base URL:", err)
		return "", "", fmt.Errorf("invalid base URL: %w", err)
	}
	u.Path = path.Join(u.Path, c.Config.Paths.UpdateTrip, idOggetto)

	data, err := json.Marshal(trip)
	if err != nil {
		c.logger.Errorf("[UpdateTrip] Failed to marshal payload:", err)
		return "", "", fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequest(http.MethodPut, u.String(), bytes.NewBuffer(data))
	if err != nil {
		c.logger.Errorf("[UpdateTrip] Failed to create request:", err)
		return "", "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.AccessToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.Client.Do(req)
	if err != nil {
		c.logger.Errorf("[UpdateTrip] Request failed:", err)
		return "", "", fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		c.logger.Errorf("[UpdateTrip] Failed, status: %d, body: %s\n", resp.StatusCode, string(body))
		return "", "", fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	// Parse response body
	var res struct {
		Payload struct {
			IdOggetto string `json:"idOggetto"`
			IdViaggio string `json:"idViaggio"`
		} `json:"payload"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		c.logger.Errorf("[UpdateTrip] Failed to decode response:", err)
		return "", "", fmt.Errorf("failed to decode response: %w", err)
	}

	if res.Payload.IdOggetto == "" || res.Payload.IdViaggio == "" {
		c.logger.Errorf("[UpdateTrip] Missing IdOggetto or IdViaggio in response")
		return "", "", fmt.Errorf("missing idOggetto or idViaggio in response")
	}

	return res.Payload.IdOggetto, res.Payload.IdViaggio, nil
}

func (c *DSRMClient) EndTrip(endTime time.Time, idOggetto string) error {
	if err := c.Auth(); err != nil {
		c.logger.Errorf("[EndTrip] Authentication failed:", err)
		return fmt.Errorf("authentication failed: %w", err)
	}

	u, err := url.Parse(c.Config.Url)
	if err != nil {
		c.logger.Errorf("[EndTrip] Invalid base URL:", err)
		return fmt.Errorf("invalid base URL: %w", err)
	}
	u.Path = path.Join(u.Path, c.Config.Paths.EndTrip, idOggetto)

	payload := map[string]interface{}{
		"timestampTermineViaggio": endTime.Format(time.RFC3339),
	}

	data, err := json.Marshal(payload)
	if err != nil {
		c.logger.Errorf("[EndTrip] Failed to marshal payload:", err)
		return fmt.Errorf("failed to marshal EndTrip payload: %w", err)
	}

	req, err := http.NewRequest(http.MethodPut, u.String(), bytes.NewBuffer(data))
	if err != nil {
		c.logger.Errorf("[EndTrip] Failed to create request:", err)
		return fmt.Errorf("failed to create EndTrip request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.AccessToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.Client.Do(req)
	if err != nil {
		c.logger.Errorf("[EndTrip] Request failed:", err)
		return fmt.Errorf("EndTrip request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		c.logger.Errorf("[EndTrip] Failed, status: %d, body: %s\n", resp.StatusCode, string(body))
		return fmt.Errorf("EndTrip failed with status: %d", resp.StatusCode)
	}

	return nil
}

// func (c *DSRMClient) NotifyTrips(trips []map[string]interface{}) error {
// 	c.logger.Errorf("[NotifyTrips] Starting notification process...")

// 	if err := c.Auth(); err != nil {
// 		c.logger.Errorf("[NotifyTrips] Authentication failed:", err)
// 		return fmt.Errorf("authentication failed: %w", err)
// 	}

// 	u, err := url.Parse(c.Config.NotificatioUrl)
// 	if err != nil {
// 		c.logger.Errorf("[NotifyTrips] Invalid base notification URL:", err)
// 		return fmt.Errorf("invalid base notification URL: %w", err)
// 	}
// 	u.Path = path.Join(u.Path, c.Config.Paths.NotifyTrips)

// 	c.logger.Errorf("[NotifyTrips] Full notification endpoint: %s\n", u.String())

// 	payload := map[string]interface{}{
// 		"listaViaggi": trips,
// 	}

// 	data, err := json.Marshal(payload)
// 	if err != nil {
// 		c.logger.Errorf("[NotifyTrips] Failed to marshal payload:", err)
// 		return fmt.Errorf("failed to marshal payload: %w", err)
// 	}

// 	req, err := http.NewRequest(http.MethodPost, u.String(), bytes.NewBuffer(data))
// 	if err != nil {
// 		c.logger.Errorf("[NotifyTrips] Failed to create request:", err)
// 		return fmt.Errorf("failed to create NotifyTrips request: %w", err)
// 	}
// 	req.Header.Set("Authorization", "Bearer "+c.AccessToken)
// 	req.Header.Set("Content-Type", "application/json")

// 	c.logger.Errorf("[NotifyTrips] Sending request to %s...\n", u.String())

// 	resp, err := c.Client.Do(req)
// 	if err != nil {
// 		c.logger.Errorf("[NotifyTrips] Request failed:", err)
// 		return fmt.Errorf("NotifyTrips request failed: %w", err)
// 	}
// 	defer resp.Body.Close()

// 	c.logger.Errorf("[NotifyTrips] Received response with status: %d\n", resp.StatusCode)

// 	body, _ := io.ReadAll(resp.Body)
// 	if resp.StatusCode != http.StatusOK {
// 		c.logger.Printf("[NotifyTrips] Error response body: %s\n", string(body))
// 		return fmt.Errorf("NotifyTrips failed with status: %d", resp.StatusCode)
// 	}

// 	c.logger.Errorf("[NotifyTrips] Trips notified successfully to DSRM")

// 	return nil
// }
