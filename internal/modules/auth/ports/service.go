// INPUT PORT - Service Interface
// Package ports defines the input ports (use cases) for the auth module.
// These interfaces define what the auth module can do from an external perspective.
package ports

import (
	"context"
	"forum/internal/modules/auth/domain"
)

// AuthService defines the authentication use cases.
// This is the primary interface for authentication operations.
type AuthService interface {
	// Register creates a new user account.
	// Returns the created user ID and session, or an error if registration fails.
	Register(ctx context.Context, email, username, password string) (userID int, session *domain.Session, err error)

	// Login authenticates a user with email and password.
	// Returns a session if authentication succeeds, or an error if it fails.
	Login(ctx context.Context, email, password string) (*domain.Session, error)

	// Logout invalidates the session with the given token.
	// Returns an error if the session doesn't exist or logout fails.
	Logout(ctx context.Context, sessionToken string) error

	// ValidateSession checks if a session token is valid and not expired.
	// Returns the session if valid, or an error if invalid/expired.
	ValidateSession(ctx context.Context, sessionToken string) (*domain.Session, error)

	// RefreshSession extends the expiration time of an existing session.
	// Returns the updated session or an error if refresh fails.
	RefreshSession(ctx context.Context, sessionToken string) (*domain.Session, error)

	// GetSession retrieves a session by its token.
	// Returns the session or an error if not found.
	GetSession(ctx context.Context, sessionToken string) (*domain.Session, error)

	// OAuth methods

	// LoginWithOAuth authenticates a user via OAuth provider.
	// Creates a new user if one doesn't exist for this OAuth account.
	// Returns the user ID and session, or an error if login fails.
	LoginWithOAuth(ctx context.Context, userInfo *domain.OAuthUserInfo) (userID int, session *domain.Session, err error)

	// LinkOAuthAccount links an OAuth account to an existing user.
	// Returns an error if the OAuth account is already linked or user doesn't exist.
	LinkOAuthAccount(ctx context.Context, userID int, userInfo *domain.OAuthUserInfo) error

	// UnlinkOAuthAccount removes an OAuth account from a user.
	// Returns an error if the account doesn't exist or unlink fails.
	UnlinkOAuthAccount(ctx context.Context, userID int, provider domain.OAuthProvider) error

	// GetLinkedOAuthAccounts retrieves all OAuth accounts linked to a user.
	// Returns an empty slice if no accounts are linked.
	GetLinkedOAuthAccounts(ctx context.Context, userID int) ([]*domain.OAuthAccount, error)

	// GetOAuthProvider retrieves a registered OAuth provider by name.
	// Returns the provider and true if found, or nil and false if not configured.
	GetOAuthProvider(name domain.OAuthProvider) (OAuthProvider, bool)
}
