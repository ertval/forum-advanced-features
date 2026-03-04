// OUTPUT ADAPTER - SQLite Repository
// Package adapters implements the SQLite repository for OAuth accounts.
// This adapter provides database persistence for OAuth account entities.
package adapters

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"forum/internal/modules/auth/domain"
	"forum/internal/modules/auth/ports"
	"forum/internal/platform/database"

	"github.com/gofrs/uuid/v5"
)

// SQLiteOAuthRepository implements the OAuthRepository interface using SQLite.
type SQLiteOAuthRepository struct {
	db *sql.DB
}

// NewSQLiteOAuthRepository creates a new SQLite OAuth repository.
func NewSQLiteOAuthRepository(db *sql.DB) (ports.OAuthRepository, error) {
	return &SQLiteOAuthRepository{db: db}, nil
}

// Create stores a new OAuth account in the database.
func (r *SQLiteOAuthRepository) Create(ctx context.Context, account *domain.OAuthAccount) error {
	// Generate public UUID if not already set
	if account.PublicID == "" {
		publicID, err := uuid.NewV4()
		if err != nil {
			return err
		}
		account.PublicID = publicID.String()
	}

	query := `INSERT INTO oauth_accounts 
		(public_id, user_id, provider, provider_user_id, email, username, avatar_url, 
		access_token, refresh_token, expires_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	result, err := r.db.ExecContext(ctx, query,
		account.PublicID,
		account.UserID,
		string(account.Provider),
		account.ProviderUserID,
		account.Email,
		account.Username,
		account.AvatarURL,
		account.AccessToken,
		account.RefreshToken,
		account.ExpiresAt,
		account.CreatedAt,
		account.UpdatedAt,
	)

	if err != nil {
		// Check for unique constraint violations
		if isUniqueConstraintError(err) {
			return domain.ErrOAuthAccountAlreadyLinked
		}
		return err
	}

	// Get the auto-generated internal ID
	lastID, err := result.LastInsertId()
	if err != nil {
		return err
	}

	account.ID, err = database.SafeInt64ToInt(lastID)
	if err != nil {
		return fmt.Errorf("last insert id overflow: %w", err)
	}
	return nil
}

// GetByProviderUserID retrieves an OAuth account by provider and provider user ID.
func (r *SQLiteOAuthRepository) GetByProviderUserID(ctx context.Context, provider domain.OAuthProvider, providerUserID string) (*domain.OAuthAccount, error) {
	query := `SELECT id, public_id, user_id, provider, provider_user_id, email, username, 
		avatar_url, access_token, refresh_token, expires_at, created_at, updated_at
		FROM oauth_accounts WHERE provider = ? AND provider_user_id = ?`

	row := r.db.QueryRowContext(ctx, query, string(provider), providerUserID)

	var account domain.OAuthAccount
	var providerStr string
	err := row.Scan(
		&account.ID,
		&account.PublicID,
		&account.UserID,
		&providerStr,
		&account.ProviderUserID,
		&account.Email,
		&account.Username,
		&account.AvatarURL,
		&account.AccessToken,
		&account.RefreshToken,
		&account.ExpiresAt,
		&account.CreatedAt,
		&account.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrOAuthAccountNotFound
		}
		return nil, err
	}

	account.Provider = domain.OAuthProvider(providerStr)
	return &account, nil
}

// GetByUserID retrieves all OAuth accounts for a user.
func (r *SQLiteOAuthRepository) GetByUserID(ctx context.Context, userID int) ([]*domain.OAuthAccount, error) {
	query := `SELECT id, public_id, user_id, provider, provider_user_id, email, username, 
		avatar_url, access_token, refresh_token, expires_at, created_at, updated_at
		FROM oauth_accounts WHERE user_id = ?`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []*domain.OAuthAccount
	for rows.Next() {
		var account domain.OAuthAccount
		var providerStr string
		err := rows.Scan(
			&account.ID,
			&account.PublicID,
			&account.UserID,
			&providerStr,
			&account.ProviderUserID,
			&account.Email,
			&account.Username,
			&account.AvatarURL,
			&account.AccessToken,
			&account.RefreshToken,
			&account.ExpiresAt,
			&account.CreatedAt,
			&account.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		account.Provider = domain.OAuthProvider(providerStr)
		accounts = append(accounts, &account)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating OAuth accounts: %w", err)
	}

	return accounts, nil
}

// Update updates an existing OAuth account in the database.
func (r *SQLiteOAuthRepository) Update(ctx context.Context, account *domain.OAuthAccount) error {
	query := `UPDATE oauth_accounts SET 
		provider_user_id = ?, email = ?, username = ?, avatar_url = ?,
		access_token = ?, refresh_token = ?, expires_at = ?, updated_at = ?
		WHERE public_id = ?`

	result, err := r.db.ExecContext(ctx, query,
		account.ProviderUserID,
		account.Email,
		account.Username,
		account.AvatarURL,
		account.AccessToken,
		account.RefreshToken,
		account.ExpiresAt,
		time.Now(),
		account.PublicID,
	)
	if err != nil {
		if isUniqueConstraintError(err) {
			return domain.ErrOAuthAccountAlreadyLinked
		}
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return domain.ErrOAuthAccountNotFound
	}

	return nil
}

// Delete removes an OAuth account from the database by its public ID.
func (r *SQLiteOAuthRepository) Delete(ctx context.Context, publicID string) error {
	query := `DELETE FROM oauth_accounts WHERE public_id = ?`

	result, err := r.db.ExecContext(ctx, query, publicID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return domain.ErrOAuthAccountNotFound
	}

	return nil
}

// DeleteByUserID removes all OAuth accounts for a user.
func (r *SQLiteOAuthRepository) DeleteByUserID(ctx context.Context, userID int) error {
	query := `DELETE FROM oauth_accounts WHERE user_id = ?`

	_, err := r.db.ExecContext(ctx, query, userID)
	return err
}

// isUniqueConstraintError checks if the error is a SQLite unique constraint violation.
func isUniqueConstraintError(err error) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	return contains(errStr, "UNIQUE constraint failed") ||
		contains(errStr, "duplicate key") ||
		contains(errStr, "idx_oauth_accounts_provider_user_id")
}

// contains is a helper to check if a string contains a substring.
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && findSubstring(s, substr))
}

// findSubstring checks if s contains substr.
func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
