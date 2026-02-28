package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	copilotClientID      = "Iv1.b507a08c87ecfe98"
	copilotDeviceCodeURL = "https://github.com/login/device/code"
	copilotAccessURL     = "https://github.com/login/oauth/access_token"
	copilotTokenURL      = "https://api.github.com/copilot_internal/v2/token"
	copilotScope         = "read:user"
)

type CopilotProvider struct{}

type copilotDeviceCodeResponse struct {
	DeviceCode      string `json:"device_code"`
	UserCode        string `json:"user_code"`
	VerificationURI string `json:"verification_uri"`
	Interval        int64  `json:"interval"`
	Error           string `json:"error"`
}

type copilotAccessTokenResponse struct {
	AccessToken string `json:"access_token"`
	Error       string `json:"error"`
}

type copilotTokenResponse struct {
	Token     string `json:"token"`
	ExpiresAt int64  `json:"expires_at"`
	Error     string `json:"error"`
}

func (CopilotProvider) ID() ProviderID {
	return ProviderCopilot
}

func (CopilotProvider) DisplayName() string {
	return "GitHub Copilot"
}

func (CopilotProvider) Login() (*AuthResult, error) {
	deviceResp, err := copilotStartDeviceFlow()
	if err != nil {
		return nil, err
	}

	fmt.Fprintf(os.Stdout, "\n  ┌────────────────────────────────────────┐\n")
	fmt.Fprintf(os.Stdout, "  │  Your one-time code:  %-16s │\n", deviceResp.UserCode)
	fmt.Fprintf(os.Stdout, "  └────────────────────────────────────────┘\n\n")
	fmt.Fprintf(os.Stdout, "  Opening %s ...\n\n", deviceResp.VerificationURI)
	if err := OpenBrowser(deviceResp.VerificationURI); err != nil {
		fmt.Fprintf(os.Stderr, "  Unable to open browser automatically: %v\n", err)
	}

	spin := NewSpinner("Waiting for you to authorize in browser...")
	spin.Start()

	githubAccessToken, err := copilotPollAccessToken(deviceResp.DeviceCode, deviceResp.Interval)
	if err != nil {
		spin.StopWithMessage("✗ Authorization failed")
		return nil, err
	}
	spin.Update("Fetching Copilot session token...")

	copilotToken, err := copilotFetchToken(githubAccessToken)
	if err != nil {
		spin.StopWithMessage("✗ Failed to get Copilot token")
		return nil, err
	}
	spin.StopWithMessage("✓ Authenticated with GitHub Copilot")

	cred := Credential{
		Refresh: githubAccessToken,
		Access:  copilotToken.Token,
		Expires: copilotToken.ExpiresAt * 1000,
	}

	return &AuthResult{
		ProviderID: ProviderCopilot,
		Credential: cred,
		APIKey:     copilotToken.Token,
	}, nil
}

func (CopilotProvider) Refresh(cred Credential) (*AuthResult, error) {
	if cred.Refresh == "" {
		return nil, fmt.Errorf("copilot oauth: missing GitHub access token")
	}

	resp, err := copilotFetchToken(cred.Refresh)
	if err != nil {
		return nil, err
	}

	updated := Credential{
		Refresh: cred.Refresh,
		Access:  resp.Token,
		Expires: resp.ExpiresAt * 1000,
	}

	return &AuthResult{
		ProviderID: ProviderCopilot,
		Credential: updated,
		APIKey:     updated.Access,
	}, nil
}

func copilotStartDeviceFlow() (*copilotDeviceCodeResponse, error) {
	values := url.Values{}
	values.Set("client_id", copilotClientID)
	values.Set("scope", copilotScope)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, copilotDeviceCodeURL, strings.NewReader(values.Encode()))
	if err != nil {
		return nil, fmt.Errorf("copilot oauth: failed to create device code request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	httpResp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("copilot oauth: failed to request device code: %w", err)
	}
	defer httpResp.Body.Close()

	var resp copilotDeviceCodeResponse
	if err := json.NewDecoder(httpResp.Body).Decode(&resp); err != nil {
		return nil, fmt.Errorf("copilot oauth: failed to decode device code response: %w", err)
	}

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		if resp.Error == "" {
			resp.Error = httpResp.Status
		}
		return nil, fmt.Errorf("copilot oauth: device code request failed: %s", resp.Error)
	}

	if resp.DeviceCode == "" || resp.UserCode == "" || resp.VerificationURI == "" {
		return nil, fmt.Errorf("copilot oauth: device code response missing required fields")
	}

	if resp.Interval <= 0 {
		resp.Interval = 5
	}

	return &resp, nil
}

func copilotPollAccessToken(deviceCode string, interval int64) (string, error) {
	deadline := time.Now().Add(5 * time.Minute)
	waitSeconds := interval

	for {
		if time.Now().After(deadline) {
			return "", fmt.Errorf("copilot oauth: timed out waiting for device authorization")
		}

		values := url.Values{}
		values.Set("grant_type", "urn:ietf:params:oauth:grant-type:device_code")
		values.Set("device_code", deviceCode)
		values.Set("client_id", copilotClientID)

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, copilotAccessURL, strings.NewReader(values.Encode()))
		if err != nil {
			cancel()
			return "", fmt.Errorf("copilot oauth: failed to create access token request: %w", err)
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Accept", "application/json")

		httpResp, err := http.DefaultClient.Do(req)
		cancel()
		if err != nil {
			return "", fmt.Errorf("copilot oauth: failed to poll access token: %w", err)
		}

		var resp copilotAccessTokenResponse
		decodeErr := json.NewDecoder(httpResp.Body).Decode(&resp)
		httpResp.Body.Close()
		if decodeErr != nil {
			return "", fmt.Errorf("copilot oauth: failed to decode access token response: %w", decodeErr)
		}

		if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
			if resp.Error == "" {
				resp.Error = httpResp.Status
			}
			return "", fmt.Errorf("copilot oauth: access token polling failed: %s", resp.Error)
		}

		if resp.AccessToken != "" {
			return resp.AccessToken, nil
		}

		switch resp.Error {
		case "authorization_pending", "":

		case "slow_down":
			waitSeconds += 5
		default:
			return "", fmt.Errorf("copilot oauth: device authorization failed: %s", resp.Error)
		}

		time.Sleep(time.Duration(waitSeconds) * time.Second)
	}
}

func copilotFetchToken(githubAccessToken string) (*copilotTokenResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, copilotTokenURL, nil)
	if err != nil {
		return nil, fmt.Errorf("copilot oauth: failed to create copilot token request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+githubAccessToken)
	req.Header.Set("User-Agent", "GitHubCopilotChat/0.35.0")
	req.Header.Set("Editor-Version", "vscode/1.107.0")
	req.Header.Set("Editor-Plugin-Version", "copilot-chat/0.35.0")
	req.Header.Set("Copilot-Integration-Id", "vscode-chat")
	req.Header.Set("Accept", "application/json")

	httpResp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("copilot oauth: failed to fetch copilot token: %w", err)
	}
	defer httpResp.Body.Close()

	var resp copilotTokenResponse
	if err := json.NewDecoder(httpResp.Body).Decode(&resp); err != nil {
		return nil, fmt.Errorf("copilot oauth: failed to decode copilot token response: %w", err)
	}

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		if resp.Error == "" {
			resp.Error = httpResp.Status
		}
		return nil, fmt.Errorf("copilot oauth: copilot token request failed: %s", resp.Error)
	}

	if resp.Token == "" {
		return nil, fmt.Errorf("copilot oauth: copilot token response missing token")
	}

	if resp.ExpiresAt <= 0 {
		resp.ExpiresAt = time.Now().Add(55 * time.Minute).Unix()
	}

	return &resp, nil
}
