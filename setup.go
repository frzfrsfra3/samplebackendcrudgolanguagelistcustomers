package main

import (
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"iptv-backend/config"
	"iptv-backend/database"
	"iptv-backend/seed"
)

func main() {
	config.Load()

	// Create database if not exists by connecting without DB name
	dsnNoDB := config.AppConfig.DBUser + ":" + config.AppConfig.DBPassword + "@tcp(" + config.AppConfig.DBHost + ")/"
	dbInit, err := sql.Open("mysql", dsnNoDB)
	if err != nil { log.Fatal(err) }
	_, err = dbInit.Exec("CREATE DATABASE IF NOT EXISTS `" + config.AppConfig.DBName + "`")
	if err != nil { log.Fatal(err) }
	dbInit.Close()

	database.Connect()

	// Run migrations
	migrateDir := "database/migrations"
	files, err := os.ReadDir(migrateDir)
	if err != nil { log.Fatal(err) }
	var sqlFiles []string
	for _, f := range files {
		if strings.HasSuffix(f.Name(), ".sql") {
			sqlFiles = append(sqlFiles, f.Name())
		}
	}
	sort.Strings(sqlFiles)
	for _, f := range sqlFiles {
		content, err := os.ReadFile(filepath.Join(migrateDir, f))
		if err != nil { log.Fatal(err) }
		_, err = database.DB.Exec(string(content))
		if err != nil { log.Fatal("Migration failed", f, err) }
		log.Println("Applied migration:", f)
	}

	// Run seeds
	seed.Run()
	log.Println("Setup completed!")
}