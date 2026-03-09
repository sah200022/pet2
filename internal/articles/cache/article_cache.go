package cache

import (
	"PetProject/internal/articles/repository"
	"PetProject/internal/cache"
	"context"
	"encoding/json"
	"fmt"
	"github.com/redis/go-redis/v9"
	"time"
)

type ArticleCache struct {
	redis *cache.RedisClient
}

type CacheArticle struct {
	Data  []repository.Article `json:"data"`
	Total int                  `json:"total"`
}

func NewArticleCache(redis *cache.RedisClient) *ArticleCache {
	return &ArticleCache{
		redis: redis,
	}
}

// методы кэша

func (c *ArticleCache) GetArticles(ctx context.Context, page, limit int) ([]repository.Article, int, bool, error) {
	cacheKey := fmt.Sprintf("articles:page:%d;limit:%d", page, limit)
	data, err := c.redis.Get(ctx, cacheKey)
	if err != nil {
		if err == redis.Nil {
			return nil, 0, false, nil
		}
		return nil, 0, false, err
	}
	var result CacheArticle
	err = json.Unmarshal([]byte(data), &result)
	if err != nil {
		return nil, 0, false, err
	}
	return result.Data, result.Total, true, nil
}

func (c *ArticleCache) SetArticles(
	ctx context.Context,
	page, limit int,
	article []repository.Article,
	total int,
) error {
	cacheKey := fmt.Sprintf("articles:page:%d;limit:%d", page, limit)
	response := CacheArticle{
		Data:  article,
		Total: total,
	}
	data, err := json.Marshal(response)
	if err != nil {
		return err
	}
	return c.redis.Set(ctx, cacheKey, string(data), time.Minute)
}

func (c *ArticleCache) InvalidateArticles(ctx context.Context) error {
	keys, err := c.redis.Keys(ctx, "articles:*")
	if err != nil {
		return err
	}
	if len(keys) == 0 {
		return nil
	}
	return c.redis.Del(ctx, keys...)
}
