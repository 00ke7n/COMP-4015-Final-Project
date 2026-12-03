package users

import (
	"context"
	"errors"
	"fmt"

	"c4015/internal/jobs"

	"github.com/jackc/pgx/v5"
)

var ErrInvalidVerification = errors.New("verification link is invalid or expired")

// UpdateUsername changes the public display name stored in users.
func (repo *Repository) UpdateUsername(ctx context.Context, userID, username string) error {
	// TODO: Update the active user's username and updated_at in users using parameterized prepared statements.
	// return exercises.ErrNotImplemented

	const query = `
		UPDATE users
		SET username = $2, updated_at = now()
		WHERE id = $1 AND deleted_at IS NULL
	`
	tag, err := repo.db.Exec(ctx, query, userID, username)

	if err != nil {

		return fmt.Errorf("update username: %w", err)
	}
	if tag.RowsAffected() == 0 {

		return ErrNotFound
	}
	return nil
}

// Deactivate marks the account in users as deleted so it can no longer be used to sign in.
func (repo *Repository) Deactivate(ctx context.Context, userID string) error {
	// TODO: Soft-delete the account by setting deleted_at in users using parameterized prepared statements; preserve its posts.
	// return exercises.ErrNotImplemented
	const query = `
		UPDATE users
		SET deleted_at = now(), updated_at = now()
		WHERE id = $1 AND deleted_at IS NULL
	`
	_, err := repo.db.Exec(ctx, query, userID)

	if err != nil {

		return fmt.Errorf("deactivate userID: %w", err)
	}
	return nil
}

// SaveVerification stores a token in email_verifications and an email job in jobs together,
// ensuring the queued email has a matching verification token.
func (repo *Repository) SaveVerification(ctx context.Context, request TokenRequest) error {
	// TODO: Replace the user's token hash and expiration in email_verifications and queue the email in jobs
	// in one transaction using parameterized prepared statements.
	// return exercises.ErrNotImplemented

	tx, err := repo.db.Begin(ctx)

	if err != nil {

		return err
	}
	defer tx.Rollback(ctx)

	var userID string

	err = tx.QueryRow(ctx, `SELECT id::text FROM users WHERE id=$1 AND deleted_at IS NULL FOR UPDATE`, request.UserID).Scan(&userID)

	if errors.Is(err, pgx.ErrNoRows) {

		return nil
	}
	if err != nil {

		return err
	}
	const queryTokenHash = `
		INSERT INTO email_verifications (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id) DO UPDATE
		SET token_hash = EXCLUDED.token_hash, expires_at = EXCLUDED.expires_at
	`
	_, err = tx.Exec(ctx, queryTokenHash, request.UserID, request.TokenHash, request.ExpiresAt)

	if err != nil {

		return fmt.Errorf("save verification: %w", err)
	}
	const queryEmail = `
		INSERT INTO jobs (id, type, payload, attempts, available_at)
		VALUES ($1, $2, $3, 0, NOW())
	`
	if err := jobs.EnqueueEmail(ctx, tx, request.Email); err != nil {

		return err
	}
	return tx.Commit(ctx)
}

// VerifyEmail uses email_verifications to confirm email ownership in users and prevent token reuse.
func (repo *Repository) VerifyEmail(ctx context.Context, tokenHash string) error {
	// TODO: Delete an unexpired token from email_verifications and set email_verified_at in users
	// in one transaction using parameterized prepared statements.
	// return exercises.ErrNotImplemented

	tx, err := repo.db.Begin(ctx)

	if err != nil {

		return err
	}
	defer tx.Rollback(ctx)

	var userID string

	const queryDeleteVerifications = `
		DELETE FROM email_verifications
		WHERE token_hash = $1 AND expires_at > now()
		RETURNING user_id::text
	`
	err = tx.QueryRow(ctx, queryDeleteVerifications, tokenHash).Scan(&userID)

	if errors.Is(err, pgx.ErrNoRows) {

		return ErrInvalidVerification
	}
	if err != nil {

		return fmt.Errorf("delete verification: %w", err)
	}
	const queryUsers = `
		UPDATE users
		SET email_verified_at = now()
		WHERE id = $1 AND deleted_at IS NULL
	`
	tag, err := tx.Exec(ctx, queryUsers, userID)

	if err != nil {

		return fmt.Errorf("update users verification: %w", err)
	}
	if tag.RowsAffected() == 0 {

		return ErrInvalidVerification
	}
	return tx.Commit(ctx)
}
