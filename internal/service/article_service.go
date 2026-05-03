package service

import (
	"fmt"
	"time"

	"github.com/mmcdole/gofeed"
	"github.com/yourusername/news-aggregator/internal/models"
	"github.com/yourusername/news-aggregator/internal/repository"
)

type ArticleService struct {
	repo *repository.ArticleRepository
}

func NewArticleService(repo *repository.ArticleRepository) *ArticleService {
	return &ArticleService{repo: repo}
}

func (s *ArticleService) FetchAndSaveAll() {
	fmt.Println("Начинаем парсинг RSS лент...")

	parser := gofeed.NewParser()

	for _, source := range models.RSSFeeds {
		fmt.Printf("Парсим: %s\n", source.Name)

		feed, err := parser.ParseURL(source.URL)
		if err != nil {
			fmt.Printf("Ошибка при парсинге %s: %v\n", source.Name, err)
			continue
		}

		savedCount := 0
		for _, item := range feed.Items {
			article := &models.Article{
				Title:    item.Title,
				URL:      item.Link,
				Source:   source.Name,
				Category: source.Category,
			}

			if item.PublishedParsed != nil {
				article.PublishedAt = *item.PublishedParsed
			} else {
				article.PublishedAt = time.Now()
			}

			err := s.repo.Save(article)
			if err != nil {
				fmt.Printf("Ошибка сохранения статьи: %v\n", err)
				continue
			}
			savedCount++
		}

		fmt.Printf("Сохранено %d статей из %s\n", savedCount, source.Name)
	}

	fmt.Println("Парсинг завершён")
}

func (s *ArticleService) GetArticles(category string, page, pageSize int) ([]models.Article, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 10
	}
	return s.repo.GetAll(category, page, pageSize)
}

func (s *ArticleService) GetByID(id uint) (*models.Article, error) {
	return s.repo.GetByID(id)
}
