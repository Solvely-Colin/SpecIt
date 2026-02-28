package auth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	openAICodexClientID    = "app_EMoamEEZ73f0CkXaXp7hrann"
	openAICodexAuthorize   = "https://auth.openai.com/oauth/authorize"
	openAICodexTokenURL    = "https://auth.openai.com/oauth/token"
	openAICodexRedirectURI = "http://localhost:1455/auth/callback"
	openAICodexScopes      = "openid profile email offline_access"
	openAICodexAudience    = "https://api.openai.com/v1"
)

type OpenAICodexProvider struct{}

type openAICodexTokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
	Error        string `json:"error"`
}

type openAICallbackResult struct {
	Code string
	Err  error
}

type openAIJWTClaims struct {
	Auth struct {
		ChatGPTAccountID string `json:"chatgpt_account_id"`
	} `json:"https://api.openai.com/auth"`
}

func (OpenAICodexProvider) ID() ProviderID {
	return ProviderOpenAICodex
}

func (OpenAICodexProvider) DisplayName() string {
	return "OpenAI Codex"
}

func (OpenAICodexProvider) Login() (*AuthResult, error) {
	verifier, challenge, err := GeneratePKCE()
	if err != nil {
		return nil, fmt.Errorf("openai codex oauth: failed to generate PKCE values: %w", err)
	}

	state, err := GenerateState()
	if err != nil {
		return nil, fmt.Errorf("openai codex oauth: failed to generate state: %w", err)
	}

	code, err := openAICodexAuthorizeCode(state, challenge)
	if err != nil {
		return nil, err
	}

	spin := NewSpinner("Exchanging authorization code...")
	spin.Start()

	resp, err := openAICodexExchangeAuthorizationCode(code, verifier)
	if err != nil {
		spin.StopWithMessage("✗ Token exchange failed")
		return nil, err
	}
	spin.StopWithMessage("✓ Authenticated with OpenAI Codex")

	accountID := openAICodexExtractAccountID(resp.AccessToken)

	cred := Credential{
		Refresh:   resp.RefreshToken,
		Access:    resp.AccessToken,
		Expires:   time.Now().Add(time.Duration(resp.ExpiresIn) * time.Second).UnixMilli(),
		AccountID: accountID,
	}

	return &AuthResult{
		ProviderID: ProviderOpenAICodex,
		Credential: cred,
		APIKey:     resp.AccessToken,
	}, nil
}

func (OpenAICodexProvider) Refresh(cred Credential) (*AuthResult, error) {
	if cred.Refresh == "" {
		return nil, fmt.Errorf("openai codex oauth: missing refresh token")
	}

	values := url.Values{}
	values.Set("grant_type", "refresh_token")
	values.Set("refresh_token", cred.Refresh)
	values.Set("client_id", openAICodexClientID)

	resp, err := openAICodexTokenRequest(values)
	if err != nil {
		return nil, err
	}

	refreshToken := resp.RefreshToken
	if refreshToken == "" {
		refreshToken = cred.Refresh
	}

	accountID := openAICodexExtractAccountID(resp.AccessToken)
	if accountID == "" {
		accountID = cred.AccountID
	}

	updated := Credential{
		Refresh:   refreshToken,
		Access:    resp.AccessToken,
		Expires:   time.Now().Add(time.Duration(resp.ExpiresIn) * time.Second).UnixMilli(),
		AccountID: accountID,
	}

	return &AuthResult{
		ProviderID: ProviderOpenAICodex,
		Credential: updated,
		APIKey:     updated.Access,
	}, nil
}

func openAICodexAuthorizeCode(state, challenge string) (string, error) {
	callbackCh := make(chan openAICallbackResult, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("/auth/callback", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if query.Get("state") != state {
			http.Error(w, "state mismatch", http.StatusBadRequest)
			openAICodexSendCallback(callbackCh, openAICallbackResult{Err: fmt.Errorf("openai codex oauth: state mismatch")})
			return
		}
		code := strings.TrimSpace(query.Get("code"))
		if code == "" {
			http.Error(w, "missing code", http.StatusBadRequest)
			openAICodexSendCallback(callbackCh, openAICallbackResult{Err: fmt.Errorf("openai codex oauth: missing authorization code")})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte("<html><body><h1>Authentication complete</h1><p>You can close this window.</p></body></html>"))
		openAICodexSendCallback(callbackCh, openAICallbackResult{Code: code})
	})

	server := &http.Server{
		Addr:    "localhost:1455",
		Handler: mux,
	}

	serverErrCh := make(chan error, 1)
	go func() {
		err := server.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			serverErrCh <- err
		}
		close(serverErrCh)
	}()

	authURL, err := openAICodexBuildAuthorizeURL(state, challenge)
	if err != nil {
		_ = openAICodexShutdownServer(server)
		return "", fmt.Errorf("openai codex oauth: failed to build authorize URL: %w", err)
	}

	fmt.Fprintf(os.Stdout, "\n  Opening browser for OpenAI Codex authorization...\n")
	if err := OpenBrowser(authURL); err != nil {
		fmt.Fprintf(os.Stderr, "  Unable to open browser automatically: %v\n", err)
		fmt.Fprintf(os.Stdout, "  Open this URL manually:\n  %s\n", authURL)
	}

	spin := NewSpinner("Waiting for you to authorize in browser...")
	spin.Start()

	select {
	case cb := <-callbackCh:
		spin.Stop()
		_ = openAICodexShutdownServer(server)
		if cb.Err != nil {
			return "", cb.Err
		}
		return cb.Code, nil
	case serverErr := <-serverErrCh:
		spin.StopWithMessage("✗ Callback server failed")
		if serverErr != nil {
			return "", fmt.Errorf("openai codex oauth: local callback server failed: %w", serverErr)
		}
		return "", fmt.Errorf("openai codex oauth: callback server stopped unexpectedly")
	case <-time.After(5 * time.Minute):
		spin.StopWithMessage("✗ Timed out waiting for authorization (5 min)")
		_ = openAICodexShutdownServer(server)
		return "", fmt.Errorf("openai codex oauth: timed out waiting for OAuth callback")
	}
}

func openAICodexBuildAuthorizeURL(state, challenge string) (string, error) {
	parsed, err := url.Parse(openAICodexAuthorize)
	if err != nil {
		return "", err
	}
	query := parsed.Query()
	query.Set("response_type", "code")
	query.Set("client_id", openAICodexClientID)
	query.Set("redirect_uri", openAICodexRedirectURI)
	query.Set("scope", openAICodexScopes)
	query.Set("state", state)
	query.Set("code_challenge", challenge)
	query.Set("code_challenge_method", "S256")
	query.Set("audience", openAICodexAudience)
	parsed.RawQuery = query.Encode()
	return parsed.String(), nil
}

func openAICodexSendCallback(ch chan<- openAICallbackResult, result openAICallbackResult) {
	select {
	case ch <- result:
	default:
	}
}

func openAICodexShutdownServer(server *http.Server) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

func openAICodexExchangeAuthorizationCode(code, verifier string) (*openAICodexTokenResponse, error) {
	values := url.Values{}
	values.Set("grant_type", "authorization_code")
	values.Set("client_id", openAICodexClientID)
	values.Set("code", code)
	values.Set("code_verifier", verifier)
	values.Set("redirect_uri", openAICodexRedirectURI)
	return openAICodexTokenRequest(values)
}

func openAICodexTokenRequest(values url.Values) (*openAICodexTokenResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, openAICodexTokenURL, strings.NewReader(values.Encode()))
	if err != nil {
		return nil, fmt.Errorf("openai codex oauth: failed to create token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	httpResp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("openai codex oauth: failed to exchange token: %w", err)
	}
	defer httpResp.Body.Close()

	var resp openAICodexTokenResponse
	if err := json.NewDecoder(httpResp.Body).Decode(&resp); err != nil {
		return nil, fmt.Errorf("openai codex oauth: failed to decode token response: %w", err)
	}

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		if resp.Error == "" {
			resp.Error = httpResp.Status
		}
		return nil, fmt.Errorf("openai codex oauth: token request failed: %s", resp.Error)
	}

	if resp.AccessToken == "" {
		return nil, fmt.Errorf("openai codex oauth: token response missing access_token")
	}

	return &resp, nil
}

func openAICodexExtractAccountID(accessToken string) string {
	parts := strings.Split(accessToken, ".")
	if len(parts) < 2 {
		return ""
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return ""
	}

	var claims openAIJWTClaims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return ""
	}

	return claims.Auth.ChatGPTAccountID
}
