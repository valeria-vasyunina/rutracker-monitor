package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/valeria-vasyunina/rutracker-monitor/internal/parser"
)

func main() {
	_ = godotenv.Load()

	solverURL := os.Getenv("SOLVER_URL")
	if solverURL == "" {
		log.Fatal("SOLVER_URL не задан в переменных окружения или файле .env")
	}

	testURL := "https://rutracker.org/forum/viewtopic.php?t=6215862"
	fetcher := parser.NewSolverFetcher(solverURL)

	fmt.Println("Загружаем данные раздачи через серверный solver...")
	topic, err := fetcher.FetchTopic(context.Background(), testURL)
	if err != nil {
		log.Fatalf("Ошибка получения данных: %v", err)
	}

	fmt.Println("Успешно!")
	fmt.Printf("Название: %s\n", topic.Title)
	fmt.Printf("Размер:   %s\n", topic.Size)
	fmt.Printf("Хеш:      %s\n", topic.InfoHash)
}
