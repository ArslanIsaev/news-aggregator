package models

import "time"

type Article struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Title       string    `json:"title"`
	URL         string    `json:"url" gorm:"unique"`
	Source      string    `json:"source"`
	Category    string    `json:"category"`
	PublishedAt time.Time `json:"published_at"`
	CreatedAt   time.Time `json:"created_at"`
}

type User struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Email     string    `json:"email" gorm:"unique"`
	Password  string    `json:"-" gorm:"not null"`
	CreatedAt time.Time `json:"created_at"`
}

type Subscription struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	UserID    uint      `json:"user_id"`
	Category  string    `json:"category"`
	CreatedAt time.Time `json:"created_at"`
}

type RSSSource struct {
	URL      string
	Category string
	Name     string
}

var RSSFeeds = []RSSSource{
	{URL: "https://feeds.lenta.ru/lenta/news", Category: "news", Name: "lenta.ru"},
	{URL: "https://habr.com/ru/rss/articles/", Category: "tech", Name: "habr.com"},
	{URL: "https://www.vedomosti.ru/rss/news", Category: "business", Name: "vedomosti.ru"},
}

type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type TokenResponse struct {
	Token string `json:"token"`
}
