package auth

import (
	"bufio"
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
	anthropicClientID     = "9d1c250a-e61b-44d9-88ed-5944d1962f5e"
	anthropicAuthorizeURL = "https://claude.ai/oauth/authorize"
	anthropicTokenURL     = "https://console.anthropic.com/v1/oauth/token"
	anthropicRedirectURI  = "https://console.anthropic.com/oauth/code/callback"
	anthropicScopes       = "org:create_api_key user:profile user:inference"
)

type AnthropicProvider struct{}

type anthropicTokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
	Error        string `json:"error"`
}

func (AnthropicProvider) ID() ProviderID {
	return ProviderAnthropic
}

func (AnthropicProvider) DisplayName() string {
	return "Anthropic (Claude)"
}

func (AnthropicProvider) Login() (*AuthResult, error) {
	verifier, challenge, err := GeneratePKCE()
	if err != nil {
		return nil, fmt.Errorf("anthropic oauth: failed to generate PKCE values: %w", err)
	}

	state, err := GenerateState()
	if err != nil {
		return nil, fmt.Errorf("anthropic oauth: failed to generate state: %w", err)
	}

	authURL, err := anthropicBuildAuthorizeURL(challenge, state)
	if err != nil {
		return nil, fmt.Errorf("anthropic oauth: failed to build authorize URL: %w", err)
	}

	fmt.Fprintf(os.Stdout, "\n  Opening browser for Anthropic authorization...\n\n")
	if err := OpenBrowser(authURL); err != nil {
		fmt.Fprintf(os.Stderr, "  Unable to open browser automatically: %v\n", err)
	}

	fmt.Fprintf(os.Stdout, "  If the browser didn't open, visit:\n  %s\n\n", authURL)
	fmt.Fprintf(os.Stdout, "  After authorizing, copy the redirected URL (or code/state response) and paste below.\n")

	fmt.Fprintf(os.Stdout, "\n  ▸ Paste here: ")
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		if scanErr := scanner.Err(); scanErr != nil {
			return nil, fmt.Errorf("anthropic oauth: failed to read authorization response: %w", scanErr)
		}
		return nil, fmt.Errorf("anthropic oauth: no authorization response received")
	}

	spin := NewSpinner("Exchanging authorization code...")
	spin.Start()

	code, parsedState, err := anthropicParseUserInput(scanner.Text())
	if err != nil {
		spin.StopWithMessage("✗ Failed to parse response")
		return nil, fmt.Errorf("anthropic oauth: failed to parse authorization response: %w", err)
	}
	if parsedState != state {
		spin.StopWithMessage("✗ State mismatch")
		return nil, fmt.Errorf("anthropic oauth: state mismatch")
	}

	tokenResp, err := anthropicExchangeCode(code, state, verifier)
	if err != nil {
		spin.StopWithMessage("✗ Token exchange failed")
		return nil, err
	}
	spin.StopWithMessage("✓ Authenticated with Anthropic")

	cred := Credential{
		Refresh: tokenResp.RefreshToken,
		Access:  tokenResp.AccessToken,
		Expires: time.Now().Add(time.Duration(tokenResp.ExpiresIn) * time.Second).UnixMilli(),
	}

	return &AuthResult{
		ProviderID: ProviderAnthropic,
		Credential: cred,
		APIKey:     tokenResp.AccessToken,
	}, nil
}

func (AnthropicProvider) Refresh(cred Credential) (*AuthResult, error) {
	if cred.Refresh == "" {
		return nil, fmt.Errorf("anthropic oauth: missing refresh token")
	}

	values := url.Values{}
	values.Set("grant_type", "refresh_token")
	values.Set("client_id", anthropicClientID)
	values.Set("refresh_token", cred.Refresh)

	resp, err := anthropicTokenRequest(values)
	if err != nil {
		return nil, err
	}

	refreshToken := resp.RefreshToken
	if refreshToken == "" {
		refreshToken = cred.Refresh
	}

	updated := Credential{
		Refresh: refreshToken,
		Access:  resp.AccessToken,
		Expires: time.Now().Add(time.Duration(resp.ExpiresIn) * time.Second).UnixMilli(),
	}

	return &AuthResult{
		ProviderID: ProviderAnthropic,
		Credential: updated,
		APIKey:     updated.Access,
	}, nil
}

func anthropicBuildAuthorizeURL(challenge, state string) (string, error) {
	parsed, err := url.Parse(anthropicAuthorizeURL)
	if err != nil {
		return "", err
	}

	query := parsed.Query()
	query.Set("response_type", "code")
	query.Set("client_id", anthropicClientID)
	query.Set("redirect_uri", anthropicRedirectURI)
	query.Set("scope", anthropicScopes)
	query.Set("state", state)
	query.Set("code_challenge", challenge)
	query.Set("code_challenge_method", "S256")
	parsed.RawQuery = query.Encode()

	return parsed.String(), nil
}

func anthropicParseUserInput(input string) (string, string, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return "", "", fmt.Errorf("empty authorization response")
	}

	if parsedURL, err := url.Parse(trimmed); err == nil && parsedURL.Scheme != "" && parsedURL.Host != "" {
		if code, state := anthropicExtractCodeAndState(parsedURL.Query(), parsedURL.Fragment); code != "" && state != "" {
			return code, state, nil
		}
	}

	rawValues := strings.TrimPrefix(strings.TrimPrefix(trimmed, "#"), "?")
	if strings.Contains(rawValues, "=") {
		if values, err := url.ParseQuery(rawValues); err == nil {
			if code, state := anthropicCodeAndStateFromValues(values); code != "" && state != "" {
				return code, state, nil
			}
		}
	}

	parts := strings.SplitN(trimmed, "#", 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("expected redirected URL, query string, or code#state format")
	}

	code := strings.TrimSpace(parts[0])
	state := strings.TrimSpace(parts[1])
	if code == "" || state == "" {
		return "", "", fmt.Errorf("missing code or state")
	}

	return code, state, nil
}

func anthropicExtractCodeAndState(query url.Values, fragment string) (string, string) {
	if code, state := anthropicCodeAndStateFromValues(query); code != "" && state != "" {
		return code, state
	}

	fragment = strings.TrimPrefix(strings.TrimSpace(fragment), "#")
	if fragment == "" {
		return "", ""
	}
	values, err := url.ParseQuery(fragment)
	if err != nil {
		return "", ""
	}
	return anthropicCodeAndStateFromValues(values)
}

func anthropicCodeAndStateFromValues(values url.Values) (string, string) {
	code := strings.TrimSpace(values.Get("code"))
	state := strings.TrimSpace(values.Get("state"))
	return code, state
}

func anthropicExchangeCode(code, state, verifier string) (*anthropicTokenResponse, error) {
	values := url.Values{}
	values.Set("grant_type", "authorization_code")
	values.Set("client_id", anthropicClientID)
	values.Set("code", code)
	values.Set("state", state)
	values.Set("redirect_uri", anthropicRedirectURI)
	values.Set("code_verifier", verifier)

	resp, err := anthropicTokenRequest(values)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func anthropicTokenRequest(values url.Values) (*anthropicTokenResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, anthropicTokenURL, strings.NewReader(values.Encode()))
	if err != nil {
		return nil, fmt.Errorf("anthropic oauth: failed to create token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	httpResp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("anthropic oauth: failed to exchange code: %w", err)
	}
	defer httpResp.Body.Close()

	var tokenResp anthropicTokenResponse
	if err := json.NewDecoder(httpResp.Body).Decode(&tokenResp); err != nil {
		return nil, fmt.Errorf("anthropic oauth: failed to decode token response: %w", err)
	}

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		if tokenResp.Error == "" {
			tokenResp.Error = httpResp.Status
		}
		return nil, fmt.Errorf("anthropic oauth: token request failed: %s", tokenResp.Error)
	}

	if tokenResp.AccessToken == "" {
		if tokenResp.Error == "" {
			tokenResp.Error = "missing access_token"
		}
		return nil, fmt.Errorf("anthropic oauth: token response invalid: %s", tokenResp.Error)
	}

	return &tokenResp, nil
}
