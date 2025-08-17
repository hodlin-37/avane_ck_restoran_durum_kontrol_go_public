package main

import (
	"database/sql"
	"fmt"
	"restoran_durum_kontrol/request_platform"
	"sync"
	"time"

	_ "github.com/lib/pq" // PostgreSQL driver
)

// containsInt: []int içinde int kontrol eder
func containsInt(slice []int, item int) bool {
	for _, val := range slice {
		if val == item {
			return true
		}
	}
	return false
}

// containsString: []string içinde string kontrol eder
func containsString(slice []string, item string) bool {
	for _, val := range slice {
		if val == item {
			return true
		}
	}
	return false
}

// PostgreSQL bağlantısı için fonksiyon
func connectDB() (*sql.DB, error) {
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=avaneck sslmode=disable",
		"PostgreSQL IP", "PORT", "postgres", "Server Password")
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("DB bağlantı hatası: %v", err)
	}
	err = db.Ping()
	if err != nil {
		return nil, fmt.Errorf("DB ping hatası: %v", err)
	}
	return db, nil
}

// Sabit Zaman Dilimi
var timestamp = time.Now().In(time.FixedZone("GMT+3", 3*60*60))

// Toplu kayıt ekleme fonksiyonu
func logRestaurantBatch(db *sql.DB, records []struct {
	platformName, branchName, brandName, restaurantID string
	isActive                                          bool
}) error {
	if len(records) == 0 {
		return nil
	}

	fmt.Println(timestamp)

	// Toplu INSERT sorgusu
	query := "INSERT INTO restoran_durum_kontrol.restoran_durum_kontrol_log (timestamp, platform_name, branch_name, brand_name, restaurant_id, is_active) VALUES "
	values := []interface{}{}
	placeholders := []string{}

	for i, record := range records {
		startIdx := i * 6 // Her kayıt için 6 parametre
		placeholders = append(placeholders, fmt.Sprintf("($%d, $%d, $%d, $%d, $%d, $%d)", startIdx+1, startIdx+2, startIdx+3, startIdx+4, startIdx+5, startIdx+6))
		values = append(values, timestamp, record.platformName, record.branchName, record.brandName, record.restaurantID, record.isActive)
	}

	query += placeholders[0]
	for _, p := range placeholders[1:] {
		query += fmt.Sprintf(", %s", p)
	}

	_, err := db.Exec(query, values...)
	return err
}

func check_trendyol_missing(db *sql.DB, trendyol_groups []Trendyol_grouped_data) {
	var records []struct {
		platformName, branchName, brandName, restaurantID string
		isActive                                          bool
	}

	for _, group := range trendyol_groups {
		request_ids, err := request_platform.Trendyol(group.Latitude, group.Longitude)
		if err != nil {
			fmt.Printf("Trendyol request hatası (Lat: %.6f, Lon: %.6f): %v\n", group.Latitude, group.Longitude, err)
			continue
		}

		for _, id := range group.Trendyol_ids {
			is_active := containsInt(request_ids, id.Id)
			records = append(records, struct {
				platformName, branchName, brandName, restaurantID string
				isActive                                          bool
			}{
				platformName: "TY",
				branchName:   group.Branch_name,
				brandName:    id.Brand_name,
				restaurantID: fmt.Sprintf("%d", id.Id),
				isActive:     is_active,
			})
		}
	}

	if err := logRestaurantBatch(db, records); err != nil {
		fmt.Printf("Trendyol toplu kayıt hatası: %v\n", err)
	}
}

func check_getir_missing(db *sql.DB, getir_groups []Getir_grouped_data) {
	var records []struct {
		platformName, branchName, brandName, restaurantID string
		isActive                                          bool
	}

	for _, group := range getir_groups {
		request_ids, err := request_platform.Getir(group.Latitude, group.Longitude)
		if err != nil {
			fmt.Printf("Getir request hatası (Lat: %.6f, Lon: %.6f): %v\n", group.Latitude, group.Longitude, err)
			continue
		}

		for _, id := range group.Getir_ids {
			is_active := containsString(request_ids, id.Id)
			if !is_active {
				fmt.Printf("Getir ID bulunamadı. Bireysel kontrol yapılıyor: %s\n", id.Id)
				single_active, err := request_platform.Send_getir_request_single_restaurant(group.Latitude, group.Longitude, id.Id)
				if err != nil {
					fmt.Printf("Getir bireysel kontrol hatası (ID: %s): %v\n", id.Id, err)
					continue
				}
				is_active = single_active[0]
			}
			records = append(records, struct {
				platformName, branchName, brandName, restaurantID string
				isActive                                          bool
			}{
				platformName: "GY",
				branchName:   group.Branch_name,
				brandName:    id.Brand_name,
				restaurantID: id.Id,
				isActive:     is_active,
			})
		}
	}

	if err := logRestaurantBatch(db, records); err != nil {
		fmt.Printf("Getir toplu kayıt hatası: %v\n", err)
	}
}

func check_yemeksepeti_missing(db *sql.DB, yemeksepeti_groups []Yemeksepeti_grouped_data) {
	var records []struct {
		platformName, branchName, brandName, restaurantID string
		isActive                                          bool
	}

	for _, group := range yemeksepeti_groups {
		request_ids, err := request_platform.Yemeksepeti(group.Latitude, group.Longitude)
		if err != nil {
			fmt.Printf("Yemeksepeti request hatası (Lat: %.6f, Lon: %.6f): %v\n", group.Latitude, group.Longitude, err)
			continue
		}

		for _, id := range group.Yemeksepeti_ids {
			is_active := containsString(request_ids, id.Id)
			records = append(records, struct {
				platformName, branchName, brandName, restaurantID string
				isActive                                          bool
			}{
				platformName: "YS",
				branchName:   group.Branch_name,
				brandName:    id.Brand_name,
				restaurantID: id.Id,
				isActive:     is_active,
			})
		}
	}

	if err := logRestaurantBatch(db, records); err != nil {
		fmt.Printf("Yemeksepeti toplu kayıt hatası: %v\n", err)
	}
}

func check_migros_missing(db *sql.DB, migros_groups []Migros_grouped_data) {
	var records []struct {
		platformName, branchName, brandName, restaurantID string
		isActive                                          bool
	}

	for _, group := range migros_groups {
		request_ids, err := request_platform.Migros(group.Address_id)
		if err != nil {
			fmt.Printf("Migros request hatası (Address ID: %d): %v\n", group.Address_id, err)
			continue
		}

		for _, id := range group.Migros_ids {
			is_active := containsInt(request_ids, id.Id)

			records = append(records, struct {
				platformName, branchName, brandName, restaurantID string
				isActive                                          bool
			}{
				platformName: "MY",
				branchName:   group.Branch_name,
				brandName:    id.Brand_name,
				restaurantID: fmt.Sprintf("%d", id.Id),
				isActive:     is_active,
			})
		}
	}

	if err := logRestaurantBatch(db, records); err != nil {
		fmt.Printf("Migros toplu kayıt hatası: %v\n", err)
	}
}

func main() {
	// Tek bir DB bağlantısı aç
	db, err := connectDB()
	if err != nil {
		fmt.Println("Veritabanı bağlantı hatası:", err)
		return
	}
	defer db.Close()

	// Sheet’ten verileri al
	trendyol_ids, getir_ids, yemeksepeti_ids, migros_ids := Get_ids()

	// Paralel çalıştırmak için WaitGroup
	var wg sync.WaitGroup
	wg.Add(4)

	// Her platformu goroutine ile eşzamanlı çalıştır
	go func() {
		defer wg.Done()
		check_trendyol_missing(db, trendyol_ids)
	}()

	go func() {
		defer wg.Done()
		check_getir_missing(db, getir_ids)
	}()

	go func() {
		defer wg.Done()
		check_yemeksepeti_missing(db, yemeksepeti_ids)
	}()

	go func() {
		defer wg.Done()
		check_migros_missing(db, migros_ids)
	}()

	// Tüm goroutine’lerin bitmesini bekle
	wg.Wait()
	inference(db)
}
