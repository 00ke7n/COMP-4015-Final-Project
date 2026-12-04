package web

import (
	"net/http"
	"net/url"
	"testing"
)

func TestUpdatePost(t *testing.T) {
	// Tests POST /posts/:id/edit: only the owner can change a post.
	// TODO: Submit an edit and check the row in posts and success feedback; reject another user's edit.
	// t.Skip("Post update test is not implemented")

	app := newTestApplication(t)

	owner := app.account(t, "Student")

	id := app.post(t, owner)

	owner.submit(t, "/posts/"+id+"/edit", "/posts/"+id+"/edit", url.Values{"title": {"Updated"}, "body": {"New body"}}, "/posts")

	assertText(t, owner, "/posts", "Post updated successfully.")

	var title, body string

	var updatedAt bool

	queryUpdated := `
		SELECT title, body, updated_at IS NOT NULL
		FROM posts
		WHERE id = $1
	`
	if err := app.db.QueryRow(app.ctx, queryUpdated, id).Scan(&title, &body, &updatedAt); err != nil ||
		title != "Updated" ||
		body != "New body" ||
		!updatedAt {

		t.Fatal("owner edit not saved:", title, body, updatedAt, err)
	}
	other := app.account(t, "Other")

	other.submitError(t, "/posts/new", "/posts/"+id+"/edit", url.Values{"title": {"Hacked"}, "body": {"x"}}, http.StatusNotFound)

	queryUpdated = `
		SELECT title
		FROM posts
		WHERE id = $1
	`
	if err := app.db.QueryRow(app.ctx, queryUpdated, id).Scan(&title); err != nil ||
		title != "Updated" {

		t.Fatal("another user's edit changed the post:", title, err)
	}
}

func TestDeletePost(t *testing.T) {
	// Tests POST /posts/:id/delete: only the owner can delete a post.
	// TODO: Delete a post and check its removal from posts and success feedback; reject another user's deletion.
	// t.Skip("Post deletion test is not implemented")

	app := newTestApplication(t)

	owner := app.account(t, "Student")

	id := app.post(t, owner)

	other := app.account(t, "Other")

	other.submitError(t, "/posts/new", "/posts/"+id+"/delete", url.Values{}, http.StatusNotFound)

	if app.count(t, "posts") != 1 {

		t.Fatal("another user deleted the owner's post")
	}
	owner.submit(t, "/posts/"+id+"/edit", "/posts/"+id+"/delete", url.Values{}, "/posts")

	assertText(t, owner, "/posts", "Post deleted.")

	if app.count(t, "posts") != 0 {

		t.Fatal("owner's post was not deleted")
	}
}
