package main

import (
	"database/sql"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	_ "github.com/go-sql-driver/mysql"

	"go_backend/config"
	"go_backend/database"
	"go_backend/seed"
)

func main() {
	config.Load()

	// Create database if not exists
	dsnNoDB := config.AppConfig.DBUser + ":" + config.AppConfig.DBPassword +
		"@tcp(" + config.AppConfig.DBHost + ")/"
	dbInit, err := sql.Open("mysql", dsnNoDB)
	if err != nil {
		log.Fatal(err)
	}
	_, err = dbInit.Exec("CREATE DATABASE IF NOT EXISTS `" + config.AppConfig.DBName + "`")
	if err != nil {
		log.Fatal(err)
	}
	dbInit.Close()

	// Connect to the newly created database
	database.Connect()

	// Run migrations in order
	migrateDir := "database/migrations"
	files, err := os.ReadDir(migrateDir)
	if err != nil {
		log.Fatal(err)
	}
	var sqlFiles []string
	for _, f := range files {
		if strings.HasSuffix(f.Name(), ".sql") {
			sqlFiles = append(sqlFiles, f.Name())
		}
	}
	sort.Strings(sqlFiles)
	for _, f := range sqlFiles {
		content, err := os.ReadFile(filepath.Join(migrateDir, f))
		if err != nil {
			log.Fatal(err)
		}
		_, err = database.DB.Exec(string(content))
		if err != nil {
			log.Fatal("Migration failed", f, err)
		}
		log.Println("Applied migration:", f)
	}

	// Seed initial data
	seed.Run()
	log.Println("Setup completed!")
}