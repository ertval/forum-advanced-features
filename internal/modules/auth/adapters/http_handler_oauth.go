// INPUT ADAPTER - HTTP OAuth Handler
// Package adapters implements the HTTP handlers for OAuth authentication endpoints.
// This adapter handles OAuth callback and authorization flows.
package adapters

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"

	authDomain "forum/internal/modules/auth/domain"
	authPorts "forum/internal/modules/auth/ports"
	platformErrors "forum/internal/platform/errors"
	"forum/internal/modules/shared/adapters/httpjson"
)

// OAuthStateKey is the context key for OAuth state parameter.
type OAuthStateKey string

const (
	oauthStateCookieName = "oauth_state"
)

// RegisterOAuthRoutes registers OAuth-related routes.
func (h *HTTPHandler) RegisterOAuthRoutes(router *http.ServeMux) {
	// OAuth initiation endpoints (start the flow - sets state cookie, redirects to provider)
	router.HandleFunc("GET /oauth/github", h.StartGitHubOAuthPage)
	router.HandleFunc("GET /oauth/google", h.StartGoogleOAuthPage)

	// OAuth callback endpoints (handle callback from provider - page flow)
	router.HandleFunc("GET /oauth/github/callback", h.GitHubCallbackPage)
	router.HandleFunc("GET /oauth/google/callback", h.GoogleCallbackPage)

	// OAuth API endpoints (for API clients - returns JSON)
	router.HandleFunc("GET /api/auth/oauth/github", h.StartGitHubOAuth)
	router.HandleFunc("GET /api/auth/oauth/google", h.StartGoogleOAuth)
	router.HandleFunc("GET /api/auth/oauth/github/callback", h.GitHubCallbackAPI)
	router.HandleFunc("GET /api/auth/oauth/google/callback", h.GoogleCallbackAPI)

	// OAuth management endpoints (require auth)
	authMiddleware := h.middlewareProvider.RequireAuth()
	router.Handle("POST /api/auth/oauth/unlink", authMiddleware(http.HandlerFunc(h.UnlinkOAuthAPI)))
	router.Handle("GET /api/auth/oauth/linked", authMiddleware(http.HandlerFunc(h.GetLinkedOAuthAccountsAPI)))
}

// generateState generates a cryptographically secure random state parameter.
func generateState() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// StartGitHubOAuth initiates the GitHub OAuth flow (API version - returns JSON).
func (h *HTTPHandler) StartGitHubOAuth(w http.ResponseWriter, r *http.Request) {
	h.startOAuthFlow(w, r, authDomain.ProviderGitHub, false)
}

// StartGoogleOAuth initiates the Google OAuth flow (API version - returns JSON).
func (h *HTTPHandler) StartGoogleOAuth(w http.ResponseWriter, r *http.Request) {
	h.startOAuthFlow(w, r, authDomain.ProviderGoogle, false)
}

// StartGitHubOAuthPage initiates the GitHub OAuth flow (page version - redirects).
func (h *HTTPHandler) StartGitHubOAuthPage(w http.ResponseWriter, r *http.Request) {
	h.startOAuthFlow(w, r, authDomain.ProviderGitHub, true)
}

// StartGoogleOAuthPage initiates the Google OAuth flow (page version - redirects).
func (h *HTTPHandler) StartGoogleOAuthPage(w http.ResponseWriter, r *http.Request) {
	h.startOAuthFlow(w, r, authDomain.ProviderGoogle, true)
}

// startOAuthFlow initiates the OAuth flow for a provider.
// If isPage is true, redirects to provider. If false, returns JSON error.
func (h *HTTPHandler) startOAuthFlow(w http.ResponseWriter, r *http.Request, providerName authDomain.OAuthProvider, isPage bool) {
	// Try to get OAuth provider using the interface method
	oauthProvider, ok := h.getOAuthProvider(providerName)
	if !ok {
		if isPage {
			http.Redirect(w, r, "/login?error=OAuth+provider+not+configured", http.StatusSeeOther)
		} else {
			platformErrors.WriteErrorJSON(w, http.StatusInternalServerError, providerName.String()+" OAuth not configured")
		}
		return
	}

	// Generate state parameter for CSRF protection
	state, err := generateState()
	if err != nil {
		if isPage {
			http.Redirect(w, r, "/login?error=Failed+to+generate+state", http.StatusSeeOther)
		} else {
			platformErrors.WriteErrorJSON(w, http.StatusInternalServerError, "Failed to generate state")
		}
		return
	}

	// Store state in cookie (will be validated in callback)
	callbackPath := "/oauth/" + strings.ToLower(string(providerName)) + "/callback"
	http.SetCookie(w, &http.Cookie{
		Name:     oauthStateCookieName,
		Value:    state,
		Path:     callbackPath,
		MaxAge:   600, // 10 minutes
		HttpOnly: true,
		Secure:   h.secureCookies,
		SameSite: http.SameSiteLaxMode,
	})

	// Redirect to provider
	authURL := oauthProvider.AuthURL(state)
	http.Redirect(w, r, authURL, http.StatusTemporaryRedirect)
}

// getOAuthProvider retrieves an OAuth provider by name.
// Returns nil, false if OAuth is not configured or provider doesn't exist.
func (h *HTTPHandler) getOAuthProvider(providerName authDomain.OAuthProvider) (authPorts.OAuthProvider, bool) {
	// Try type assertion to access GetOAuthProvider method
	type oauthProviderGetter interface {
		GetOAuthProvider(authDomain.OAuthProvider) (authPorts.OAuthProvider, bool)
	}
	
	getter, ok := h.authService.(oauthProviderGetter)
	if !ok {
		// AuthService doesn't implement GetOAuthProvider
		return nil, false
	}
	
	provider, ok := getter.GetOAuthProvider(providerName)
	if !ok {
		// Provider not registered
		return nil, false
	}
	
	return provider, true
}

// GitHubCallbackAPI handles the GitHub OAuth callback.
func (h *HTTPHandler) GitHubCallbackAPI(w http.ResponseWriter, r *http.Request) {
	h.handleOAuthCallback(w, r, authDomain.ProviderGitHub)
}

// GoogleCallbackAPI handles the Google OAuth callback.
func (h *HTTPHandler) GoogleCallbackAPI(w http.ResponseWriter, r *http.Request) {
	h.handleOAuthCallback(w, r, authDomain.ProviderGoogle)
}

// handleOAuthCallback processes OAuth callback from provider.
func (h *HTTPHandler) handleOAuthCallback(w http.ResponseWriter, r *http.Request, providerName authDomain.OAuthProvider) {
	// Get state from cookie
	stateCookie, err := r.Cookie(oauthStateCookieName)
	if err != nil || stateCookie.Value == "" {
		platformErrors.WriteErrorJSON(w, http.StatusBadRequest, "Missing state parameter")
		return
	}

	// Get state from query params
	queryState := r.URL.Query().Get("state")
	if queryState == "" {
		platformErrors.WriteErrorJSON(w, http.StatusBadRequest, "Missing state parameter")
		return
	}

	// Validate state (CSRF protection)
	if stateCookie.Value != queryState {
		platformErrors.WriteErrorJSON(w, http.StatusBadRequest, "Invalid state parameter")
		return
	}

	// Clear state cookie
	http.SetCookie(w, &http.Cookie{
		Name:     oauthStateCookieName,
		Value:    "",
		Path:     "/api/auth/oauth/" + strings.ToLower(string(providerName)) + "/callback",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.secureCookies,
		SameSite: http.SameSiteLaxMode,
	})

	// Check for error from provider
	if errParam := r.URL.Query().Get("error"); errParam != "" {
		platformErrors.WriteErrorJSON(w, http.StatusBadRequest, "OAuth error: "+errParam)
		return
	}

	// Get authorization code
	code := r.URL.Query().Get("code")
	if code == "" {
		platformErrors.WriteErrorJSON(w, http.StatusBadRequest, "Missing authorization code")
		return
	}

	// Get provider
	providerGetter, ok := h.authService.(interface{ GetOAuthProvider(authDomain.OAuthProvider) (authPorts.OAuthProvider, bool) })
	if !ok {
		platformErrors.WriteErrorJSON(w, http.StatusInternalServerError, "OAuth not configured")
		return
	}

	provider, ok := providerGetter.GetOAuthProvider(providerName)
	if !ok {
		platformErrors.WriteErrorJSON(w, http.StatusInternalServerError, "OAuth provider not configured")
		return
	}

	// Exchange code for tokens and user info
	userInfo, accessToken, refreshToken, err := provider.Exchange(r.Context(), code)
	if err != nil {
		platformErrors.WriteErrorJSON(w, http.StatusInternalServerError, "Failed to exchange code: "+err.Error())
		return
	}
	_ = accessToken  // Could store in OAuth account
	_ = refreshToken // Could store in OAuth account

	// Login with OAuth (creates user if doesn't exist)
	loginService, ok := h.authService.(interface{ LoginWithOAuth(ctx context.Context, userInfo *authDomain.OAuthUserInfo) (int, *authDomain.Session, error) })
	if !ok {
		platformErrors.WriteErrorJSON(w, http.StatusInternalServerError, "OAuth login not configured")
		return
	}

	userID, session, err := loginService.LoginWithOAuth(r.Context(), userInfo)
	if err != nil {
		if errors.Is(err, authDomain.ErrOAuthEmailConflict) {
			platformErrors.WriteErrorJSON(w, http.StatusConflict, "Email is already registered. Please login with your existing credentials.")
			return
		}
		platformErrors.WriteErrorJSON(w, http.StatusInternalServerError, "Failed to login with OAuth")
		return
	}

	// Fetch user details
	user, err := h.userService.GetByID(r.Context(), userID)
	if err != nil {
		platformErrors.WriteErrorJSON(w, http.StatusInternalServerError, "Failed to retrieve user information")
		return
	}

	// Set session cookie
	http.SetCookie(w, &http.Cookie{
		Name:     h.cookieName,
		Value:    session.Token,
		Path:     "/",
		Expires:  session.ExpiresAt,
		HttpOnly: true,
		Secure:   h.secureCookies,
		SameSite: http.SameSiteLaxMode,
	})

	// Return success response
	resp := struct {
		ID       string `json:"id"`
		UserID   string `json:"user_id"`
		Email    string `json:"email"`
		Username string `json:"username"`
		Message  string `json:"message"`
	}{
		ID:       user.PublicID,
		UserID:   user.PublicID,
		Email:    user.Email,
		Username: user.Username,
		Message:  "Login successful",
	}

	httpjson.WriteJSON(w, http.StatusOK, resp)
}

// GitHubCallbackPage handles the GitHub OAuth callback for page-based flow.
func (h *HTTPHandler) GitHubCallbackPage(w http.ResponseWriter, r *http.Request) {
	h.handleOAuthCallbackPage(w, r, authDomain.ProviderGitHub)
}

// GoogleCallbackPage handles the Google OAuth callback for page-based flow.
func (h *HTTPHandler) GoogleCallbackPage(w http.ResponseWriter, r *http.Request) {
	h.handleOAuthCallbackPage(w, r, authDomain.ProviderGoogle)
}

// handleOAuthCallbackPage processes OAuth callback and redirects to home page.
func (h *HTTPHandler) handleOAuthCallbackPage(w http.ResponseWriter, r *http.Request, providerName authDomain.OAuthProvider) {
	// Get state from cookie
	stateCookie, err := r.Cookie(oauthStateCookieName)
	if err != nil || stateCookie.Value == "" {
		http.Redirect(w, r, "/login?error=Missing+state+parameter", http.StatusSeeOther)
		return
	}

	// Get state from query params
	queryState := r.URL.Query().Get("state")
	if queryState == "" {
		http.Redirect(w, r, "/login?error=Missing+state+parameter", http.StatusSeeOther)
		return
	}

	// Validate state (CSRF protection)
	if stateCookie.Value != queryState {
		http.Redirect(w, r, "/login?error=Invalid+state+parameter", http.StatusSeeOther)
		return
	}

	// Clear state cookie
	http.SetCookie(w, &http.Cookie{
		Name:     oauthStateCookieName,
		Value:    "",
		Path:     "/oauth/" + strings.ToLower(string(providerName)) + "/callback",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.secureCookies,
		SameSite: http.SameSiteLaxMode,
	})

	// Check for error from provider
	if errParam := r.URL.Query().Get("error"); errParam != "" {
		http.Redirect(w, r, "/login?error="+errParam, http.StatusSeeOther)
		return
	}

	// Get authorization code
	code := r.URL.Query().Get("code")
	if code == "" {
		http.Redirect(w, r, "/login?error=Missing+authorization+code", http.StatusSeeOther)
		return
	}

	// Get provider
	providerGetter, ok := h.authService.(interface{ GetOAuthProvider(authDomain.OAuthProvider) (authPorts.OAuthProvider, bool) })
	if !ok {
		http.Redirect(w, r, "/login?error=OAuth+not+configured", http.StatusSeeOther)
		return
	}

	provider, ok := providerGetter.GetOAuthProvider(providerName)
	if !ok {
		http.Redirect(w, r, "/login?error=OAuth+provider+not+configured", http.StatusSeeOther)
		return
	}

	// Exchange code for tokens and user info
	userInfo, accessToken, refreshToken, err := provider.Exchange(r.Context(), code)
	if err != nil {
		http.Redirect(w, r, "/login?error=Failed+to+exchange+code", http.StatusSeeOther)
		return
	}
	_ = accessToken
	_ = refreshToken

	// Login with OAuth (creates user if doesn't exist)
	loginService, ok := h.authService.(interface{ LoginWithOAuth(ctx context.Context, userInfo *authDomain.OAuthUserInfo) (int, *authDomain.Session, error) })
	if !ok {
		http.Redirect(w, r, "/login?error=OAuth+login+not+configured", http.StatusSeeOther)
		return
	}

	userID, session, err := loginService.LoginWithOAuth(r.Context(), userInfo)
	if err != nil {
		if errors.Is(err, authDomain.ErrOAuthEmailConflict) {
			http.Redirect(w, r, "/login?error=Email+already+registered", http.StatusSeeOther)
			return
		}
		http.Redirect(w, r, "/login?error=Login+failed", http.StatusSeeOther)
		return
	}
	_ = userID // User ID is used implicitly via session cookie

	// Set session cookie
	http.SetCookie(w, &http.Cookie{
		Name:     h.cookieName,
		Value:    session.Token,
		Path:     "/",
		Expires:  session.ExpiresAt,
		HttpOnly: true,
		Secure:   h.secureCookies,
		SameSite: http.SameSiteLaxMode,
	})

	// Redirect to home page on success
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// UnlinkOAuthAPI unlinks an OAuth account from the user.
func (h *HTTPHandler) UnlinkOAuthAPI(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Provider string `json:"provider"`
	}

	if err := httpjson.ParseJSON(r, &req); err != nil {
		platformErrors.WriteErrorJSON(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	provider := authDomain.OAuthProvider(req.Provider)
	if !provider.IsValid() {
		platformErrors.WriteErrorJSON(w, http.StatusBadRequest, "Invalid provider")
		return
	}

	// Get current user
	publicID, _ := h.GetCurrentUser(r)
	if publicID == "" {
		platformErrors.WriteErrorJSON(w, http.StatusUnauthorized, "Not authenticated")
		return
	}

	// Get user by public ID
	user, err := h.userService.GetByPublicID(r.Context(), publicID)
	if err != nil {
		platformErrors.WriteErrorJSON(w, http.StatusNotFound, "User not found")
		return
	}

	// Unlink OAuth account
	unlinkService, ok := h.authService.(interface{ UnlinkOAuthAccount(ctx context.Context, userID int, provider authDomain.OAuthProvider) error })
	if !ok {
		platformErrors.WriteErrorJSON(w, http.StatusInternalServerError, "OAuth unlink not configured")
		return
	}

	err = unlinkService.UnlinkOAuthAccount(r.Context(), user.ID, provider)
	if err != nil {
		if errors.Is(err, authDomain.ErrOAuthAccountNotFound) {
			platformErrors.WriteErrorJSON(w, http.StatusNotFound, "OAuth account not linked")
			return
		}
		platformErrors.WriteErrorJSON(w, http.StatusInternalServerError, "Failed to unlink OAuth account")
		return
	}

	httpjson.WriteJSON(w, http.StatusOK, struct {
		Message string `json:"message"`
	}{
		Message: "OAuth account unlinked successfully",
	})
}

// GetLinkedOAuthAccountsAPI retrieves linked OAuth accounts for the user.
func (h *HTTPHandler) GetLinkedOAuthAccountsAPI(w http.ResponseWriter, r *http.Request) {
	// Get current user
	publicID, _ := h.GetCurrentUser(r)
	if publicID == "" {
		platformErrors.WriteErrorJSON(w, http.StatusUnauthorized, "Not authenticated")
		return
	}

	// Get user by public ID
	user, err := h.userService.GetByPublicID(r.Context(), publicID)
	if err != nil {
		platformErrors.WriteErrorJSON(w, http.StatusNotFound, "User not found")
		return
	}

	// Get linked accounts
	getService, ok := h.authService.(interface{ GetLinkedOAuthAccounts(ctx context.Context, userID int) ([]*authDomain.OAuthAccount, error) })
	if !ok {
		platformErrors.WriteErrorJSON(w, http.StatusInternalServerError, "OAuth not configured")
		return
	}

	accounts, err := getService.GetLinkedOAuthAccounts(r.Context(), user.ID)
	if err != nil {
		platformErrors.WriteErrorJSON(w, http.StatusInternalServerError, "Failed to get linked accounts")
		return
	}

	// Transform to response format
	resp := make([]struct {
		Provider string `json:"provider"`
		Username string `json:"username"`
		Email    string `json:"email"`
	}, len(accounts))

	for i, account := range accounts {
		resp[i] = struct {
			Provider string `json:"provider"`
			Username string `json:"username"`
			Email    string `json:"email"`
		}{
			Provider: string(account.Provider),
			Username: account.Username,
			Email:    account.Email,
		}
	}

	httpjson.WriteJSON(w, http.StatusOK, struct {
		Accounts []struct {
			Provider string `json:"provider"`
			Username string `json:"username"`
			Email    string `json:"email"`
		} `json:"accounts"`
	}{
		Accounts: resp,
	})
}
