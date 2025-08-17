package request_platform

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type MigrosResponse struct {
	Data struct {
		StoreInfos []struct {
			Store struct {
				ID int `json:"id"`
			} `json:"store"`
		} `json:"storeInfos"`
	} `json:"data"`
}

var (
	migros_url     = "https://rest.migros.com.tr/yemek/api/search/food"
	migros_headers = map[string]string{
		"user-agent":          "okhttp/4.12.0",
		"Content-Type":        "application/json",
		"Accept-Encoding":     "gzip, deflate, br",
		"x-device-platform":   "ANDROID",
		"x-device-app-screen": "HOME",
		"cookie":              "*********************", // Migros API için gerekli cookie bilgisi
	}
	migros_payload = map[string]interface{}{
		"hasDiscount": false,
		"onlyOpen":    true,
		"pageSize":    3000,
	}
	migros_address_url     = "https://rest.migros.com.tr/yemek/regions/point"
	migros_address_headers = map[string]string{
		"Content-Type":        "application/json",
		"Accept-Encoding":     "gzip, deflate, br",
		"User-Agent":          "okhttp/4.12.0",
		"x-device-platform":   "ANDROID",
		"x-device-app-screen": "HOME",
		"cookie":              "*********************", // Migros API için gerekli cookie bilgisi
	}
	migros_address_payload = map[string]int{
		"addressId": 0,
	}
)

func migros_change_address(address_id int, migros_client *http.Client) error {
	migros_address_payload["addressId"] = address_id
	migros_address_payload_bytes, err := json.Marshal(migros_address_payload)
	if err != nil {
		return fmt.Errorf("Adres JSON'u işlenemedi: %v", err)
	}

	req, err := http.NewRequest("POST", migros_address_url, bytes.NewBuffer(migros_address_payload_bytes))
	if err != nil {
		return fmt.Errorf("Adres değiştirme talebi oluşturulamadı: %v", err)
	}

	for key, value := range migros_address_headers {
		req.Header.Set(key, value)
	}

	resp, err := migros_client.Do(req)
	if err != nil {
		return fmt.Errorf("Adres Değiştirilemedi: %v", err)
	}
	defer resp.Body.Close()

	return nil
}

func migros_request(migros_client *http.Client) ([]int, error) {
	migros_payload_bytes, err := json.Marshal(migros_payload)
	if err != nil {
		return nil, fmt.Errorf("Adres JSON'u işlenemedi: %v", err)
	}

	req, err := http.NewRequest("POST", migros_url, bytes.NewBuffer(migros_payload_bytes))
	if err != nil {
		return nil, fmt.Errorf("Adres değiştirme talebi oluşturulamadı: %v", err)
	}

	for key, value := range migros_headers {
		req.Header.Set(key, value)
	}

	resp, err := migros_client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Restoran Listesi Alınamadı: %v", err)
	}
	defer resp.Body.Close()

	var reader io.Reader = resp.Body
	if resp.Header.Get("Content-Encoding") == "gzip" {
		gz, err := gzip.NewReader(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("Gzip açma hatası: %v", err)
		}
		defer gz.Close()
		reader = gz
	}

	body, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("Yanıt okunamadı: %v", err)
	}

	var response MigrosResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("JSON parse hatası: %v", err)
	}

	var storeIDs []int
	for _, storeInfo := range response.Data.StoreInfos {
		storeIDs = append(storeIDs, storeInfo.Store.ID)
	}

	return storeIDs, nil
}

func Migros(address_id int) ([]int, error) {
	migros_client := &http.Client{}
	err := migros_change_address(address_id, migros_client)
	if err != nil {
		return nil, fmt.Errorf("Adres değiştirme hatası: %v", err)
	}
	return migros_request(migros_client)
}
