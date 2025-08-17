package request_platform

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
)

// perseus_headers JSON dosyasındaki yapıyı temsil eder
type perseus_headers_json struct {
	Perseus_client_id  string `json:"perseus_client_id"`
	Perseus_session_id string `json:"perseus_session_id"`
	Dps_session_id     string `json:"dps_session_id"`
}

func Get_yemeksepeti_perseus() (string, string, string, error) {
	url := "https://www.yemeksepeti.com/restaurants/new?lat=0&lng=0&vertical=restaurants"

	// Varsayılan değerler
	default_headers := perseus_headers_json{
		Perseus_client_id:  "a",
		Perseus_session_id: "b",
		Dps_session_id:     "c",
	}

	// JSON dosyasını oku
	json_file, err := os.Open("perseus_headers.json")
	if err == nil {
		defer json_file.Close()
		byte_value, _ := io.ReadAll(json_file)
		json.Unmarshal(byte_value, &default_headers)
	}
	// Hata olsa bile varsayılan değerler kullanılacak

	client := &http.Client{}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return default_headers.Perseus_client_id, default_headers.Perseus_session_id, default_headers.Dps_session_id, fmt.Errorf("İstek oluşturulamadı: %v", err)
	}

	// Header'lar
	req.Header.Set("User-Agent", yemeksepeti_user_agent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8")
	req.Header.Set("Accept-Encoding", "gzip")
	req.Header.Set("Accept-Language", "tr-TR,tr;q=0.9,en-US;q=0.8,en;q=0.7")
	req.Header.Set("Connection", "keep-alive")

	resp, err := client.Do(req)
	if err != nil {
		return default_headers.Perseus_client_id, default_headers.Perseus_session_id, default_headers.Dps_session_id, fmt.Errorf("İstek gönderilemedi: %v", err)
	}
	defer resp.Body.Close()

	// Eğer 403 geldiyse → CapSolver çalıştır
	if resp.StatusCode == http.StatusForbidden {
		fmt.Println("403 alındı, CapSolver devreye giriyor...")

		_, err := Capsolver()
		if err != nil {
			return default_headers.Perseus_client_id, default_headers.Perseus_session_id, default_headers.Dps_session_id, fmt.Errorf("CapSolver hatası: %v", err)
		}

		// Eski resp.Body'yi kapat ve yeni istek at
		resp.Body.Close()
		resp, err = client.Do(req)
		if err != nil {
			return default_headers.Perseus_client_id, default_headers.Perseus_session_id, default_headers.Dps_session_id, fmt.Errorf("İkinci istek başarısız: %v", err)
		}
		defer resp.Body.Close()
	}

	// gzip destekli çözüm
	var reader io.ReadCloser
	if resp.Header.Get("Content-Encoding") == "gzip" {
		reader, err = gzip.NewReader(resp.Body)
		if err != nil {
			return default_headers.Perseus_client_id, default_headers.Perseus_session_id, default_headers.Dps_session_id, fmt.Errorf("Gzip çözülürken hata: %v", err)
		}
		defer reader.Close()
	} else {
		reader = resp.Body
	}

	body_bytes, err := io.ReadAll(reader)
	if err != nil {
		return default_headers.Perseus_client_id, default_headers.Perseus_session_id, default_headers.Dps_session_id, fmt.Errorf("Yanıt okunamadı: %v", err)
	}
	body := string(body_bytes)

	regex_perseus_client_id := regexp.MustCompile(`"perseusClientId":"([^"]+)"`)
	regex_perseus_session_id := regexp.MustCompile(`"perseusSessionId":"([^"]+)"`)
	regex_dps_session_id := regexp.MustCompile(`"dpsSessionId":"([^"]+)"`)

	// Varsayılan değerler
	perseus_client_id := default_headers.Perseus_client_id
	perseus_session_id := default_headers.Perseus_session_id
	dps_session_id := default_headers.Dps_session_id

	// Regex eşleşmelerini kontrol et
	if match := regex_perseus_client_id.FindStringSubmatch(body); len(match) > 1 {
		perseus_client_id = match[1]
	}
	if match := regex_perseus_session_id.FindStringSubmatch(body); len(match) > 1 {
		perseus_session_id = match[1]
	}
	if match := regex_dps_session_id.FindStringSubmatch(body); len(match) > 1 {
		dps_session_id = match[1]
	}

	// JSON dosyasını güncelle
	updated_headers := perseus_headers_json{
		Perseus_client_id:  perseus_client_id,
		Perseus_session_id: perseus_session_id,
		Dps_session_id:     dps_session_id,
	}
	updated_data, err := json.MarshalIndent(updated_headers, "", "  ")
	if err == nil {
		os.WriteFile("perseus_headers.json", updated_data, 0644)
	} else {
		fmt.Printf("JSON dosyası güncellenemedi: %v\n", err)
	}

	return perseus_client_id, perseus_session_id, dps_session_id, nil
}
