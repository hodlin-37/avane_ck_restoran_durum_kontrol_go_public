package request_platform

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const (
	yemeksepeti_url = "https://tr.fd-api.com/rlp-service/query"
)

var yemeksepeti_user_agent = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/137.0.0.0 Safari/537.36"

var all_perseus_headers = get_perseus_headers()

var yemeksepeti_headers = map[string]string{
	"Host":               "tr.fd-api.com",
	"User-Agent":         yemeksepeti_user_agent,
	"Accept":             "application/json, text/plain, */*",
	"Accept-Language":    "tr-TR,tr;q=0.8,en-US;q=0.5,en;q=0.3",
	"Accept-Encoding":    "gzip, deflate, br, zstd",
	"Content-Type":       "application/json;charset=utf-8",
	"Platform":           "web",
	"App-Version":        "VENDOR-LIST-MICROFRONTEND.25.27.0063",
	"Authorization":      "",
	"X-FP-API-KEY":       "volo",
	"Origin":             "https://www.yemeksepeti.com",
	"Connection":         "keep-alive",
	"Referer":            "https://www.yemeksepeti.com/",
	"Sec-Fetch-Dest":     "empty",
	"Sec-Fetch-Mode":     "cors",
	"Sec-Fetch-Site":     "cross-site",
	"sec-ch-ua-mobile":   "?0",
	"sec-ch-ua-platform": "\"Linux\"",
	"sec-ch-ua":          `"Chromium";v="137", "Not/A)Brand";v="24"`,
	"dps-session-id":     all_perseus_headers.Dps_session_id,
	"perseus-client-id":  all_perseus_headers.Perseus_client_id,
	"perseus-session-id": all_perseus_headers.Perseus_session_id,
}

func get_perseus_headers() perseus_headers {
	perseus_client_id, perseus_session_id, dps_session_id, _ := Get_yemeksepeti_perseus()
	return perseus_headers{Perseus_client_id: perseus_client_id, Perseus_session_id: perseus_session_id, Dps_session_id: dps_session_id}
}

type perseus_headers struct {
	Perseus_client_id  string `json:"perseusClientId"`
	Perseus_session_id string `json:"perseusSessionId"`
	Dps_session_id     string `json:"dpsSessionId"`
}

const yemeksepeti_query = `query getOrganicListing($input: RLPInput!){rlp(params:$input){organic_listing{views{items{code metadata { available_in timezone close_reasons is_delivery_available is_pickup_available is_flood_feature_closed is_temporary_closed has_discount events { id messages } }}}}}}`

type feature_flag struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type organic_view struct {
	Budgets                 string `json:"budgets"`
	Configuration           string `json:"configuration"`
	Cuisines                string `json:"cuisines"`
	Discounts               string `json:"discounts"`
	Food_characteristics    string `json:"food_characteristics"`
	Quick_filters           string `json:"quick_filters"`
	Use_free_delivery_label bool   `json:"use_free_delivery_label"`
	Ncr_place               string `json:"ncr_place"`
	Ncr_screen              string `json:"ncr_screen"`
	Payment_types           string `json:"payment_types"`
	Delivery_providers      string `json:"delivery_providers"`
	Discount_labels         string `json:"discount_labels"`
	Tag_label_metadata      bool   `json:"tag_label_metadata"`
	Limit                   int    `json:"limit"`
	Offset                  int    `json:"offset"`
	Sort                    string `json:"sort"`
}

type organic_listing struct {
	Views []organic_view `json:"views"`
}

type joker_offers struct {
	Single_discount bool `json:"single_discount"`
}

type swimlanes struct {
	Config string `json:"config"`
}

type input struct {
	Latitude        float64         `json:"latitude"`
	Longitude       float64         `json:"longitude"`
	Locale          string          `json:"locale"`
	Language_id     string          `json:"language_id"`
	Customer_id     string          `json:"customer_id"`
	Customer_type   string          `json:"customer_type"`
	Expedition_type string          `json:"expedition_type"`
	Joker_offers    joker_offers    `json:"joker_offers"`
	Feature_flags   []feature_flag  `json:"feature_flags"`
	Subscription    subscription    `json:"subscription"`
	Organic_listing organic_listing `json:"organic_listing"`
	Swimlanes       swimlanes       `json:"swimlanes"`
}

type subscription struct {
	Status       string `json:"status"`
	Has_benefits bool   `json:"has_benefits"`
}

type variables struct {
	Input                            input `json:"input"`
	Include_carousels                bool  `json:"includeCarousels"`
	Include_swimlanes                bool  `json:"includeSwimlanes"`
	Include_joker                    bool  `json:"includeJoker"`
	Include_dynamic_searchbar_config bool  `json:"includeDynamicSearchbarConfig"`
}

type payload struct {
	Query     string    `json:"query"`
	Variables variables `json:"variables"`
}

type response_structure struct {
	Data struct {
		Rlp struct {
			Organic_listing struct {
				Views []struct {
					Items []struct {
						Code     string `json:"code"`
						Metadata struct {
							Available_in            *string  `json:"available_in"`
							Timezone                string   `json:"timezone"`
							Close_reasons           []string `json:"close_reasons"`
							Is_delivery_available   bool     `json:"is_delivery_available"`
							Is_pickup_available     bool     `json:"is_pickup_available"`
							Is_flood_feature_closed bool     `json:"is_flood_feature_closed"`
							Is_temporary_closed     bool     `json:"is_temporary_closed"`
							Has_discount            bool     `json:"has_discount"`
							Events                  []struct {
								ID       string          `json:"id"`
								Messages json.RawMessage `json:"messages"`
							} `json:"events"`
						} `json:"metadata"`
					} `json:"items"`
				} `json:"views"`
			} `json:"organic_listing"`
		} `json:"rlp"`
	} `json:"data"`
}

func create_yemeksepeti_payload(latitude, longitude float64) payload {
	return payload{
		Query: yemeksepeti_query,
		Variables: variables{
			Input: input{
				Latitude:        latitude,
				Longitude:       longitude,
				Locale:          "tr_TR",
				Language_id:     "2",
				Customer_id:     "",
				Customer_type:   "REGULAR",
				Expedition_type: "DELIVERY",
				Joker_offers: joker_offers{
					Single_discount: false,
				},
				Feature_flags: []feature_flag{
					{Name: "dynamic-pricing-indicator", Value: "Original"},
					{Name: "saver-delivery-upper-funnel", Value: "Control"},
					{Name: "pd-mp-homescreen-full-federation", Value: "Control"},
				},
				Subscription: subscription{
					Status:       "NON_ELIGIBLE",
					Has_benefits: false,
				},
				Organic_listing: organic_listing{
					Views: []organic_view{
						{
							Budgets:                 "",
							Configuration:           "Original",
							Cuisines:                "",
							Discounts:               "",
							Food_characteristics:    "",
							Quick_filters:           "",
							Use_free_delivery_label: true,
							Ncr_place:               "list",
							Ncr_screen:              "shop_list",
							Payment_types:           "",
							Delivery_providers:      "",
							Discount_labels:         "",
							Tag_label_metadata:      false,
							Limit:                   1000,
							Offset:                  0,
							Sort:                    "DISTANCE_ASC",
						},
					},
				},
				Swimlanes: swimlanes{
					Config: "Original",
				},
			},
			Include_carousels:                true,
			Include_swimlanes:                true,
			Include_joker:                    false,
			Include_dynamic_searchbar_config: false,
		},
	}
}

func send_request(client *http.Client, payload payload) ([]string, error) {
	payload_bytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("Payload JSON'a çevrilemedi: %v", err)
	}

	req, err := http.NewRequest("POST", yemeksepeti_url, bytes.NewBuffer(payload_bytes))
	if err != nil {
		return nil, fmt.Errorf("İstek oluşturulamadı: %v", err)
	}

	// Header’ları ekle
	for key, value := range yemeksepeti_headers {
		req.Header.Set(key, value)
	}
	// Content-Length ekle
	req.Header.Set("Content-Length", fmt.Sprintf("%d", len(payload_bytes)))

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("İstek gönderilemedi: %v", err)
	}
	defer resp.Body.Close()

	// 403 hatasını kontrol et
	if resp.StatusCode == http.StatusForbidden {
		// Capsolver()'ı çalıştır
		fmt.Println("403 alındı, CapSolver devreye giriyor...")
		_, err := Capsolver() // Capsolver fonksiyonunun hata döndürdüğünü varsayıyorum
		if err != nil {
			return nil, fmt.Errorf("Capsolver hatası: %v", err)
		}

		// Capsolver başarılıysa, isteği tekrar gönder
		resp.Body.Close()
		resp, err = client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("Tekrar istek gönderilemedi: %v", err)
		}
		defer resp.Body.Close()
	}

	// Diğer hata durumlarını kontrol et
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Beklenmeyen durum kodu: %d", resp.StatusCode)
	}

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

	var response response_structure
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("JSON parse hatası: %v", err)
	}

	var openIDs []string
	for _, view := range response.Data.Rlp.Organic_listing.Views {
		for _, item := range view.Items {
			if item.Metadata.Available_in == nil && len(item.Metadata.Close_reasons) == 0 {
				openIDs = append(openIDs, item.Code)
			}
		}
	}

	return openIDs, nil
}

func Yemeksepeti(latitude float64, longitude float64) ([]string, error) {
	client := &http.Client{}
	payload := create_yemeksepeti_payload(latitude, longitude)
	return send_request(client, payload)
}
