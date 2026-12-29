// Команда app: migrate | seed | serve.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"taskdashboard/internal/clock"
	"taskdashboard/internal/config"
	"taskdashboard/internal/database"
	"taskdashboard/internal/filestore"
	"taskdashboard/internal/handler"
	"taskdashboard/internal/migrate"
	"taskdashboard/internal/repository"
	"taskdashboard/internal/router"
	"taskdashboard/internal/seed"
	"taskdashboard/internal/service"
	"taskdashboard/migrations"
)

const sessionTTL = 12 * time.Hour

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "использование: app migrate | seed | serve")
		os.Exit(2)
	}
	if err := run(os.Args[1]); err != nil {
		log.Fatal(err)
	}
}

func run(cmd string) error {
	if err := config.LoadDotEnv(".env"); err != nil {
		return err
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	switch cmd {
	case "migrate":
		return migrate.Auto(ctx, pool, migrations.FS, log.Printf)

	case "seed":
		res, err := seed.Run(ctx, pool, clock.System{}, cfg.SeedPassword)
		if err != nil {
			return err
		}
		if res.ForeignAssignments > 0 {
			log.Printf("ВНИМАНИЕ: в базе уже есть поручения (%d), а демо-набора среди них нет. "+
				"Поручения и проекты не добавлены, чтобы не смешивать данные. Для демо заведите новую базу.",
				res.ForeignAssignments)
		}
		if res.ExistingUsers > 0 {
			log.Printf("пароли существующих пользователей не изменены (таких: %d); чтобы войти по новому паролю, заведите новую базу", res.ExistingUsers)
		}
		log.Printf("сид: отделов +%d, пользователей +%d, проектов +%d (дополнено старых: %d, срок договора проставлен: %d), поручений +%d (уже были: %d), событий +%d",
			res.Departments, res.Users, res.Projects, res.ProjectsFilled, res.ContractsFilled, res.Assignments, res.SkippedAssignments, res.Events)
		return nil

	case "serve":
		if err := cfg.ValidateServe(); err != nil {
			return err
		}
		// перед стартом доводим схему до актуальной; при ошибке сервер не запускается. Сид сам не запускается.
		if err := migrate.Auto(ctx, pool, migrations.FS, log.Printf); err != nil {
			return fmt.Errorf("запуск остановлен: %w", err)
		}
		authSvc, err := service.NewAuthService(repository.NewUserRepository(pool), cfg.JWTSecret, sessionTTL, clock.System{})
		if err != nil {
			return err
		}
		healthSvc := service.NewHealthService(repository.NewHealthRepository(pool))
		files, err := filestore.New(cfg.UploadDir)
		if err != nil {
			return err
		}
		assignmentRepo := repository.NewAssignmentRepository(pool)
		assignmentSvc := service.NewAssignmentService(assignmentRepo, files, clock.System{})
		dashboardSvc := service.NewDashboardService(assignmentRepo, clock.System{})
		userRepo := repository.NewUserRepository(pool)
		handlers := handler.Handlers{
			Health: handler.NewHealthHandler(healthSvc),
			Auth: handler.NewAuthHandler(authSvc, handler.AuthOptions{
				SessionTTL:   sessionTTL,
				CookieSecure: cfg.CookieSecure,
				DevLogin:     cfg.DevMode,
			}),
			Assignments: handler.NewAssignmentHandler(assignmentSvc),
			Dashboard:   handler.NewDashboardHandler(dashboardSvc),
			Journal:     handler.NewJournalHandler(service.NewJournalService(assignmentRepo, clock.System{})),
			Departments: handler.NewDepartmentHandler(service.NewDepartmentService(assignmentRepo, clock.System{})),
			Projects:    handler.NewProjectHandler(service.NewProjectService(assignmentRepo, clock.System{})),
			Notifications: handler.NewNotificationHandler(
				service.NewNotificationService(assignmentRepo, clock.System{})),
			Users: handler.NewUserHandler(service.NewUserService(userRepo, clock.System{})),
		}
		if cfg.DevMode {
			log.Print("APP_ENV=dev: включён быстрый вход по ролям без пароля")
		}
		// Таймауты с запасом под файл до 10 МБ: 2 минуты на чтение — это 10 МБ даже на ~0,7 Мбит/с.
		// Отсчёт WriteTimeout начинается после заголовков запроса и включает чтение тела,
		// поэтому он больше ReadTimeout: после загрузки остаётся время на ответ и скачивание.
		srv := &http.Server{
			Addr:              cfg.HTTPAddr,
			Handler:           router.New(handlers, authSvc),
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       2 * time.Minute,
			WriteTimeout:      3 * time.Minute,
			IdleTimeout:       2 * time.Minute,
		}
		go func() {
			<-ctx.Done()
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = srv.Shutdown(shutdownCtx)
		}()
		log.Printf("слушаю http://%s", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
	return fmt.Errorf("неизвестная команда %q (ожидается migrate | seed | serve)", cmd)
}
