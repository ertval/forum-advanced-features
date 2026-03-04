// OUTPUT ADAPTER - OAuth Provider
// Package adapters implements OAuth provider clients for GitHub and Google.
// This file contains the base provider structure and shared utilities.
package adapters

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"forum/internal/modules/auth/domain"
)

// baseOAuthProvider provides common OAuth functionality.
type baseOAuthProvider struct {
	name         domain.OAuthProvider
	clientID     string
	clientSecret string
	redirectURL  string
	httpClient   *http.Client
}

// newBaseOAuthProvider creates a base OAuth provider.
func newBaseOAuthProvider(name domain.OAuthProvider, clientID, clientSecret, redirectURL string) baseOAuthProvider {
	return baseOAuthProvider{
		name:         name,
		clientID:     clientID,
		clientSecret: clientSecret,
		redirectURL:  redirectURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Name returns the provider name.
func (p *baseOAuthProvider) Name() domain.OAuthProvider {
	return p.name
}

// GitHubProvider implements OAuth for GitHub.
type GitHubProvider struct {
	baseOAuthProvider
}

// NewGitHubProvider creates a new GitHub OAuth provider.
func NewGitHubProvider(clientID, clientSecret, redirectURL string) *GitHubProvider {
	base := newBaseOAuthProvider(domain.ProviderGitHub, clientID, clientSecret, redirectURL)
	return &GitHubProvider{baseOAuthProvider: base}
}

// AuthURL returns the GitHub OAuth authorization URL.
func (p *GitHubProvider) AuthURL(state string) string {
	params := url.Values{}
	params.Set("client_id", p.clientID)
	params.Set("redirect_uri", p.redirectURL)
	params.Set("state", state)
	params.Set("scope", "user:email") // Request email access

	return fmt.Sprintf("https://github.com/login/oauth/authorize?%s", params.Encode())
}

// GitHubTokenResponse represents the token response from GitHub.
type GitHubTokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	Scope       string `json:"scope"`
}

// GitHubUserResponse represents the user info response from GitHub.
type GitHubUserResponse struct {
	Login     string `json:"login"`
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	AvatarURL string `json:"avatar_url"`
}

// GitHubEmailResponse represents an email from GitHub emails endpoint.
type GitHubEmailResponse struct {
	Email    string `json:"email"`
	Primary  bool   `json:"primary"`
	Verified bool   `json:"verified"`
}

// Exchange exchanges the authorization code for tokens and user info.
func (p *GitHubProvider) Exchange(ctx context.Context, code string) (*domain.OAuthUserInfo, string, string, error) {
	// 1. Exchange code for access token
	tokenURL := "https://github.com/login/oauth/access_token"
	resp, err := p.httpClient.PostForm(tokenURL, url.Values{
		"client_id":     {p.clientID},
		"client_secret": {p.clientSecret},
		"code":          {code},
		"redirect_uri":  {p.redirectURL},
	})
	if err != nil {
		return nil, "", "", fmt.Errorf("failed to exchange code: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, "", "", fmt.Errorf("GitHub returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", "", fmt.Errorf("failed to read response: %w", err)
	}

	// GitHub returns URL-encoded response, not JSON
	values, err := url.ParseQuery(string(body))
	if err != nil {
		return nil, "", "", fmt.Errorf("failed to parse response: %w", err)
	}

	accessToken := values.Get("access_token")
	if accessToken == "" {
		return nil, "", "", fmt.Errorf("no access token in response")
	}

	// 2. Get user info
	userInfo, err := p.getGitHubUserInfo(ctx, accessToken)
	if err != nil {
		return nil, "", "", err
	}

	return userInfo, accessToken, "", nil // GitHub tokens don't expire (no refresh token)
}

// getGitHubUserInfo fetches user info from GitHub API.
func (p *GitHubProvider) getGitHubUserInfo(ctx context.Context, accessToken string) (*domain.OAuthUserInfo, error) {
	// Get basic user info
	req, err := http.NewRequestWithContext(ctx, "GET", "https://api.github.com/user", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/vnd.github.v3+json")

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API returned status %d", resp.StatusCode)
	}

	var user GitHubUserResponse
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, err
	}

	// If email is not provided, get it from emails endpoint
	email := user.Email
	if email == "" {
		email, _ = p.getPrimaryGitHubEmail(ctx, accessToken)
	}

	username := user.Name
	if username == "" {
		username = user.Login
	}

	return &domain.OAuthUserInfo{
		ProviderUserID: fmt.Sprintf("github:%d", user.ID),
		Email:          email,
		Username:       username,
		AvatarURL:      user.AvatarURL,
		Provider:       domain.ProviderGitHub,
	}, nil
}

// getPrimaryGitHubEmail fetches the primary email from GitHub API.
func (p *GitHubProvider) getPrimaryGitHubEmail(ctx context.Context, accessToken string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", "https://api.github.com/user/emails", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/vnd.github.v3+json")

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GitHub API returned status %d", resp.StatusCode)
	}

	var emails []GitHubEmailResponse
	if err := json.NewDecoder(resp.Body).Decode(&emails); err != nil {
		return "", err
	}

	for _, e := range emails {
		if e.Primary && e.Verified {
			return e.Email, nil
		}
	}

	// Return first verified email if no primary
	for _, e := range emails {
		if e.Verified {
			return e.Email, nil
		}
	}

	return "", nil // No verified email found
}

// RefreshToken is not needed for GitHub (tokens don't expire).
func (p *GitHubProvider) RefreshToken(ctx context.Context, refreshToken string) (string, string, error) {
	return "", "", fmt.Errorf("GitHub does not support token refresh")
}

// =============================================================================
// Google Provider
// =============================================================================

// GoogleProvider implements OAuth for Google.
type GoogleProvider struct {
	baseOAuthProvider
}

// NewGoogleProvider creates a new Google OAuth provider.
func NewGoogleProvider(clientID, clientSecret, redirectURL string) *GoogleProvider {
	base := newBaseOAuthProvider(domain.ProviderGoogle, clientID, clientSecret, redirectURL)
	return &GoogleProvider{baseOAuthProvider: base}
}

// AuthURL returns the Google OAuth authorization URL.
func (p *GoogleProvider) AuthURL(state string) string {
	params := url.Values{}
	params.Set("client_id", p.clientID)
	params.Set("redirect_uri", p.redirectURL)
	params.Set("state", state)
	params.Set("response_type", "code")
	params.Set("scope", "email profile") // Request email and profile
	params.Set("access_type", "offline") // Request refresh token
	params.Set("prompt", "consent")      // Always show consent screen

	return fmt.Sprintf("https://accounts.google.com/o/oauth2/v2/auth?%s", params.Encode())
}

// GoogleTokenResponse represents the token response from Google.
type GoogleTokenResponse struct {
	AccessToken  string `json:"access_token"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	Scope        string `json:"scope"`
	TokenType    string `json:"token_type"`
	IDToken      string `json:"id_token"`
}

// GoogleUserInfoResponse represents the user info response from Google.
type GoogleUserInfoResponse struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	GivenName string `json:"given_name"`
	FamilyName string `json:"family_name"`
	Picture   string `json:"picture"`
}

// Exchange exchanges the authorization code for tokens and user info.
func (p *GoogleProvider) Exchange(ctx context.Context, code string) (*domain.OAuthUserInfo, string, string, error) {
	// 1. Exchange code for access token
	tokenURL := "https://oauth2.googleapis.com/token"
	resp, err := p.httpClient.PostForm(tokenURL, url.Values{
		"client_id":     {p.clientID},
		"client_secret": {p.clientSecret},
		"code":          {code},
		"redirect_uri":  {p.redirectURL},
		"grant_type":    {"authorization_code"},
	})
	if err != nil {
		return nil, "", "", fmt.Errorf("failed to exchange code: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, "", "", fmt.Errorf("Google returned status %d", resp.StatusCode)
	}

	var tokenResp GoogleTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return nil, "", "", err
	}

	// 2. Get user info using access token
	userInfo, err := p.getGoogleUserInfo(ctx, tokenResp.AccessToken)
	if err != nil {
		return nil, "", "", err
	}

	// Calculate expiration time
	expiresAt := time.Now().Add(time.Duration(tokenResp.ExpiresIn) * time.Second)
	_ = expiresAt // Could be stored if needed

	return userInfo, tokenResp.AccessToken, tokenResp.RefreshToken, nil
}

// getGoogleUserInfo fetches user info from Google API.
func (p *GoogleProvider) getGoogleUserInfo(ctx context.Context, accessToken string) (*domain.OAuthUserInfo, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", "https://www.googleapis.com/oauth2/v2/userinfo", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Google API returned status %d", resp.StatusCode)
	}

	var user GoogleUserInfoResponse
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, err
	}

	return &domain.OAuthUserInfo{
		ProviderUserID: "google:" + user.ID,
		Email:          user.Email,
		Username:       user.Name,
		AvatarURL:      user.Picture,
		Provider:       domain.ProviderGoogle,
	}, nil
}

// RefreshToken refreshes an expired access token using the refresh token.
func (p *GoogleProvider) RefreshToken(ctx context.Context, refreshToken string) (string, string, error) {
	tokenURL := "https://oauth2.googleapis.com/token"
	resp, err := p.httpClient.PostForm(tokenURL, url.Values{
		"client_id":     {p.clientID},
		"client_secret": {p.clientSecret},
		"refresh_token": {refreshToken},
		"grant_type":    {"refresh_token"},
	})
	if err != nil {
		return "", "", fmt.Errorf("failed to refresh token: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("Google returned status %d", resp.StatusCode)
	}

	var tokenResp GoogleTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return "", "", err
	}

	return tokenResp.AccessToken, tokenResp.RefreshToken, nil
}
