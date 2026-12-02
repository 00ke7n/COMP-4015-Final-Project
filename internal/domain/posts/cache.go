package posts

import (
	"context"
	"encoding/json"
	"time"
)

type listingRepository interface {
	All(context.Context) ([]Post, error)
}

type listingStore interface {
	Get(context.Context, string) ([]byte, bool, error)
	Set(context.Context, string, []byte, time.Duration) error
	Delete(context.Context, string) error
}

const listingCacheKey = "posts:listing"

// ListingCache stores public post data, never session-specific rendered HTML.
type ListingCache struct {
	repository listingRepository
	store      listingStore
	ttl        time.Duration
}

func NewListingCache(repository listingRepository, store listingStore, ttl time.Duration) *ListingCache {
	return &ListingCache{repository: repository, store: store, ttl: ttl}
}

// All reuses a recent post listing to avoid querying the database on every listing request
func (cache *ListingCache) All(ctx context.Context) ([]Post, error) {
	// TODO: Read listingCacheKey from Valkey using cache.store.Get; decode cached JSON into posts if found.
	// On a missing key, call cache.repository.All(ctx) to load rows from the posts table.

	// Encode the posts as JSON and store them in Valkey using cache.store.Set with cache.ttl.
	// Valkey manages expiration - we don't need to keep track of this in our application code.
	// return nil, exercises.ErrNotImplemented

	data, found, err := cache.store.Get(ctx, listingCacheKey)

	if err != nil {

		return nil, err
	}
	if found {

		var posts []Post

		if err := json.Unmarshal(data, &posts); err != nil {

			return nil, err
		}
		return posts, nil
	}
	posts, err := cache.repository.All(ctx)

	if err != nil {

		return nil, err
	}
	encoded, err := json.Marshal(posts)

	if err != nil {

		return nil, err
	}
	err = cache.store.Set(ctx, listingCacheKey, encoded, cache.ttl)

	if err != nil {

		return nil, err
	}
	return posts, nil
}

// Invalidate makes the next listing request reload posts after a mutation
func (cache *ListingCache) Invalidate(ctx context.Context) error {
	return cache.store.Delete(ctx, listingCacheKey)
}
