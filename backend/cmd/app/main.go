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

	"github.com/jackc/pgx/v5/pgxpool"

	"taskdashboard/internal/clock"
	"taskdashboard/internal/config"
	"taskdashboard/internal/httpapi"
	"taskdashboard/internal/migrate"
	"taskdashboard/internal/seed"
	"taskdashboard/migrations"
)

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

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		return fmt.Errorf("нет связи с БД: %w", err)
	}

	switch cmd {
	case "migrate":
		applied, err := migrate.Up(ctx, pool, migrations.FS)
		if err != nil {
			return err
		}
		if len(applied) == 0 {
			log.Print("миграции уже применены")
		}
		for _, v := range applied {
			log.Printf("применена %s", v)
		}
		return nil

	case "seed":
		res, err := seed.Run(ctx, pool, clock.System{}, cfg.SeedPassword)
		if err != nil {
			return err
		}
		log.Printf("сид: отделов +%d, пользователей +%d, поручений +%d (уже были: %d), событий +%d",
			res.Departments, res.Users, res.Orders, res.SkippedOrders, res.Events)
		return nil

	case "serve":
		srv := &http.Server{Addr: cfg.HTTPAddr, Handler: httpapi.New(pool), ReadHeaderTimeout: 5 * time.Second}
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
