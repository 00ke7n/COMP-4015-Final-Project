package web

import (
	"net/url"
	"testing"
)

func TestUpdateUsername(t *testing.T) {
	// Tests POST /account/username: a signed-in user can change their public display name.
	// TODO: Submit a valid username and check users.username and success feedback; also reject a blank username.
	// t.Skip("Username update test is not implemented")

	app := newTestApplication(t)

	owner := app.account(t, "Student")

	owner.submit(t, "/account", "/account/username", url.Values{"username": {"  Reporter  "}}, "/account")

	assertText(t, owner, "/account", "Your username has been updated.")

	var username string

	const queryUsername = `
		SELECT username
		FROM users
		WHERE email = $1
	`
	if err := app.db.QueryRow(app.ctx, queryUsername, studentEmail).Scan(&username); err != nil ||
		username != "Reporter" {

		t.Fatal("username not updated", username, err)
	}
	owner.submit(t, "/account", "/account/username", url.Values{"username": {"   "}}, "/account")

	assertText(t, owner, "/account", "Enter a username.")

	// re-read users.username and check it is still "Reporter"
	if err := app.db.QueryRow(app.ctx, queryUsername, studentEmail).Scan(&username); err != nil ||
		username != "Reporter" {

		t.Fatal("username not updated", username, err)
	}
}

func TestDeactivateAccount(t *testing.T) {
	// Tests POST /account/deactivate: account closure signs the user out and preserves their posts.
	// TODO: Deactivate an account and check users.deleted_at, retained rows in posts, and rejected login.
	// t.Skip("Account deactivation test is not implemented")

	app := newTestApplication(t)

	owner := app.account(t, "Student")

	app.post(t, owner)

	other := newBrowser(app.handler)

	login(t, other, testPassword, "/posts") // second session for the same account

	owner.submit(t, "/account", "/account/deactivate", url.Values{}, "/posts")

	var deleted bool

	queryDeletedAt := `
		SELECT deleted_at IS NOT NULL
		FROM users
		WHERE email = $1
	`
	if err := app.db.QueryRow(app.ctx, queryDeletedAt, studentEmail).Scan(&deleted); err != nil ||
		!deleted {

		t.Fatal("account not deleted", deleted, err)
	}
	// the other device's session is also rejected
	if r := other.request("GET", "/account", nil); r.Header().Get("Location") != "/login" {

		t.Fatal("existing session still works after deactivation")
	}
	// posts kept
	if app.count(t, "posts") != 1 {

		t.Fatal("posts were removed")
	}
	// session gone: /account redirects to /login
	if r := owner.request("GET", "/account", nil); r.Header().Get("Location") != "/login" {

		t.Fatal("failed to redirect to login")
	}
	//login refused
	guest := newBrowser(app.handler)

	login(t, guest, testPassword, "/login")

	assertText(t, guest, "/login", "Invalid email or password.")
}

func TestRequestVerification(t *testing.T) {
	// Tests POST /account/verification: an unverified user can request a verification email.
	// TODO: Request verification and check the token in email_verifications and the email payload in jobs.
	// t.Skip("Verification email request test is not implemented")

	app := newTestApplication(t)

	owner := app.account(t, "Student")

	owner.submit(t, "/account", "/account/verification", url.Values{}, "/account")

	assertText(t, owner, "/account", "Verification email sent.")

	if app.count(t, "email_verifications") != 1 || app.count(t, "jobs") != 1 {
		t.Fatal("failed to request verification")
	}
	app.latestLink(t, "/verify-email") // proves the payload holds a valid link

	// println(link)
}

func TestVerifyEmail(t *testing.T) {
	// Tests POST /verify-email/:token: a valid email link confirms ownership once.
	// TODO: Confirm a queued email link, check users.email_verified_at and token removal from email_verifications,
	// then check that expired and reused tokens are rejected.
	// t.Skip("Email confirmation test is not implemented")

	app := newTestApplication(t)

	owner := app.account(t, "Student")

	// expired token
	owner.submit(t, "/account", "/account/verification", url.Values{}, "/account")

	expired := app.latestLink(t, "/verify-email")

	const queryExpiresAt = `
		UPDATE email_verifications
		SET expires_at = now() - interval '1 second'
	`
	app.exec(t, queryExpiresAt)

	owner.submit(t, expired, expired, url.Values{}, "/verification-result")

	assertText(t, owner, "/verification-result", "invalid or expired")

	// valid token
	owner.submit(t, "/account", "/account/verification", url.Values{}, "/account")

	link := app.latestLink(t, "/verify-email")

	owner.submit(t, link, link, url.Values{}, "/verification-result")

	assertText(t, owner, "/verification-result", "Your email has been verified")
	// check email_verified_at IS NOT NULL and app.count(t, "email_verifications") == 0

	var emailVerified bool

	const queryEmailVerifiedAt = `
		SELECT email_verified_at IS NOT NULL
		FROM users
		WHERE email = $1
	`
	if err := app.db.QueryRow(app.ctx, queryEmailVerifiedAt, studentEmail).Scan(&emailVerified); err != nil ||
		!emailVerified {

		t.Fatal("email not verified", emailVerified, err)
	}
	// token removed (single use)
	if app.count(t, "email_verifications") != 0 {

		t.Fatal("verification token was not removed")
	}
	// reused token
	owner.submit(t, link, link, url.Values{}, "/verification-result")

	assertText(t, owner, "/verification-result", "invalid or expired")

	// var deleted bool

	// queryDeletedAt := `
	// 	SELECT deleted_at IS NOT NULL
	// 	FROM users
	// 	WHERE email = $1
	// `
	// if err := app.db.QueryRow(app.ctx, queryDeletedAt, studentEmail).Scan(&deleted); err != nil ||
	// 	!deleted {

	// 	t.Fatal("account not deleted", deleted, err)
	// }
}
