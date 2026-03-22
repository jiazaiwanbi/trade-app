package main

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jiazaiwanbi/second-hand-platform/internal/platform/config"
	"golang.org/x/crypto/bcrypt"
)

type migrationFile struct {
	Version   int
	Direction string
	Path      string
}

type seedListing struct {
	title       string
	description string
	priceCents  int64
	imageURL    string
	status      string
}

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: go run ./cmd/migrate [up|down|version|force <version>|init]")
	}

	cfg, err := config.LoadForMigrate()
	if err != nil {
		log.Fatal(err)
	}

	db, err := sql.Open("pgx", cfg.Postgres.URL())
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	if err := ensureSchemaMigrationsTable(db); err != nil {
		log.Fatal(err)
	}

	switch os.Args[1] {
	case "up":
		if err := migrateUp(db); err != nil {
			log.Fatal(err)
		}
	case "down":
		if err := migrateDown(db); err != nil {
			log.Fatal(err)
		}
	case "version":
		version, dirty, err := currentVersion(db)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("version=%d dirty=%t\n", version, dirty)
	case "force":
		if len(os.Args) < 3 {
			log.Fatal("usage: go run ./cmd/migrate force <version>")
		}
		version, err := strconv.Atoi(os.Args[2])
		if err != nil {
			log.Fatalf("parse version: %v", err)
		}
		if err := forceVersion(db, version, false); err != nil {
			log.Fatal(err)
		}
	case "init":
		if err := initDatabase(db); err != nil {
			log.Fatal(err)
		}
	default:
		log.Fatalf("unsupported command: %s", os.Args[1])
	}
}

func initDatabase(db *sql.DB) error {
	if _, err := db.Exec(`DROP SCHEMA IF EXISTS public CASCADE; CREATE SCHEMA public;`); err != nil {
		return fmt.Errorf("reset public schema: %w", err)
	}

	if err := ensureSchemaMigrationsTable(db); err != nil {
		return err
	}

	if err := migrateUp(db); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}

	if err := seedInitialData(db); err != nil {
		return fmt.Errorf("seed initial data: %w", err)
	}

	return nil
}

func seedInitialData(db *sql.DB) error {
	adminPasswordHash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash admin password: %w", err)
	}
	user1PasswordHash, err := bcrypt.GenerateFromPassword([]byte("user123"), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash user1 password: %w", err)
	}
	user2PasswordHash, err := bcrypt.GenerateFromPassword([]byte("user123"), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash user2 password: %w", err)
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := insertUser(tx, "admin@example.com", string(adminPasswordHash), "admin", "admin"); err != nil {
		return err
	}
	user1ID, err := insertUser(tx, "user1@example.com", string(user1PasswordHash), "user1", "user")
	if err != nil {
		return err
	}
	if _, err := insertUser(tx, "user2@example.com", string(user2PasswordHash), "user2", "user"); err != nil {
		return err
	}

	user1Listings := []seedListing{
		{title: "自行车", description: "九成新的城市通勤自行车", priceCents: 500, imageURL: "bike.jpg", status: "published"},
		{title: "软件工程书本", description: "软件工程课程教材，内容完整有少量笔记", priceCents: 35, imageURL: "book.jpg", status: "published"},
		{title: "笔记本", description: "轻薄办公笔记本，适合日常学习使用", priceCents: 2800, imageURL: "computer.jpg", status: "published"},
		{title: "台灯", description: "宿舍学习台灯，亮度可调", priceCents: 45, imageURL: "lamp.jpg", status: "published"},
		{title: "键盘", description: "有线机械键盘，手感良好", priceCents: 120, imageURL: "keyboard.jpg", status: "published"},
	}
	for _, item := range user1Listings {
		if err := insertListing(tx, user1ID, item.title, item.description, item.priceCents, item.imageURL, item.status); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func insertUser(tx *sql.Tx, email string, passwordHash string, nickname string, role string) (int64, error) {
	var id int64
	err := tx.QueryRow(`
		INSERT INTO users (email, password_hash, nickname, bio, role, status)
		VALUES ($1, $2, $3, '', $4, 'active')
		RETURNING id
	`, email, passwordHash, nickname, role).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("insert user %s: %w", email, err)
	}
	return id, nil
}

func insertListing(tx *sql.Tx, sellerID int64, title string, description string, priceCents int64, imageURL string, status string) error {
	_, err := tx.Exec(`
		INSERT INTO listings (seller_id, category_id, title, description, price_cents, image_urls, status)
		VALUES ($1, NULL, $2, $3, $4, $5, $6)
	`, sellerID, title, description, priceCents, []string{imageURL}, status)
	if err != nil {
		return fmt.Errorf("insert listing %s: %w", title, err)
	}
	return nil
}

func migrateUp(db *sql.DB) error {
	version, dirty, err := currentVersion(db)
	if err != nil {
		return err
	}
	if dirty {
		return fmt.Errorf("dirty database version %d", version)
	}

	files, err := migrationFiles("up")
	if err != nil {
		return err
	}

	for _, file := range files {
		if file.Version <= version {
			continue
		}
		if err := applyMigration(db, file); err != nil {
			return err
		}
		version = file.Version
	}

	return nil
}

func migrateDown(db *sql.DB) error {
	version, dirty, err := currentVersion(db)
	if err != nil {
		return err
	}
	if dirty {
		return fmt.Errorf("dirty database version %d", version)
	}
	if version == 0 {
		return nil
	}

	files, err := migrationFiles("down")
	if err != nil {
		return err
	}

	for _, file := range files {
		if file.Version == version {
			return applyMigration(db, file)
		}
	}

	return fmt.Errorf("down migration for version %d not found", version)
}

func applyMigration(db *sql.DB, file migrationFile) error {
	content, err := os.ReadFile(file.Path)
	if err != nil {
		return err
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(string(content)); err != nil {
		_ = setVersionTx(tx, file.Version, true)
		return fmt.Errorf("apply migration %s: %w", filepath.Base(file.Path), err)
	}

	nextVersion := file.Version
	if file.Direction == "down" {
		nextVersion = file.Version - 1
	}

	if err := setVersionTx(tx, nextVersion, false); err != nil {
		return err
	}

	return tx.Commit()
}

func migrationFiles(direction string) ([]migrationFile, error) {
	dir, err := migrationsDir()
	if err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	files := make([]migrationFile, 0)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		parts := strings.Split(name, "_")
		if len(parts) < 2 {
			continue
		}
		version, err := strconv.Atoi(parts[0])
		if err != nil {
			continue
		}
		if !strings.HasSuffix(name, "."+direction+".sql") {
			continue
		}
		files = append(files, migrationFile{Version: version, Direction: direction, Path: filepath.Join(dir, name)})
	}

	sort.Slice(files, func(i, j int) bool {
		if direction == "down" {
			return files[i].Version > files[j].Version
		}
		return files[i].Version < files[j].Version
	})

	return files, nil
}

func migrationsDir() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	candidates := []string{
		filepath.Join(cwd, "db", "migrations"),
		filepath.Join(cwd, "..", "..", "db", "migrations"),
	}
	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("db/migrations not found from %s", cwd)
}

func ensureSchemaMigrationsTable(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version BIGINT NOT NULL PRIMARY KEY,
			dirty BOOLEAN NOT NULL
		)
	`)
	return err
}

func currentVersion(db *sql.DB) (int, bool, error) {
	row := db.QueryRow(`SELECT version, dirty FROM schema_migrations LIMIT 1`)
	var version int
	var dirty bool
	if err := row.Scan(&version, &dirty); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, false, nil
		}
		return 0, false, err
	}
	return version, dirty, nil
}

func forceVersion(db *sql.DB, version int, dirty bool) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := setVersionTx(tx, version, dirty); err != nil {
		return err
	}
	return tx.Commit()
}

func setVersionTx(tx *sql.Tx, version int, dirty bool) error {
	if _, err := tx.Exec(`TRUNCATE schema_migrations`); err != nil {
		return err
	}
	if version == 0 && !dirty {
		return nil
	}
	_, err := tx.Exec(`INSERT INTO schema_migrations (version, dirty) VALUES ($1, $2)`, version, dirty)
	return err
}
