package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

var (
	geminiClientID     = os.Getenv("GEMINI_OAUTH_CLIENT_ID")
	geminiClientSecret = os.Getenv("GEMINI_OAUTH_CLIENT_SECRET")
)

const (
	geminiAuthURL     = "https://accounts.google.com/o/oauth2/v2/auth"
	geminiTokenURL    = "https://oauth2.googleapis.com/token"
	geminiRedirectURI = "http://localhost:8085/oauth2callback"
	geminiScopes      = "https://www.googleapis.com/auth/cloud-platform https://www.googleapis.com/auth/userinfo.email https://www.googleapis.com/auth/userinfo.profile"
	geminiLoadURL     = "https://cloudcode-pa.googleapis.com/v1internal:loadCodeAssist"
	geminiOnboardURL  = "https://cloudcode-pa.googleapis.com/v1internal:onboardUser"
)

type GeminiProvider struct{}

type geminiTokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
	Error        string `json:"error"`
}

type geminiLoadCodeAssistResponse struct {
	ProjectID        string `json:"projectId"`
	CurrentProjectID string `json:"currentProjectId"`
	Project          struct {
		ID        string `json:"id"`
		ProjectID string `json:"projectId"`
	} `json:"project"`
}

type geminiCallbackResult struct {
	Code string
	Err  error
}

type geminiAPIKey struct {
	Token     string `json:"token"`
	ProjectID string `json:"projectId"`
}

func (GeminiProvider) ID() ProviderID {
	return ProviderGeminiCLI
}

func (GeminiProvider) DisplayName() string {
	return "Google Gemini CLI"
}

func (GeminiProvider) Login() (*AuthResult, error) {
	if geminiClientID == "" || geminiClientSecret == "" {
		return nil, fmt.Errorf("gemini oauth: GEMINI_OAUTH_CLIENT_ID and GEMINI_OAUTH_CLIENT_SECRET env vars must be set")
	}

	verifier, challenge, err := GeneratePKCE()
	if err != nil {
		return nil, fmt.Errorf("gemini oauth: failed to generate PKCE values: %w", err)
	}

	state, err := GenerateState()
	if err != nil {
		return nil, fmt.Errorf("gemini oauth: failed to generate state: %w", err)
	}

	code, err := geminiAuthorize(state, challenge)
	if err != nil {
		return nil, err
	}

	spin := NewSpinner("Exchanging authorization code...")
	spin.Start()

	resp, err := geminiExchangeAuthorizationCode(code, verifier)
	if err != nil {
		spin.StopWithMessage("✗ Token exchange failed")
		return nil, err
	}
	spin.Update("Discovering Gemini project...")

	projectID, discoverErr := geminiDiscoverProject(resp.AccessToken)
	if discoverErr != nil {
		spin.Update("Could not auto-discover project (continuing anyway)")
		time.Sleep(500 * time.Millisecond)
		projectID = ""
	}

	spin.StopWithMessage("✓ Authenticated with Google Gemini")

	apiKeyJSON, err := json.Marshal(geminiAPIKey{Token: resp.AccessToken, ProjectID: projectID})
	if err != nil {
		return nil, fmt.Errorf("gemini oauth: failed to build API key payload: %w", err)
	}

	cred := Credential{
		Refresh:   resp.RefreshToken,
		Access:    resp.AccessToken,
		Expires:   time.Now().Add(time.Duration(resp.ExpiresIn) * time.Second).UnixMilli(),
		ProjectID: projectID,
	}

	return &AuthResult{
		ProviderID: ProviderGeminiCLI,
		Credential: cred,
		APIKey:     string(apiKeyJSON),
	}, nil
}

func (GeminiProvider) Refresh(cred Credential) (*AuthResult, error) {
	if geminiClientID == "" || geminiClientSecret == "" {
		return nil, fmt.Errorf("gemini oauth: GEMINI_OAUTH_CLIENT_ID and GEMINI_OAUTH_CLIENT_SECRET env vars must be set")
	}
	if cred.Refresh == "" {
		return nil, fmt.Errorf("gemini oauth: missing refresh token")
	}

	values := url.Values{}
	values.Set("client_id", geminiClientID)
	values.Set("client_secret", geminiClientSecret)
	values.Set("refresh_token", cred.Refresh)
	values.Set("grant_type", "refresh_token")

	resp, err := geminiTokenRequest(values)
	if err != nil {
		return nil, err
	}

	refreshToken := resp.RefreshToken
	if refreshToken == "" {
		refreshToken = cred.Refresh
	}

	projectID := cred.ProjectID
	if projectID == "" {
		discovered, discoverErr := geminiDiscoverProject(resp.AccessToken)
		if discoverErr != nil {
			fmt.Fprintf(os.Stderr, "Unable to auto-discover Gemini project: %v\n", discoverErr)
		} else {
			projectID = discovered
		}
	}

	apiKeyJSON, err := json.Marshal(geminiAPIKey{Token: resp.AccessToken, ProjectID: projectID})
	if err != nil {
		return nil, fmt.Errorf("gemini oauth: failed to build API key payload: %w", err)
	}

	updated := Credential{
		Refresh:   refreshToken,
		Access:    resp.AccessToken,
		Expires:   time.Now().Add(time.Duration(resp.ExpiresIn) * time.Second).UnixMilli(),
		ProjectID: projectID,
	}

	return &AuthResult{
		ProviderID: ProviderGeminiCLI,
		Credential: updated,
		APIKey:     string(apiKeyJSON),
	}, nil
}

func geminiAuthorize(state, challenge string) (string, error) {
	callbackCh := make(chan geminiCallbackResult, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("/oauth2callback", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if query.Get("state") != state {
			http.Error(w, "state mismatch", http.StatusBadRequest)
			return
		}
		code := strings.TrimSpace(query.Get("code"))
		if code == "" {
			http.Error(w, "missing code", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte("<html><body><h1>Authentication complete</h1><p>You can close this window.</p></body></html>"))
		geminiSendCallbackResult(callbackCh, geminiCallbackResult{Code: code})
	})

	server := &http.Server{
		Addr:    "localhost:8085",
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

	authURL, err := geminiBuildAuthorizeURL(state, challenge)
	if err != nil {
		_ = geminiShutdownServer(server)
		return "", fmt.Errorf("gemini oauth: failed to build authorize URL: %w", err)
	}

	fmt.Fprintf(os.Stdout, "\n  Opening browser for Google Gemini CLI authorization...\n")
	if err := OpenBrowser(authURL); err != nil {
		fmt.Fprintf(os.Stderr, "  Unable to open browser automatically: %v\n", err)
		fmt.Fprintf(os.Stdout, "  Open this URL manually:\n  %s\n", authURL)
	}

	spin := NewSpinner("Waiting for you to authorize in browser...")
	spin.Start()

	select {
	case cb := <-callbackCh:
		spin.Stop()
		_ = geminiShutdownServer(server)
		if cb.Err != nil {
			return "", cb.Err
		}
		return cb.Code, nil
	case serverErr := <-serverErrCh:
		spin.StopWithMessage("✗ Callback server failed")
		if serverErr != nil {
			return "", fmt.Errorf("gemini oauth: local callback server failed: %w", serverErr)
		}
		return "", fmt.Errorf("gemini oauth: callback server stopped unexpectedly")
	case <-time.After(5 * time.Minute):
		spin.StopWithMessage("✗ Timed out waiting for authorization (5 min)")
		_ = geminiShutdownServer(server)
		return "", fmt.Errorf("gemini oauth: timed out waiting for OAuth callback")
	}
}

func geminiBuildAuthorizeURL(state, challenge string) (string, error) {
	parsed, err := url.Parse(geminiAuthURL)
	if err != nil {
		return "", err
	}
	query := parsed.Query()
	query.Set("client_id", geminiClientID)
	query.Set("redirect_uri", geminiRedirectURI)
	query.Set("response_type", "code")
	query.Set("scope", geminiScopes)
	query.Set("state", state)
	query.Set("code_challenge", challenge)
	query.Set("code_challenge_method", "S256")
	query.Set("access_type", "offline")
	query.Set("prompt", "consent")
	parsed.RawQuery = query.Encode()
	return parsed.String(), nil
}

func geminiSendCallbackResult(ch chan<- geminiCallbackResult, result geminiCallbackResult) {
	select {
	case ch <- result:
	default:
	}
}

func geminiShutdownServer(server *http.Server) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

func geminiExchangeAuthorizationCode(code, verifier string) (*geminiTokenResponse, error) {
	values := url.Values{}
	values.Set("client_id", geminiClientID)
	values.Set("client_secret", geminiClientSecret)
	values.Set("code", code)
	values.Set("grant_type", "authorization_code")
	values.Set("redirect_uri", geminiRedirectURI)
	values.Set("code_verifier", verifier)
	return geminiTokenRequest(values)
}

func geminiTokenRequest(values url.Values) (*geminiTokenResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, geminiTokenURL, strings.NewReader(values.Encode()))
	if err != nil {
		return nil, fmt.Errorf("gemini oauth: failed to create token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	httpResp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("gemini oauth: failed to exchange token: %w", err)
	}
	defer httpResp.Body.Close()

	var resp geminiTokenResponse
	if err := json.NewDecoder(httpResp.Body).Decode(&resp); err != nil {
		return nil, fmt.Errorf("gemini oauth: failed to decode token response: %w", err)
	}

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		if resp.Error == "" {
			resp.Error = httpResp.Status
		}
		return nil, fmt.Errorf("gemini oauth: token request failed: %s", resp.Error)
	}

	if resp.AccessToken == "" {
		return nil, fmt.Errorf("gemini oauth: token response missing access_token")
	}

	return &resp, nil
}

func geminiDiscoverProject(accessToken string) (string, error) {
	projectID, err := geminiLoadProjectID(accessToken)
	if err == nil {
		return projectID, nil
	}

	if onboardErr := geminiOnboard(accessToken); onboardErr != nil {
		return "", fmt.Errorf("gemini oauth: onboarding failed after project discovery failure: %w", onboardErr)
	}

	projectID, retryErr := geminiLoadProjectID(accessToken)
	if retryErr != nil {
		return "", fmt.Errorf("gemini oauth: failed to discover project after onboarding: %w", retryErr)
	}

	return projectID, nil
}

func geminiLoadProjectID(accessToken string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, geminiLoadURL, bytes.NewBufferString("{}"))
	if err != nil {
		return "", fmt.Errorf("gemini oauth: failed to create loadCodeAssist request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")

	httpResp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("gemini oauth: loadCodeAssist request failed: %w", err)
	}
	defer httpResp.Body.Close()

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return "", fmt.Errorf("gemini oauth: loadCodeAssist failed with status %s", httpResp.Status)
	}

	var resp geminiLoadCodeAssistResponse
	if err := json.NewDecoder(httpResp.Body).Decode(&resp); err != nil {
		return "", fmt.Errorf("gemini oauth: failed to decode loadCodeAssist response: %w", err)
	}

	if resp.ProjectID != "" {
		return resp.ProjectID, nil
	}
	if resp.CurrentProjectID != "" {
		return resp.CurrentProjectID, nil
	}
	if resp.Project.ProjectID != "" {
		return resp.Project.ProjectID, nil
	}
	if resp.Project.ID != "" {
		return resp.Project.ID, nil
	}

	return "", nil
}

func geminiOnboard(accessToken string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, geminiOnboardURL, bytes.NewBufferString("{}"))
	if err != nil {
		return fmt.Errorf("gemini oauth: failed to create onboarding request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")

	httpResp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("gemini oauth: onboarding request failed: %w", err)
	}
	defer httpResp.Body.Close()

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return fmt.Errorf("gemini oauth: onboarding failed with status %s", httpResp.Status)
	}

	return nil
}
