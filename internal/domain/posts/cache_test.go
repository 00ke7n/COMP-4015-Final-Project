//go:build acceptance

package posts

import (
	"context"
	"errors"
	"testing"
	"time"
)

type listingStoreStub struct {
	value []byte
}

// repositoryStub counts how often the database would be queried.
type repositoryStub struct {
	posts []Post
	err   error
	calls int
}

func (repo *repositoryStub) All(context.Context) ([]Post, error) {
	repo.calls++

	return repo.posts, repo.err
}

// recordingStore remembers the TTL and can simulate Valkey failures.
type recordingStore struct {
	value  []byte
	ttl    time.Duration
	getErr error
}

func (store *recordingStore) Get(context.Context, string) ([]byte, bool, error) {
	return store.value, store.value != nil, store.getErr
}

func (store *recordingStore) Set(_ context.Context, _ string, value []byte, ttl time.Duration) error {
	store.value = value

	store.ttl = ttl

	return nil
}

func (store *recordingStore) Delete(context.Context, string) error {
	store.value = nil

	return nil
}

func TestListingCacheMissThenHit(t *testing.T) {
	repo := &repositoryStub{posts: []Post{{Title: "News"}}}

	store := &recordingStore{}

	cache := NewListingCache(repo, store, time.Minute)

	// miss: loads from the database and stores with the TTL
	posts, err := cache.All(context.Background())

	if err != nil || len(posts) != 1 || repo.calls != 1 {

		t.Fatalf("cache miss: posts=%v calls=%d err=%v", posts, repo.calls, err)
	}
	if store.value == nil || store.ttl != time.Minute {

		t.Fatalf("listing not cached with TTL: ttl=%v", store.ttl)
	}
	// hit: served from Valkey without another query
	posts, err = cache.All(context.Background())

	if err != nil || len(posts) != 1 || repo.calls != 1 {

		t.Fatalf("cache hit queried the database: calls=%d err=%v", repo.calls, err)
	}
}

func TestListingCacheEmptyListing(t *testing.T) {
	repo := &repositoryStub{posts: []Post{}}

	store := &recordingStore{}

	cache := NewListingCache(repo, store, time.Minute)

	cache.All(context.Background())

	posts, err := cache.All(context.Background())

	// an empty listing is still cached, so the second call must not query again
	if err != nil || len(posts) != 0 || repo.calls != 1 {

		t.Fatalf("empty listing not cached: posts=%v calls=%d err=%v", posts, repo.calls, err)
	}
}

func TestListingCacheErrors(t *testing.T) {
	// Valkey failure is returned, not hidden
	failingStore := &recordingStore{getErr: errors.New("valkey down")}

	repo := &repositoryStub{}

	if _, err := NewListingCache(repo, failingStore, time.Minute).All(context.Background()); err == nil {

		t.Fatal("store error was ignored")
	}
	// database failure is returned and nothing is cached
	store := &recordingStore{}

	failingRepo := &repositoryStub{err: errors.New("db down")}

	if _, err := NewListingCache(failingRepo, store, time.Minute).All(context.Background()); err == nil || store.value != nil {

		t.Fatal("database error was ignored or cached")
	}
	// corrupted cache data is a serialization error
	corrupt := &recordingStore{value: []byte("not json")}

	if _, err := NewListingCache(repo, corrupt, time.Minute).All(context.Background()); err == nil {

		t.Fatal("bad cached JSON was accepted")
	}
}

func (store *listingStoreStub) Get(context.Context, string) ([]byte, bool, error) {
	return store.value, store.value != nil, nil
}

func (store *listingStoreStub) Set(_ context.Context, _ string, value []byte, _ time.Duration) error {
	store.value = value
	return nil
}

func (store *listingStoreStub) Delete(context.Context, string) error {
	store.value = nil
	return nil
}

func TestListingCache(t *testing.T) {
	store := &listingStoreStub{value: []byte(`[{"title":"News"}]`)}
	cache := NewListingCache(nil, store, time.Minute)

	posts, err := cache.All(context.Background())
	if err != nil || len(posts) != 1 || posts[0].Title != "News" {
		t.Fatalf("cache hit: posts=%v err=%v", posts, err)
	}

	if err := cache.Invalidate(context.Background()); err != nil {
		t.Fatal(err)
	}
	if store.value != nil {
		t.Fatal("invalidation did not delete the cached listing")
	}
}
