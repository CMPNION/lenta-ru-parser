package models

import (
	"time"
)

// Product представляет информацию о товаре
type Product struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Price        float64   `json:"price"`
	OldPrice     *float64  `json:"old_price,omitempty"`
	Currency     string    `json:"currency"`
	URL          string    `json:"url"`
	ImageURL     string    `json:"image_url,omitempty"`
	Description  string    `json:"description,omitempty"`
	Category     string    `json:"category"`
	Store        string    `json:"store"`
	Availability bool      `json:"availability"`
	Rating       *float64  `json:"rating,omitempty"`
	Reviews      *int      `json:"reviews,omitempty"`
	ParsedAt     time.Time `json:"parsed_at"`
}

// Category представляет категорию товаров
type Category struct {
	ID          string
	Name        string
	URL         string
	Description string
}

// Store представляет информацию о магазине
type Store struct {
	ID       string
	Name     string
	BaseURL  string
	Location string // Адрес доставки или город
}

// ParserConfig содержит конфигурацию для парсера
type ParserConfig struct {
	Store          *Store
	Categories     []Category
	ProxyURL       string
	UserAgent      string
	Timeout        time.Duration
	MaxRetries     int
	RetryDelay     time.Duration
	CacheDir       string
	VerboseLogging bool
}

// ParsingResult представляет результат парсинга
type ParsingResult struct {
	Store      string
	Category   string
	Products   []Product
	TotalCount int
	ErrorCount int
	StartTime  time.Time
	EndTime    time.Time
	Duration   time.Duration
	Success    bool
	ErrorMsg   string
}

// ExportFormat определяет формат экспорта данных
type ExportFormat string

const (
	ExportFormatJSON ExportFormat = "json"
	ExportFormatCSV  ExportFormat = "csv"
	ExportFormatXML  ExportFormat = "xml"
)

// ExportConfig содержит конфигурацию для экспорта
type ExportConfig struct {
	Format   ExportFormat
	FilePath string
	Pretty   bool
}
