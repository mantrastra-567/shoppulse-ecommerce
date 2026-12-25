package services

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"time"

	"github.com/mantrastra-567/shoppulse-ecommerce/config"
	"github.com/mantrastra-567/shoppulse-ecommerce/models"
)

type CatalogPage struct {
	Items      []models.PrimaryItem `json:"items"`
	Total      int64                `json:"total"`
	Page       int                  `json:"page"`
	Limit      int                  `json:"limit"`
	TotalPages int                  `json:"totalPages"`
}

type CatalogCacheQuery struct {
	Category       string
	Search         string
	Sort           string
	Page           int
	Limit          int
	IncludeExpired bool
	MinGuests      int
	Experience     string
	Location       string
	CheckIn        string
	CheckOut       string
}

func buildCatalogKey(q CatalogCacheQuery) string {
	return fmt.Sprintf(
		"shoppulse-ecommerce:catalog:cat=%s:q=%s:sort=%s:p=%d:l=%d:exp=%t:mg=%d:xp=%s:loc=%s:ci=%s:co=%s",
		url.QueryEscape(q.Category),
		url.QueryEscape(q.Search),
		url.QueryEscape(q.Sort),
		q.Page,
		q.Limit,
		q.IncludeExpired,
		q.MinGuests,
		url.QueryEscape(q.Experience),
		url.QueryEscape(q.Location),
		url.QueryEscape(q.CheckIn),
		url.QueryEscape(q.CheckOut),
	)
}

func GetCachedCatalog(ctx context.Context, q CatalogCacheQuery) (*CatalogPage, bool) {
	if !config.IsRedisAvailable() {
		return nil, false
	}
	key := buildCatalogKey(q)
	raw, err := config.RedisClient.Get(ctx, key).Bytes()
	if err != nil {
		return nil, false
	}
	var out CatalogPage
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, false
	}
	return &out, true
}

func SetCachedCatalog(ctx context.Context, q CatalogCacheQuery, data *CatalogPage) {
	if !config.IsRedisAvailable() || data == nil {
		return
	}
	key := buildCatalogKey(q)
	if b, err := json.Marshal(data); err == nil {
		_ = config.RedisClient.Set(ctx, key, b, 45*time.Second).Err()
	}
}

func InvalidateCatalogCache(ctx context.Context) {
	if !config.IsRedisAvailable() {
		return
	}
	iter := config.RedisClient.Scan(ctx, 0, "shoppulse-ecommerce:catalog:*", 100).Iterator()
	for iter.Next(ctx) {
		_ = config.RedisClient.Del(ctx, iter.Val()).Err()
	}
}

func RecordTrending(ctx context.Context, id string, delta float64) {
	if !config.IsRedisAvailable() || id == "" || delta <= 0 {
		return
	}
	key := "shoppulse-ecommerce:trending"
	pipe := config.RedisClient.Pipeline()
	pipe.ZIncrBy(ctx, key, delta, id)
	// Keep the top 100 highest-scoring items by trimming the lowest ranks.
	pipe.ZRemRangeByRank(ctx, key, 0, -101)
	pipe.Expire(ctx, key, 2*time.Hour)
	_, _ = pipe.Exec(ctx)
}

func GetTrendingIDs(ctx context.Context, limit int64) []string {
	if !config.IsRedisAvailable() || limit <= 0 {
		return nil
	}
	ids, err := config.RedisClient.ZRevRange(ctx, "shoppulse-ecommerce:trending", 0, limit-1).Result()
	if err != nil {
		return nil
	}
	return ids
}
