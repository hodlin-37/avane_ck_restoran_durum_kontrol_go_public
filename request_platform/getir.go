package request_platform

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

var (
	getir_url_batch_list        = "https://food-mobile-client-api-gateway.getirapi.com/restaurants/filter-and-search"
	getir_url_single_restaurant = "https://food-mobile-client-api-gateway.getirapi.com/restaurants/%s/detail?lat=%f&lon=%f"
	getir_headers               = map[string]string{
		"token":           "************************",
		"accept":          "application/json; charset=utf-8",
		"accept-version":  "2.0.0",
		"accept-language": "tr",
		"device-type":     "Android",
		"accept-encoding": "gzip",
		"user-agent":      "okhttp/4.12.0",
	}
	getir_payload = map[string]interface{}{
		"actionSource": "Filter Component",
		"filters": []map[string]interface{}{
			{
				"filter": "sort",
				"value":  []string{"10"},
			},
			{
				"filter": "deliveryType",
				"value":  []string{"1"},
			},
			{
				"filter": "cuisines",
				"value":  []string{"ALL"},
			},
			{
				"filter": "paymentMethod",
				"value":  []string{"ALL"},
			},
			{
				"filter": "minBasketSize",
				"value":  []string{"10000"},
			},
			{
				"filter": "rating",
				"value":  []string{"0"},
			},
		},
		"location": getir_payload_location,
	}
)

type Response struct {
	Data struct {
		RestaurantSection RestaurantSection `json:"restaurantSection"`
	} `json:"data"`
}

type RestaurantSection struct {
	Restaurants []struct {
		ID string `json:"id"`
	} `json:"restaurants"`
}

type ResponseSingleRestaurant struct {
	Data struct {
		RestaurantDetail struct {
			RestaurantStatus string `json:"restaurant_status"`
		} `json:"restaurantDetailEventFields"`
	} `json:"data"`
}

func getir_payload_location(latitude, longitude float64) map[string]interface{} {
	return map[string]interface{}{
		"lat": latitude,
		"lon": longitude,
	}
}

func send_getir_request_batch_list(latitude, longitude float64) ([]string, error) {
	getir_payload["location"] = getir_payload_location(latitude, longitude)
	getir_payload_bytes, err := json.Marshal(getir_payload)
	if err != nil {
		return nil, fmt.Errorf("Payload JSON'a çevrilemedi: %v", err)
	}
	url := getir_url_batch_list
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(getir_payload_bytes))
	if err != nil {
		return nil, fmt.Errorf("İstek oluşturulamadı: %v", err)
	}

	for key, value := range getir_headers {
		req.Header.Set(key, value)
	}

	client := &http.Client{}
	resp, err := client.Do(req)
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

	var response Response
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("JSON parse hatası: %v", err)
	}

	var openIDs []string
	for _, restaurant := range response.Data.RestaurantSection.Restaurants {
		openIDs = append(openIDs, restaurant.ID)
	}

	return openIDs, nil
}

func Getir(latitude, longitude float64) ([]string, error) {
	return send_getir_request_batch_list(latitude, longitude)
}

func Send_getir_request_single_restaurant(latitude, longitude float64, restaurant_id string) ([]bool, error) {
	client := &http.Client{}
	url := fmt.Sprintf(getir_url_single_restaurant, restaurant_id, latitude, longitude)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("İstek oluşturulamadı: %v", err)
	}

	for key, value := range getir_headers {
		req.Header.Set(key, value)
	}

	resp, err := client.Do(req)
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

	var response ResponseSingleRestaurant
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("JSON parse hatası: %v", err)
	}

	restaurant_status_string := response.Data.RestaurantDetail.RestaurantStatus

	var restaurant_status_bool []bool

	switch restaurant_status_string {
	case "Open":
		restaurant_status_bool = append(restaurant_status_bool, true)
	case "Closed":
		restaurant_status_bool = append(restaurant_status_bool, false)
	default:
		restaurant_status_bool = append(restaurant_status_bool, false)
	}

	return restaurant_status_bool, nil
}
