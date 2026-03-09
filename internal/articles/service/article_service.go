package service

import (
	cacheArticle "PetProject/internal/articles/cache"
	"PetProject/internal/articles/repository"
	"context"
	"errors"
)

type ArticleService struct {
	articleRepo  *repository.ArticleRepository
	articleCache *cacheArticle.ArticleCache
}

func NewArticleService(
	articleRepo *repository.ArticleRepository,
	articleCache *cacheArticle.ArticleCache,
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

	ctx := context.Background()

	a.articleCache.InvalidateArticles(ctx)
	return nil
}

// получение всех статей
func (a *ArticleService) GetAll(page, limit int) ([]repository.Article, int, error) {
	ctx := context.Background()

	articles, total, found, err := a.articleCache.GetArticles(ctx, page, limit)
	if err != nil {
		return nil, 0, err
	}
	if found {
		return articles, total, nil
	}

	offset := (page - 1) * limit

	articles, total, err = a.articleRepo.GetAll(limit, offset)
	if err != nil {
		return nil, 0, err
	}
	_ = a.articleCache.SetArticles(ctx, page, limit, articles, total)
	return articles, total, nil
}

// получение статьи по id
func (a *ArticleService) GetID(id int) (repository.Article, error) {
	return a.articleRepo.GetID(id)
}

// удаление статьи
func (a *ArticleService) Delete(id int) error {
	err := a.articleRepo.Delete(id)
	if err != nil {
		return err
	}
	ctx := context.Background()
	a.articleCache.InvalidateArticles(ctx)
	return nil
}
