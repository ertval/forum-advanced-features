// Package domain contains the core business entities for the auth module.
// This file defines OAuth account entities for third-party authentication.
package domain

import (
	"time"
)

// OAuthProvider represents a supported OAuth provider.
type OAuthProvider string

const (
	// ProviderGitHub represents GitHub OAuth.
	ProviderGitHub OAuthProvider = "github"
	// ProviderGoogle represents Google OAuth.
	ProviderGoogle OAuthProvider = "google"
)

// IsValid checks if the provider is supported.
func (p OAuthProvider) IsValid() bool {
	switch p {
	case ProviderGitHub, ProviderGoogle:
		return true
	}
	return false
}

// String returns the string representation of the provider.
func (p OAuthProvider) String() string {
	return string(p)
}

// OAuthAccount represents a linked OAuth provider account.
// This allows users to authenticate via third-party providers.
type OAuthAccount struct {
	ID             int           `json:"-"`           // Internal unique identifier (INT PRIMARY KEY)
	PublicID       string        `json:"id"`          // Public UUID identifier (exposed in API)
	UserID         int           `json:"-"`           // ID of the linked user (internal INT)
	Provider       OAuthProvider `json:"provider"`    // OAuth provider (github, google)
	ProviderUserID string        `json:"-"`           // User's ID at the provider
	Email          string        `json:"-"`           // Email from provider (may be empty)
	Username       string        `json:"-"`           // Username from provider
	AvatarURL      string        `json:"-"`           // Avatar URL from provider
	AccessToken    string        `json:"-"`           // OAuth access token (encrypted at rest)
	RefreshToken   string        `json:"-"`           // OAuth refresh token (encrypted at rest)
	ExpiresAt      time.Time     `json:"-"`           // Token expiration (if applicable)
	CreatedAt      time.Time     `json:"created_at"`  // Link creation timestamp
	UpdatedAt      time.Time     `json:"updated_at"`  // Last update timestamp
}

// Validate checks that the OAuth account has required fields.
func (o *OAuthAccount) Validate() error {
	if o.Provider == "" {
		return ErrInvalidOAuthProvider
	}
	if o.ProviderUserID == "" {
		return ErrInvalidOAuthUserID
	}
	if o.UserID <= 0 {
		return ErrInvalidUserID
	}
	return nil
}

// IsExpired checks if the access token has expired.
func (o *OAuthAccount) IsExpired() bool {
	if o.ExpiresAt.IsZero() {
		return false // No expiration set means token doesn't expire
	}
	return time.Now().After(o.ExpiresAt)
}

// OAuthUserInfo represents user information returned from an OAuth provider.
type OAuthUserInfo struct {
	ProviderUserID string        // User's ID at the provider
	Email          string        // User's email from provider
	Username       string        // User's username/display name
	AvatarURL      string        // User's avatar URL
	Provider       OAuthProvider // Which provider this came from
}
