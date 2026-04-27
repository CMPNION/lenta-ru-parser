package exporter

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/CMPNION/test_task/internal/models"
)

// ExportToJSON экспортирует результаты парсинга в JSON формат
func ExportToJSON(results []models.ParsingResult, filePath string, pretty bool) error {
	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	exportData := map[string]interface{}{
		"exported_at":          time.Now(),
		"total_products":       countTotalProducts(results),
		"categories_processed": len(results),
		"results":              results,
	}

	encoder := json.NewEncoder(file)
	if pretty {
		encoder.SetIndent("", "  ")
	}

	if err := encoder.Encode(exportData); err != nil {
		return fmt.Errorf("failed to encode JSON: %w", err)
	}

	fmt.Printf("✓ JSON export completed: %s\n", filePath)
	return nil
}

// ExportToCSV экспортирует результаты парсинга в CSV формат
func ExportToCSV(results []models.ParsingResult, filePath string) error {
	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Запись заголовков
	headers := []string{
		"Store",
		"Category",
		"Product Name",
		"Price (RUB)",
		"Old Price",
		"URL",
		"Available",
		"Image URL",
		"Parsed At",
	}

	if err := writer.Write(headers); err != nil {
		return fmt.Errorf("failed to write headers: %w", err)
	}

	// Запись данных товаров
	for _, result := range results {
		for _, product := range result.Products {
			oldPrice := ""
			if product.OldPrice != nil {
				oldPrice = fmt.Sprintf("%.2f", *product.OldPrice)
			}

			available := "No"
			if product.Availability {
				available = "Yes"
			}

			record := []string{
				product.Store,
				product.Category,
				product.Name,
				fmt.Sprintf("%.2f", product.Price),
				oldPrice,
				product.URL,
				available,
				product.ImageURL,
				product.ParsedAt.Format("2006-01-02 15:04:05"),
			}

			if err := writer.Write(record); err != nil {
				return fmt.Errorf("failed to write record: %w", err)
			}
		}
	}

	fmt.Printf("✓ CSV export completed: %s\n", filePath)
	return nil
}

// PrintReport выводит красивый текстовый отчет о результатах парсинга
func PrintReport(results []models.ParsingResult) {
	fmt.Println("\n╔════════════════════════════════════════════════════════════════╗")
	fmt.Println("║            ОТЧЕТ О РЕЗУЛЬТАТАХ ПАРСИНГА ТОВАРОВ              ║")
	fmt.Println("╚════════════════════════════════════════════════════════════════╝\n")

	totalProducts := 0
	totalTime := time.Duration(0)
	successCount := 0

	for _, result := range results {
		status := "✓ Success"
		if !result.Success {
			status = fmt.Sprintf("✗ Failed: %s", result.ErrorMsg)
		} else {
			successCount++
		}

		fmt.Printf("📦 %s\n", result.Category)
		fmt.Printf("   Store: %s | Products: %d | Status: %s\n",
			result.Store, len(result.Products), status)
		fmt.Printf("   Duration: %v\n\n", result.Duration)

		totalProducts += len(result.Products)
		totalTime += result.Duration
	}

	fmt.Println("─────────────────────────────────────────────────────────────────")
	fmt.Printf("Total products collected: %d\n", totalProducts)
	fmt.Printf("Success rate: %d/%d categories\n", successCount, len(results))
	fmt.Printf("Total parsing time: %v\n", totalTime)
	fmt.Println("─────────────────────────────────────────────────────────────────\n")
}

// countTotalProducts подсчитывает общее количество товаров
func countTotalProducts(results []models.ParsingResult) int {
	total := 0
	for _, result := range results {
		total += len(result.Products)
	}
	return total
}
