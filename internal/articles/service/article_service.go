package service

import (
	"PetProject/internal/articles/repository"
	"PetProject/internal/cache"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/redis/go-redis/v9"
	"time"
)

type ArticleService struct {
	articleRepo  *repository.ArticleRepository
	articleCache *cache.RedisClient
}

type CacheArticle struct {
	Data  []repository.Article `json:"data"`
	Total int                  `json:"total"`
}

func NewArticleService(
	articleRepo *repository.ArticleRepository,
	articleCache *cache.RedisClient,
) *ArticleService {
	return &ArticleService{
		articleRepo:  articleRepo,
		articleCache: articleCache,
	}
}

// создание статьи
func (a *ArticleService) Create(title string, text string, userID int) error {
	if title == "" || text == "" {
		return errors.New("title or text is empty")
	}
	article := repository.Article{
		Title:    title,
		Text:     text,
		AuthorID: userID,
	}
	_, err := a.articleRepo.Create(&article)
	if err != nil {
		return err
	}
	return nil
}

// получение всех статей
func (a *ArticleService) GetAll(page, limit int) ([]repository.Article, int, error) {
	ctx := context.Background()

	offset := (page - 1) * limit

	cacheKey := fmt.Sprintf("articles:page:%d:limit:%d", page, limit)

	cached, err := a.articleCache.Get(ctx, cacheKey)
	if err == nil {
		var result CacheArticle
		if err := json.Unmarshal([]byte(cached), &result); err == nil {
			return result.Data, result.Total, nil
		}
	}
	if err != nil && err != redis.Nil {
		return nil, 0, err
	}

	articles, total, err := a.articleRepo.GetAll(limit, offset)
	if err != nil {
		return nil, 0, err
	}

	response := CacheArticle{
		Data:  articles,
		Total: total,
	}

	data, err := json.Marshal(response)
	if err == nil {
		a.articleCache.Set(ctx, cacheKey, string(data), time.Minute)
	}

	return articles, total, nil
}

// получение статьи по id
func (a *ArticleService) GetID(id int) (repository.Article, error) {
	return a.articleRepo.GetID(id)
}

// удаление статьи
func (a *ArticleService) Delete(id int) error {
	return a.articleRepo.Delete(id)
}
