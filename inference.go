package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"
)

const (
	sql_main_query = `
SELECT timestamp, platform_name, branch_name, brand_name, restaurant_id, is_active
FROM restoran_durum_kontrol.restoran_durum_kontrol_log
WHERE timestamp = $1
ORDER BY platform_name, branch_name, brand_name
`
	error_spreadsheet_id     = "*************" // Hataların yazılacağı Google Sheets ID
	closed_brands_sheet_name = "KAPALI_MARKA_ŞUBE_PLATFORM_DF"
	output_sheet             = "HATALAR"
)

type log_row struct {
	timestamp     time.Time
	platform_name string
	branch_name   string
	brand_name    string
	restaurant_id string
	is_active     bool
}

type sheet_data struct {
	restaurant_ids   map[string][]string
	is_branch_closed bool
}

func fetch_active_rows(db *sql.DB) ([]log_row, error) {
	rows, err := db.Query(sql_main_query, timestamp)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []log_row
	for rows.Next() {
		var r log_row
		err := rows.Scan(&r.timestamp, &r.platform_name, &r.branch_name, &r.brand_name, &r.restaurant_id, &r.is_active)
		if err == nil && r.is_active {
			results = append(results, r)
		}
	}
	return results, nil
}

func get_sheet_service(credentials_file string) (*sheets.Service, error) {
	ctx := context.Background()
	srv, err := sheets.NewService(ctx, option.WithCredentialsFile(credentials_file))
	if err != nil {
		return nil, fmt.Errorf("sheets servisi bağlanamadı: %v", err)
	}
	return srv, nil
}

func parse_sheet_to_map(srv *sheets.Service) (map[string]sheet_data, error) {
	resp, err := srv.Spreadsheets.Values.Get(error_spreadsheet_id, closed_brands_sheet_name).Do()
	if err != nil {
		return nil, fmt.Errorf("sheet read error: %v", err)
	}

	headers := resp.Values[0][1:] // B1:Z1 → platform başlıkları
	result := make(map[string]sheet_data)

	for i := 1; i < len(resp.Values); i++ {
		row := resp.Values[i]
		if len(row) < 2 {
			continue
		}
		branch := fmt.Sprintf("%v", row[0])
		closed_flag := strings.TrimSpace(fmt.Sprintf("%v", row[5]))
		is_closed := strings.EqualFold(closed_flag, "true")

		platform_data := make(map[string][]string)

		for j := 1; j < len(row); j++ {
			if j-2 >= len(headers) {
				continue
			}
			platform := fmt.Sprintf("%v", headers[j-1])
			ids := strings.Split(fmt.Sprintf("%v", row[j]), ",")
			for _, id := range ids {
				id = strings.TrimSpace(id)
				if id == "" {
					continue
				}
				platform_data[platform] = append(platform_data[platform], id)
			}
		}

		result[branch] = sheet_data{
			restaurant_ids:   platform_data,
			is_branch_closed: is_closed,
		}
	}
	return result, nil
}

func append_errors_to_sheet(srv *sheets.Service, hatalar []log_row) error {
	var values [][]interface{}
	for _, row := range hatalar {
		last_col := !row.is_active // Aktifse false, Pasifse true
		if row.branch_name == "0Postakip" {
			last_col = false // Zorunlu false
		}
		values = append(values, []interface{}{
			row.timestamp.Format("2006-01-02 15:04:05"),
			row.platform_name,
			row.branch_name,
			row.brand_name,
			row.restaurant_id,
			row.is_active,
			last_col,
		})
	}

	// HATALAR sheet'inin sonuna ekleme yap
	write_range := output_sheet + "!A2"
	_, err := srv.Spreadsheets.Values.Append(error_spreadsheet_id, write_range, &sheets.ValueRange{
		Values: values,
	}).ValueInputOption("RAW").InsertDataOption("INSERT_ROWS").Do()
	if err != nil {
		return fmt.Errorf("HATALAR sheetine ekleme hatası (range: %s): %v", write_range, err)
	}
	return nil
}

func inference(db *sql.DB) error {
	active_rows, err := fetch_active_rows(db)
	if err != nil {
		return fmt.Errorf("SQL verisi alınamadı: %v", err)
	}

	srv, err := get_sheet_service(credentials_file)
	if err != nil {
		return fmt.Errorf("sheets servisine bağlanılamadı: %v", err)
	}

	sheet_map, err := parse_sheet_to_map(srv)
	if err != nil {
		return fmt.Errorf("sheet verisi çözülemedi: %v", err)
	}

	var hatalar []log_row

	// 1. HATA TİPİ: Aktif olan ama sheet'te kapalı görünen
	for _, row := range active_rows {
		if ids, ok := sheet_map[row.branch_name].restaurant_ids[row.platform_name]; ok {
			for _, id := range ids {
				if id == row.restaurant_id {
					hatalar = append(hatalar, row)
					break
				}
			}
		}
	}

	// 2., 3. ve 4. HATA TİPİ için tek tarama
	rows, err := db.Query(sql_main_query, timestamp)
	if err != nil {
		return fmt.Errorf("SQL tüm verisi alınamadı: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		var r log_row
		if err := rows.Scan(&r.timestamp, &r.platform_name, &r.branch_name, &r.brand_name, &r.restaurant_id, &r.is_active); err != nil {
			continue
		}

		// 3. HATA TİPİ: branch_name == '0Postakip' ama aktif
		if r.branch_name == "0Postakip" {
			if r.is_active {
				hatalar = append(hatalar, r)
			}
			continue // postakip olanlar başka kontrole girmesin
		}

		// 2. HATA TİPİ: Sheet'te olmayan ama pasif (false) olan
		if !r.is_active {
			// Şube kapalıysa bu kaydı pas geç
			if data, ok := sheet_map[r.branch_name]; ok && data.is_branch_closed {
				continue
			}

			if r.platform_name == "MY" && r.timestamp.Hour() >= 22 || (r.timestamp.Hour() >= 0 && r.timestamp.Hour() < 2) && !r.is_active {
				continue
			}

			sheet_ids := []string{}
			if data, ok := sheet_map[r.branch_name]; ok {
				sheet_ids = data.restaurant_ids[r.platform_name]
			}

			found := false
			for _, id := range sheet_ids {
				if id == r.restaurant_id {
					found = true
					break
				}
			}
			if !found {
				hatalar = append(hatalar, r)
			}
		}

		// 4. HATA TİPİ: Şube kapalı ama aktif
		if data, ok := sheet_map[r.branch_name]; ok && data.is_branch_closed {
			if r.is_active {
				hatalar = append(hatalar, r)
			}
		}
	}

	// Hataları sheet'e ekle
	if err := append_errors_to_sheet(srv, hatalar); err != nil {
		return fmt.Errorf("HATALAR sheetine yazma hatası: %v", err)
	}

	fmt.Printf("✅ %d satır HATALAR sheetine eklendi.\n", len(hatalar))
	mailing(len(hatalar)) // Hataları mail atma fonksiyonu
	return nil
}
