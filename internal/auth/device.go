package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const (
	authHost  = "https://auth.meta.com"
	clientID  = "1031625952748946"
	grantType = "urn:ietf:params:oauth:grant-type:device_code"
)

// DeviceAuthorization is the response from the device authorization endpoint.
type DeviceAuthorization struct {
	DeviceCode              string `json:"device_code"`
	UserCode                string `json:"user_code"`
	VerificationURI         string `json:"verification_uri"`
	VerificationURIComplete string `json:"verification_uri_complete"`
	ExpiresIn               int    `json:"expires_in"`
	Interval                int    `json:"interval"`
}

// DeviceToken is the response from the device token endpoint (polling).
type DeviceToken struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	Error       string `json:"error"`
	ErrorDesc   string `json:"error_description"`
}

var httpClient = &http.Client{Timeout: 30 * time.Second}

// StartDeviceFlow asks Meta for a device_code + user_code.
// User must open verification_uri and approve.
func StartDeviceFlow(ctx context.Context) (*DeviceAuthorization, error) {
	form := url.Values{"client_id": {clientID}}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		authHost+"/oidc/device/authorization/",
		bytes.NewReader([]byte(form.Encode())))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "muse-studio/1.0")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("device auth: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("device auth: HTTP %d: %s", resp.StatusCode, string(body))
	}

	var out DeviceAuthorization
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("device auth: bad json: %w", err)
	}

	if out.DeviceCode == "" || out.UserCode == "" {
		return nil, fmt.Errorf("device auth: incomplete response: %s", string(body))
	}

	return &out, nil
}

// PollDeviceToken polls the token endpoint once. Returns:
//   - token, nil  → approved, got access_token
//   - nil, nil    → still pending (authorization_pending)
//   - nil, error  → expired / slow_down / denied
func PollDeviceToken(ctx context.Context, deviceCode string) (*DeviceToken, error) {
	form := url.Values{
		"client_id":   {clientID},
		"device_code": {deviceCode},
		"grant_type":  {grantType},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		authHost+"/oidc/device/token/",
		bytes.NewReader([]byte(form.Encode())))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "muse-studio/1.0")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("device poll: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))

	var out DeviceToken
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("device poll: bad json: %w", err)
	}

	// authorization_pending = user hasn't approved yet
	if out.Error == "authorization_pending" {
		return nil, nil
	}

	if out.Error != "" {
		return nil, fmt.Errorf("device poll: %s: %s", out.Error, out.ErrorDesc)
	}

	if out.AccessToken == "" {
		return nil, fmt.Errorf("device poll: no access_token: %s", string(body))
	}

	return &out, nil
}

// WaitForToken polls until the user approves or timeout.
func WaitForToken(ctx context.Context, deviceCode string, interval time.Duration, timeout time.Duration) (*DeviceToken, error) {
	deadline := time.Now().Add(timeout)

	// Wait before first poll (RFC 8628 recommends).
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(interval):
	}

	for {
		token, err := PollDeviceToken(ctx, deviceCode)
		if err != nil {
			return nil, err
		}
		if token != nil {
			return token, nil
		}

		if time.Now().After(deadline) {
			return nil, fmt.Errorf("device flow timed out after %v", timeout)
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(interval):
		}
	}
}