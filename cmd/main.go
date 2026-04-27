package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/CMPNION/test_task/internal/client"
	"github.com/CMPNION/test_task/internal/exporter"
	"github.com/CMPNION/test_task/internal/models"
	"github.com/CMPNION/test_task/internal/parser"
)

func main() {
	// Define command-line flags
	proxyURL := flag.String("proxy", "", "HTTP proxy URL (e.g., http://proxy.example.com:8080)")
	storeID := flag.String("store", "0001000000", "Store ID for filtering")
	storeAddress := flag.String("address", "Москва", "Store address/city for delivery")
	timeout := flag.Duration("timeout", 30*time.Second, "Request timeout")
	maxRetries := flag.Int("retries", 3, "Maximum number of retries")
	outputDir := flag.String("output", "./output", "Output directory for results")
	verbose := flag.Bool("verbose", false, "Verbose logging")

	flag.Parse()

	// Create output directory if it doesn't exist
	if err := os.MkdirAll(*outputDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create output directory: %v\n", err)
		os.Exit(1)
	}

	// Create logger
	logger := parser.NewSimpleLogger(*verbose)

	// Print welcome message
	printWelcome()

	// Create HTTP client configuration
	httpConfig := client.ClientConfig{
		ProxyURL:          *proxyURL,
		Timeout:           *timeout,
		MaxRetries:        *maxRetries,
		RetryDelay:        1 * time.Second,
		BackoffMultiplier: 2.0,
		UserAgent:         "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
		DefaultHeaders: map[string]string{
			"Accept":          "application/json, text/plain, */*",
			"Accept-Language": "ru-RU,ru;q=0.9",
			"Cache-Control":   "no-cache",
		},
	}

	// Create HTTP client
	httpClient, err := client.NewHTTPClient(httpConfig)
	if err != nil {
		logger.Error("Failed to create HTTP client: %v", err)
		os.Exit(1)
	}
	defer httpClient.Close()

	// Create parser configuration
	config := &models.ParserConfig{
		Store: &models.Store{
			ID:       *storeID,
			Name:     "Лента",
			BaseURL:  "https://lenta.com",
			Location: *storeAddress,
		},
		ProxyURL:   *proxyURL,
		UserAgent:  "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
		Timeout:    *timeout,
		MaxRetries: *maxRetries,
		RetryDelay: 1 * time.Second,
	}

	logger.Info("Configuration:")
	logger.Info("  Store: %s (%s)", config.Store.Name, config.Store.Location)
	logger.Info("  Store ID: %s", config.Store.ID)
	if *proxyURL != "" {
		logger.Info("  Proxy: %s", *proxyURL)
	}
	logger.Info("  Timeout: %v", *timeout)
	logger.Info("  Max retries: %d", *maxRetries)
	logger.Info("")

	// Create parser
	parserInstance := parser.NewLentaParser(httpClient, config)

	// Setup context with cancellation
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		logger.Info("Shutting down...")
		cancel()
		os.Exit(130)
	}()

	// Get available categories
	logger.Info("Fetching available categories...")
	availableCategories, err := parserInstance.GetAvailableCategories(ctx)
	if err != nil {
		logger.Error("Failed to get available categories: %v", err)
		os.Exit(1)
	}

	logger.Info("Found %d categories\n", len(availableCategories))

	// Parse first 2 categories as demonstration
	var categoriesToParse []models.Category
	if len(availableCategories) > 2 {
		categoriesToParse = availableCategories[:2]
	} else {
		categoriesToParse = availableCategories
	}

	logger.Info("Parsing %d categories...\n", len(categoriesToParse))

	// Parse categories
	results := make([]models.ParsingResult, 0)
	for _, category := range categoriesToParse {
		result, err := parserInstance.ParseCategory(ctx, category)
		if err != nil {
			logger.Error("Failed to parse category %s: %v", category.Name, err)
			continue
		}
		results = append(results, *result)
	}

	// Print report
	exporter.PrintReport(results)

	// Export results
	logger.Info("Exporting results...")

	// Export to JSON
	jsonPath := fmt.Sprintf("%s/products_%d.json", *outputDir, time.Now().Unix())
	if err := exporter.ExportToJSON(results, jsonPath, true); err != nil {
		logger.Error("Failed to export JSON: %v", err)
	}

	// Export to CSV
	csvPath := fmt.Sprintf("%s/products_%d.csv", *outputDir, time.Now().Unix())
	if err := exporter.ExportToCSV(results, csvPath); err != nil {
		logger.Error("Failed to export CSV: %v", err)
	}

	logger.Info("All results exported to: %s\n", *outputDir)

	// Print summary
	printSummary(results)
}

func printWelcome() {
	fmt.Println("╔════════════════════════════════════════════════════════════════╗")
	fmt.Println("║          PARSER FOR COLLECTING PRODUCT INFORMATION            ║")
	fmt.Println("║                    Lenta.com Edition                          ║")
	fmt.Println("╚════════════════════════════════════════════════════════════════╝\n")
}

func printSummary(results []models.ParsingResult) {
	fmt.Println("\n╔════════════════════════════════════════════════════════════════╗")
	fmt.Println("║                          SUMMARY                              ║")
	fmt.Println("╚════════════════════════════════════════════════════════════════╝\n")

	totalProducts := 0
	successCount := 0

	for _, result := range results {
		totalProducts += len(result.Products)
		if result.Success {
			successCount++
		}
	}

	fmt.Printf("Total products collected: %d\n", totalProducts)
	fmt.Printf("Categories processed: %d\n", len(results))
	fmt.Printf("Successful: %d\n\n", successCount)

	// Show sample products
	if totalProducts > 0 {
		fmt.Println("Sample products:")
		shown := 0
		for _, result := range results {
			for i, product := range result.Products {
				if i >= 3 {
					break
				}
				fmt.Printf("  • %s (%.2f RUB)\n", product.Name, product.Price)
				fmt.Printf("    URL: %s\n\n", product.URL)
				shown++
				if shown >= 6 {
					break
				}
			}
			if shown >= 6 {
				break
			}
		}
	}

	fmt.Println("✓ Parsing completed successfully")
}
