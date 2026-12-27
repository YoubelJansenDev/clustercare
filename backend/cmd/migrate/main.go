package main

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/clustercare/backend/internal/config"
	"github.com/clustercare/backend/migrations"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	if !strings.EqualFold(os.Getenv("APP_ENV"), "production") {
		_ = config.LoadDotEnv(".env")
	}

	dbURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dbURL == "" {
		panic("DATABASE_URL wajib diisi untuk menjalankan migrasi")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		panic("gagal terhubung ke database: " + err.Error())
	}
	defer pool.Close()

	if _, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version    VARCHAR(255) PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`); err != nil {
		panic("gagal menyiapkan tabel schema_migrations: " + err.Error())
	}

	entries, err := fs.ReadDir(migrations.Files, ".")
	if err != nil {
		panic("gagal membaca file migrasi: " + err.Error())
	}

	var upFiles []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".up.sql") {
			upFiles = append(upFiles, e.Name())
		}
	}
	sort.Strings(upFiles)

	for _, name := range upFiles {
		var alreadyApplied bool
		if err := pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version = $1)`, name).Scan(&alreadyApplied); err != nil {
			panic(err)
		}
		if alreadyApplied {
			fmt.Printf("skip  : %s (sudah diterapkan)\n", name)
			continue
		}

		sqlBytes, err := migrations.Files.ReadFile(name)
		if err != nil {
			panic(err)
		}

		tx, err := pool.Begin(ctx)
		if err != nil {
			panic(err)
		}
		if _, err := tx.Exec(ctx, string(sqlBytes)); err != nil {
			_ = tx.Rollback(ctx)
			panic(fmt.Sprintf("gagal menjalankan migrasi %s: %v", name, err))
		}
		if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations (version) VALUES ($1)`, name); err != nil {
			_ = tx.Rollback(ctx)
			panic(err)
		}
		if err := tx.Commit(ctx); err != nil {
			panic(err)
		}
		fmt.Printf("apply : %s\n", name)
	}
	fmt.Println("Migrasi database selesai.")
}
