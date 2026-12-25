package services

import (
	"context"
	"encoding/json"
	"fmt"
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

func buildCatalogKey(category, search, sort string, page, limit int, includeExpired bool) string {
	return fmt.Sprintf(
		"shoppulse-ecommerce:catalog:cat=%s:q=%s:sort=%s:p=%d:l=%d:exp=%t",
		category, search, sort, page, limit, includeExpired,
	)
}

func GetCachedCatalog(ctx context.Context, category, search, sort string, page, limit int, includeExpired bool) (*CatalogPage, bool) {
	if !config.IsRedisAvailable() || config.RedisClient == nil {
		return nil, false
	}
	key := buildCatalogKey(category, search, sort, page, limit, includeExpired)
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

func SetCachedCatalog(ctx context.Context, category, search, sort string, page, limit int, includeExpired bool, data *CatalogPage) {
	if !config.IsRedisAvailable() || config.RedisClient == nil || data == nil {
		return
	}
	key := buildCatalogKey(category, search, sort, page, limit, includeExpired)
	if b, err := json.Marshal(data); err == nil {
		_ = config.RedisClient.Set(ctx, key, b, 45*time.Second).Err()
	}
}

func InvalidateCatalogCache(ctx context.Context) {
	if !config.IsRedisAvailable() || config.RedisClient == nil {
		return
	}
	iter := config.RedisClient.Scan(ctx, 0, "shoppulse-ecommerce:catalog:*", 100).Iterator()
	for iter.Next(ctx) {
		_ = config.RedisClient.Del(ctx, iter.Val()).Err()
	}
}

func RecordTrending(ctx context.Context, id string, delta float64) {
	if !config.IsRedisAvailable() || config.RedisClient == nil {
		return
	}
	key := "shoppulse-ecommerce:trending"
	pipe := config.RedisClient.Pipeline()
	pipe.ZIncrBy(ctx, key, delta, id)
	pipe.ZRemRangeByRank(ctx, key, 0, -101)
	pipe.Expire(ctx, key, 2*time.Hour)
	_, _ = pipe.Exec(ctx)
}

func GetTrendingIDs(ctx context.Context, limit int64) []string {
	if !config.IsRedisAvailable() || config.RedisClient == nil || limit <= 0 {
		return nil
	}
	ids, err := config.RedisClient.ZRevRange(ctx, "shoppulse-ecommerce:trending", 0, limit-1).Result()
	if err != nil {
		return nil
	}
	return ids
}