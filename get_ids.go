package main

import (
	"context"
	"fmt"
	"log"
	"strconv"

	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"
)

const (
	token_spreadsheet_id   = "*************" // Platform giriş bilgilerinin yer aldığı Google Sheets ID
	sheet_name_trendyol    = "TRENDYOL"
	sheet_name_getir       = "GETİR"
	sheet_name_yemeksepeti = "YEMEKSEPETİ_POSTAKİP"
	sheet_name_migros      = "MİGROS"
	credentials_file       = "*************.json" // Google Sheets API erişim bilgilerini içeren JSON dosyasının adı
)

type Trendyol_grouped_data struct {
	Latitude     float64            `json:"latitude"`
	Longitude    float64            `json:"longitude"`
	Branch_name  string             `json:"branch_name"`
	Trendyol_ids []Trendyol_id_item `json:"trendyol_ids"`
}

type Trendyol_id_item struct {
	Id         int    `json:"id"`
	Brand_name string `json:"brand_name"`
}

type Getir_grouped_data struct {
	Latitude    float64         `json:"latitude"`
	Longitude   float64         `json:"longitude"`
	Branch_name string          `json:"branch_name"`
	Getir_ids   []Getir_id_item `json:"getir_ids"`
}

type Getir_id_item struct {
	Id         string `json:"id"`
	Brand_name string `json:"brand_name"`
}

type Yemeksepeti_grouped_data struct {
	Latitude        float64               `json:"latitude"`
	Longitude       float64               `json:"longitude"`
	Branch_name     string                `json:"branch_name"`
	Yemeksepeti_ids []Yemeksepeti_id_item `json:"yemeksepeti_ids"`
}

type Yemeksepeti_id_item struct {
	Id         string `json:"id"`
	Brand_name string `json:"brand_name"`
}

type Migros_grouped_data struct {
	Address_id  int              `json:"address_id"`
	Branch_name string           `json:"branch_name"`
	Migros_ids  []Migros_id_item `json:"migros_ids"`
}

type Migros_id_item struct {
	Id         int    `json:"id"`
	Brand_name string `json:"brand_name"`
}

func get_ids_trendyol() []Trendyol_grouped_data {
	ctx := context.Background()

	service, err := sheets.NewService(ctx, option.WithCredentialsFile(credentials_file))
	if err != nil {
		log.Fatalf("unable to create sheets client: %v", err)
	}

	read_range := sheet_name_trendyol + "!A:O"
	resp, err := service.Spreadsheets.Values.Get(token_spreadsheet_id, read_range).Do()
	if err != nil {
		log.Fatalf("unable to read sheet data: %v", err)
	}

	group_map := make(map[string]Trendyol_grouped_data)

	for _, row := range resp.Values[1:] {
		if len(row) < 8 {
			continue
		}

		id_str := fmt.Sprintf("%v", row[3])
		brand_name := fmt.Sprintf("%v", row[1])
		branch_name := fmt.Sprintf("%v", row[2])
		latitude_str := fmt.Sprintf("%v", row[8])
		longitude_str := fmt.Sprintf("%v", row[9])

		id, err1 := strconv.Atoi(id_str)
		latitude, err2 := strconv.ParseFloat(latitude_str, 64)
		longitude, err3 := strconv.ParseFloat(longitude_str, 64)

		if err1 != nil || err2 != nil || err3 != nil {
			continue
		}

		key := fmt.Sprintf("%.6f|%.6f|%s", latitude, longitude, branch_name)

		if group, exists := group_map[key]; exists {
			group.Trendyol_ids = append(group.Trendyol_ids, Trendyol_id_item{
				Id:         id,
				Brand_name: brand_name,
			})
			group_map[key] = group
		} else {
			group_map[key] = Trendyol_grouped_data{
				Latitude:     latitude,
				Longitude:    longitude,
				Branch_name:  branch_name,
				Trendyol_ids: []Trendyol_id_item{{Id: id, Brand_name: brand_name}},
			}
		}
	}

	var result []Trendyol_grouped_data
	for _, group := range group_map {
		result = append(result, group)
	}
	return result
}

func get_ids_getir() []Getir_grouped_data {
	ctx := context.Background()

	service, err := sheets.NewService(ctx, option.WithCredentialsFile(credentials_file))
	if err != nil {
		log.Fatalf("unable to create sheets client: %v", err)
	}

	read_range := sheet_name_getir + "!A:O"
	resp, err := service.Spreadsheets.Values.Get(token_spreadsheet_id, read_range).Do()
	if err != nil {
		log.Fatalf("unable to read sheet data: %v", err)
	}

	group_map := make(map[string]Getir_grouped_data)

	for _, row := range resp.Values[1:] {
		if len(row) < 8 {
			continue
		}

		id_str := fmt.Sprintf("%v", row[4])
		brand_name := fmt.Sprintf("%v", row[0])
		branch_name := fmt.Sprintf("%v", row[1])
		latitude_str := fmt.Sprintf("%v", row[9])
		longitude_str := fmt.Sprintf("%v", row[10])

		latitude, err1 := strconv.ParseFloat(latitude_str, 64)
		longitude, err2 := strconv.ParseFloat(longitude_str, 64)

		if err1 != nil || err2 != nil {
			continue
		}

		key := fmt.Sprintf("%.6f|%.6f|%s", latitude, longitude, branch_name)

		if group, exists := group_map[key]; exists {
			group.Getir_ids = append(group.Getir_ids, Getir_id_item{
				Id:         id_str,
				Brand_name: brand_name,
			})
			group_map[key] = group
		} else {
			group_map[key] = Getir_grouped_data{
				Latitude:    latitude,
				Longitude:   longitude,
				Branch_name: branch_name,
				Getir_ids:   []Getir_id_item{{Id: id_str, Brand_name: brand_name}},
			}
		}
	}

	var result []Getir_grouped_data
	for _, group := range group_map {
		result = append(result, group)
	}
	return result
}

func get_ids_yemeksepeti() []Yemeksepeti_grouped_data {
	ctx := context.Background()

	service, err := sheets.NewService(ctx, option.WithCredentialsFile(credentials_file))
	if err != nil {
		log.Fatalf("unable to create sheets client: %v", err)
	}

	read_range := sheet_name_yemeksepeti + "!A:O"
	resp, err := service.Spreadsheets.Values.Get(token_spreadsheet_id, read_range).Do()
	if err != nil {
		log.Fatalf("unable to read sheet data: %v", err)
	}

	group_map := make(map[string]Yemeksepeti_grouped_data)

	for _, row := range resp.Values[1:] {
		if len(row) < 8 {
			continue
		}

		id_str := fmt.Sprintf("%v", row[2])
		brand_name := fmt.Sprintf("%v", row[3])
		branch_name := fmt.Sprintf("%v", row[1])
		latitude_str := fmt.Sprintf("%v", row[6])
		longitude_str := fmt.Sprintf("%v", row[7])

		latitude, err1 := strconv.ParseFloat(latitude_str, 64)
		longitude, err2 := strconv.ParseFloat(longitude_str, 64)

		if err1 != nil || err2 != nil {
			continue
		}

		key := fmt.Sprintf("%.6f|%.6f|%s", latitude, longitude, branch_name)

		if group, exists := group_map[key]; exists {
			group.Yemeksepeti_ids = append(group.Yemeksepeti_ids, Yemeksepeti_id_item{
				Id:         id_str,
				Brand_name: brand_name,
			})
			group_map[key] = group
		} else {
			group_map[key] = Yemeksepeti_grouped_data{
				Latitude:        latitude,
				Longitude:       longitude,
				Branch_name:     branch_name,
				Yemeksepeti_ids: []Yemeksepeti_id_item{{Id: id_str, Brand_name: brand_name}},
			}
		}
	}

	var result []Yemeksepeti_grouped_data
	for _, group := range group_map {
		result = append(result, group)
	}
	return result
}

func get_ids_migros() []Migros_grouped_data {
	ctx := context.Background()

	service, err := sheets.NewService(ctx, option.WithCredentialsFile(credentials_file))
	if err != nil {
		log.Fatalf("unable to create sheets client: %v", err)
	}

	read_range := sheet_name_migros + "!A:O"
	resp, err := service.Spreadsheets.Values.Get(token_spreadsheet_id, read_range).Do()
	if err != nil {
		log.Fatalf("unable to read sheet data: %v", err)
	}

	group_map := make(map[int]Migros_grouped_data)

	for _, row := range resp.Values[1:] {
		if len(row) < 8 {
			continue
		}

		id_str := fmt.Sprintf("%v", row[1])
		brand_name := fmt.Sprintf("%v", row[3])
		branch_name := fmt.Sprintf("%v", row[5])
		address_id_str := fmt.Sprintf("%v", row[13])

		id, err1 := strconv.Atoi(id_str)
		address_id, err2 := strconv.Atoi(address_id_str)

		if err1 != nil || err2 != nil {
			continue
		}

		if group, exists := group_map[address_id]; exists {
			group.Migros_ids = append(group.Migros_ids, Migros_id_item{
				Id:         id,
				Brand_name: brand_name,
			})
			group_map[address_id] = group
		} else {
			group_map[address_id] = Migros_grouped_data{
				Address_id:  address_id,
				Branch_name: branch_name,
				Migros_ids:  []Migros_id_item{{Id: id, Brand_name: brand_name}},
			}
		}
	}

	var result []Migros_grouped_data
	for _, group := range group_map {
		result = append(result, group)
	}
	return result
}

func Get_ids() ([]Trendyol_grouped_data, []Getir_grouped_data, []Yemeksepeti_grouped_data, []Migros_grouped_data) {
	trendyol_ids := get_ids_trendyol()
	getir_ids := get_ids_getir()
	yemeksepeti_ids := get_ids_yemeksepeti()
	migros_ids := get_ids_migros()
	return trendyol_ids, getir_ids, yemeksepeti_ids, migros_ids
}
