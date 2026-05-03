package scheduler

import (
	"fmt"

	"github.com/robfig/cron/v3"
	"github.com/yourusername/news-aggregator/internal/service"
)

func StartRSSScheduler(articleService *service.ArticleService) {
	c := cron.New()

	_, err := c.AddFunc("@every 1h", func() {
		fmt.Println("Cron: запускаем парсинг RSS...")
		articleService.FetchAndSaveAll()
	})

	if err != nil {
		fmt.Printf("Ошибка при добавлении cron-задачи: %v\n", err)
		return
	}

	c.Start()
	fmt.Println("RSS-планировщик запущен, парсинг каждый час")
}
