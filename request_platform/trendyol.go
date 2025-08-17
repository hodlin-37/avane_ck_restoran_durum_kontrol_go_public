package request_platform

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type TrendyolResponse struct {
	Restaurants []struct {
		ID int `json:"id"`
	} `json:"restaurants"`
	Links struct {
		Next struct {
			Href string `json:"href"`
		} `json:"next"`
	} `json:"links"`
}

var (
	trendyol_url     = "https://api.tgoapis.com/meal-mmdiscovery-sfxrestaurantfilter-santral/restaurants/filters?latitude=%f&longitude=%f&appName=TrendyolGo&channelId=4&sortType=DEFAULT&hasDistrictStar=false&deliveryTypeGO=true&hasFilterableLabels=false&promotionEnabled=false&openRestaurants=true&includePromotedSection=false&%s"
	trendyol_headers = map[string]string{
		"accept":          "application/json, text/plain, */*",
		"accept-encoding": "gzip",
		"accept-language": "tr-TR",
		"platform":        "Android",
		"osversion":       "12",
		"app-name":        "TrendyolGo",
		"Authorization":   "bearer **************", // Trendyol API için gerekli token
		"User-Agent":      "Dalvik/2.1.0 (Linux; U; Android 12; sdk_gphone64_x86_64 Build/SE1A.211212.001.B1) TrendyolGo/1.38.1.87",
		"Connection":      "Keep-Alive",
	}
)

func trendyol_request(trendyol_client *http.Client, latitude, longitude float64) ([]int, error) {
	var href string = "page=1&pageSize=50"
	var allIDs []int

	for {
		url := fmt.Sprintf(trendyol_url, latitude, longitude, href)
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return nil, fmt.Errorf("İstek oluşturulamadı: %v", err)
		}

		for key, value := range trendyol_headers {
			req.Header.Set(key, value)
		}

		resp, err := trendyol_client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("İstek gönderilemedi: %v", err)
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

		var response TrendyolResponse
		if err := json.Unmarshal(body, &response); err != nil {
			return nil, fmt.Errorf("JSON parse hatası: %v", err)
		}

		// ID'leri topluyoruz
		for _, restaurant := range response.Restaurants {
			allIDs = append(allIDs, restaurant.ID)
		}

		if response.Links.Next.Href == "" {
			break
		}
		href = response.Links.Next.Href
	}

	return allIDs, nil
}

func Trendyol(latitude, longitude float64) ([]int, error) {
	trendyol_client := &http.Client{}
	return trendyol_request(trendyol_client, latitude, longitude)
}
