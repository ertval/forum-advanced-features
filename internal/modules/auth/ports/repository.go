// OUTPUT PORT - Repository Interface
// Package ports defines the output ports (data access contracts) for the auth module.
// These interfaces define how the auth module persists and retrieves data.
package ports

import (
	"context"
	"forum/internal/modules/auth/domain"
)

// SessionRepository defines the data access contract for sessions.
// Implementations will provide concrete database operations.
type SessionRepository interface {
	// Create stores a new session in the repository.
	// Returns an error if the session cannot be created.
	Create(ctx context.Context, session *domain.Session) error

	// GetByToken retrieves a session by its token.
	// Returns ErrSessionNotFound if the session doesn't exist.
	GetByToken(ctx context.Context, token string) (*domain.Session, error)

	// GetByUserID retrieves all active sessions for a user.
	// Returns an empty slice if no sessions are found.
	GetByUserID(ctx context.Context, userID int) ([]*domain.Session, error)

	// Update updates an existing session in the repository.
	// Returns an error if the session doesn't exist or update fails.
	Update(ctx context.Context, session *domain.Session) error

	// Delete removes a session from the repository by its token.
	// Returns an error if the session doesn't exist or deletion fails.
	Delete(ctx context.Context, token string) error

	// DeleteByUserID removes all sessions for a user.
	// Used when a user logs out from all devices.
	DeleteByUserID(ctx context.Context, userID int) error

	// DeleteExpired removes all expired sessions from the repository.
	// This should be called periodically to clean up old sessions.
	DeleteExpired(ctx context.Context) error
}

// OAuthRepository defines the data access contract for OAuth accounts.
// Implementations will provide concrete database operations for OAuth persistence.
type OAuthRepository interface {
	// Create stores a new OAuth account in the repository.
	// Returns an error if the account cannot be created.
	Create(ctx context.Context, account *domain.OAuthAccount) error

	// GetByProviderUserID retrieves an OAuth account by provider and provider user ID.
	// Returns ErrOAuthAccountNotFound if the account doesn't exist.
	GetByProviderUserID(ctx context.Context, provider domain.OAuthProvider, providerUserID string) (*domain.OAuthAccount, error)

	// GetByUserID retrieves all OAuth accounts for a user.
	// Returns an empty slice if no accounts are found.
	GetByUserID(ctx context.Context, userID int) ([]*domain.OAuthAccount, error)

	// Update updates an existing OAuth account in the repository.
	// Returns an error if the account doesn't exist or update fails.
	Update(ctx context.Context, account *domain.OAuthAccount) error

	// Delete removes an OAuth account from the repository.
	// Returns an error if the account doesn't exist or deletion fails.
	Delete(ctx context.Context, publicID string) error

	// DeleteByUserID removes all OAuth accounts for a user.
	DeleteByUserID(ctx context.Context, userID int) error
}

// OAuthProvider defines the interface for OAuth provider operations.
// Implementations handle provider-specific authentication flows.
type OAuthProvider interface {
	// Name returns the provider name (e.g., "github", "google").
	Name() domain.OAuthProvider

	// AuthURL returns the OAuth authorization URL to redirect users to.
	// The state parameter is used for CSRF protection.
	AuthURL(state string) string

	// Exchange exchanges the authorization code for tokens and user info.
	// Returns user info and tokens, or an error if exchange fails.
	Exchange(ctx context.Context, code string) (*domain.OAuthUserInfo, string, string, error)

	// RefreshToken refreshes an expired access token using the refresh token.
	// Returns the new access token, new refresh token (if any), and expiration.
	RefreshToken(ctx context.Context, refreshToken string) (string, string, error)
}
