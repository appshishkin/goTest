package main

import (
	// Контексты нужны для graceful shutdown с таймаутом.
	"context"
	// Стандартный универсальный пакет для работы с SQL-драйверами.
	"database/sql"
	// Логирование старта/ошибок сервиса.
	"log"
	// HTTP-сервер и обработчики.
	"net/http"
	// Подписка на системные сигналы завершения.
	"os/signal"
	// Константы сигналов (SIGINT, SIGTERM).
	"syscall"
	// Таймауты сервера и shutdown.
	"time"

	// Side-effect import: регистрирует sqlite-драйвер в database/sql.
	_ "modernc.org/sqlite"

	// Локальный in-memory кеш.
	"link-storage-service/internal/cache"
	// Загрузка конфигурации из env.
	"link-storage-service/internal/config"
	// HTTP-слой (роуты + хендлеры).
	"link-storage-service/internal/httpapi"
	// Реализация repository на SQLite.
	"link-storage-service/internal/repository/sqlite"
	// Бизнес-логика сервиса.
	"link-storage-service/internal/service"
)

func main() {
	// 1) Читаем конфигурацию (адрес сервера и путь к БД).
	cfg := config.Load()

	// 2) Открываем подключение к SQLite.
	db, err := sql.Open("sqlite", cfg.DBPath)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	// В конце работы приложения обязательно закрываем БД.
	defer db.Close()

	// 3) Создаем repository и поднимаем схему таблиц.
	repo := sqlite.NewLinkRepository(db)
	if err := repo.InitSchema(); err != nil {
		log.Fatalf("init schema: %v", err)
	}

	// 4) Собираем зависимости приложения по слоям:
	// cache -> service -> http handler.
	c := cache.NewMemoryLinkCache()
	svc := service.NewLinkService(repo, c)
	h := httpapi.NewHandler(svc)

	// 5) Конфигурируем HTTP-сервер и таймауты.
	server := &http.Server{
		Addr:         cfg.ServerAddr,
		Handler:      h.Routes(),
		// Защита от "медленных" клиентов и зависших соединений.
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	// 6) Запускаем сервер в отдельной goroutine,
	// чтобы основной поток мог ожидать сигнал завершения.
	go func() {
		log.Printf("server listening on %s", cfg.ServerAddr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	// 7) Ждем SIGINT/SIGTERM (Ctrl+C или остановка контейнера/процесса).
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	// 8) Делаем graceful shutdown с таймаутом 10 секунд:
	// даем активным запросам завершиться корректно.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
