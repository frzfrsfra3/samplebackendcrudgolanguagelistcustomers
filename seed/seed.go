package seed

import (
	"database/sql"
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/bxcodec/faker/v3"
	"golang.org/x/crypto/bcrypt"

	"iptv-backend/config"
	"iptv-backend/database"
)

func Run() {
	cfg := config.AppConfig
	db := database.DB

	// Clear data in correct order
	db.Exec("SET FOREIGN_KEY_CHECKS=0")
	db.Exec("TRUNCATE streams")
	db.Exec("TRUNCATE tv")
	db.Exec("TRUNCATE tv_profiles")
	db.Exec("TRUNCATE users")
	db.Exec("SET FOREIGN_KEY_CHECKS=1")

	// Admin user
	hashed, _ := bcrypt.GenerateFromPassword([]byte("password"), 10)
	res, err := db.Exec("INSERT INTO users (name, email, password, last_name) VALUES (?, ?, ?, ?)",
		"Admin", "admin@example.com", string(hashed), "")
	if err != nil {
		log.Fatal("seed users:", err)
	}
	adminID, _ := res.LastInsertId()

	// Profiles
	profiles := []struct {
		Title, Type string
		Days        int
		Price       float64
	}{
		{"Basic Package", "basic", 30, 25.00},
		{"Standard Package", "standard", 30, 45.00},
		{"Premium Package", "premium", 30, 65.00},
		{"Ultra Package", "ultra", 30, 90.00},
	}
	var profileIDs []int64
	for _, p := range profiles {
		res, err := db.Exec("INSERT INTO tv_profiles (title, profile_type, days, price_usd) VALUES (?, ?, ?, ?)",
			p.Title, p.Type, p.Days, p.Price)
		if err != nil {
			log.Fatal("seed profiles:", err)
		}
		id, _ := res.LastInsertId()
		profileIDs = append(profileIDs, id)
	}

	// 1000 random TV customers
	now := time.Now()
	for i := 0; i < 1000; i++ {
		first := faker.FirstName()
		last := faker.LastName()
		phone := "+963 9" + fmt.Sprintf("%08d", rand.Intn(100000000))
		username := fmt.Sprintf("%s%d%s%d", phone[len(phone)-4:], now.Unix()%10000, rand.Intn(1000), "samtv")
		pass := "tvpass123"
		hashedPass, _ := bcrypt.GenerateFromPassword([]byte(pass), 10)

		profileID := profileIDs[rand.Intn(len(profileIDs))]
		expired := time.Now().AddDate(0, 0, 30) // all 30 days for simplicity

		_, err := db.Exec(`INSERT INTO tv 
			(first_name, last_name, username, password, phone_number, profile_id, expired_date, 
			 mac_address, device_number, status, activate_status, activated_date, activated_by_id)
			VALUES (?, ?, ?, ?, ?, ?, ?, NULL, ?, 1, 'active', ?, ?)`,
			first, last, username, string(hashedPass), phone, profileID,
			expired.Format("2006-01-02"),
			fmt.Sprintf("DEV%06d", i+1),
			time.Now().Format("2006-01-02"),
			adminID,
		)
		if err != nil {
			log.Printf("seed tv row %d: %v", i, err)
		}
	}
	log.Println("Seed data inserted (admin, 4 profiles, 1000 TV customers)")
}