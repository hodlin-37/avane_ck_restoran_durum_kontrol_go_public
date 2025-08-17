package request_platform

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
)

// CapSolver API constants
const (
	capsolver_url = "https://api.capsolver.com/createTask"
)

// CapSolver payload structures
type capsolverTask struct {
	Type       string `json:"type"`
	WebsiteURL string `json:"websiteURL"`
	WebsiteKey string `json:"websiteKey"`
	UserAgent  string `json:"userAgent"`
}

type capsolverPayload struct {
	ClientKey string        `json:"clientKey"`
	Task      capsolverTask `json:"task"`
}

type capsolverResponse struct {
	ErrorId int    `json:"errorId"`
	TaskId  string `json:"taskId"`
}

type capsolverResultPayload struct {
	ClientKey string `json:"clientKey"`
	TaskId    string `json:"taskId"`
}

type capsolverResultResponse struct {
	ErrorId  int `json:"errorId"`
	Solution struct {
		GRecaptchaResponse string `json:"gRecaptchaResponse"`
	} `json:"solution"`
	Status string `json:"status"`
}

func capsolver_request() (string, error) {
	const apiKey = "********"    // CapSolver API anahtarı
	const siteKey = "**********" // Yemeksepeti site key
	const websiteURL = "https://www.yemeksepeti.com"

	client := &http.Client{Timeout: 30 * time.Second}

	taskPayload := capsolverPayload{
		ClientKey: apiKey,
		Task: capsolverTask{
			Type:       "ReCaptchaV2TaskProxyLess",
			WebsiteURL: websiteURL,
			WebsiteKey: siteKey,
			UserAgent:  yemeksepeti_user_agent,
		},
	}

	payloadBytes, err := json.Marshal(taskPayload)
	if err != nil {
		return "", fmt.Errorf("CapSolver payload JSON'a çevrilemedi: %v", err)
	}

	req, err := http.NewRequest("POST", capsolver_url, bytes.NewBuffer(payloadBytes))
	if err != nil {
		return "", fmt.Errorf("CapSolver isteği oluşturulamadı: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("CapSolver isteği gönderilemedi: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("CapSolver yanıtı okunamadı: %v", err)
	}

	var taskResp capsolverResponse
	if err := json.Unmarshal(body, &taskResp); err != nil {
		return "", fmt.Errorf("CapSolver JSON parse hatası: %v", err)
	}

	if taskResp.ErrorId != 0 {
		return "", fmt.Errorf("CapSolver görev oluşturma hatası, errorId: %d", taskResp.ErrorId)
	}

	resultPayload := capsolverResultPayload{
		ClientKey: apiKey,
		TaskId:    taskResp.TaskId,
	}
	resultPayloadBytes, err := json.Marshal(resultPayload)
	if err != nil {
		return "", fmt.Errorf("CapSolver result payload JSON'a çevrilemedi: %v", err)
	}

	var solution string
	for i := 0; i < 12; i++ {
		time.Sleep(5 * time.Second)

		resultReq, err := http.NewRequest("POST", "https://api.capsolver.com/getTaskResult", bytes.NewBuffer(resultPayloadBytes))
		if err != nil {
			return "", fmt.Errorf("CapSolver result isteği oluşturulamadı: %v", err)
		}
		resultReq.Header.Set("Content-Type", "application/json")

		resultResp, err := client.Do(resultReq)
		if err != nil {
			return "", fmt.Errorf("CapSolver result isteği gönderilemedi: %v", err)
		}

		resultBody, err := io.ReadAll(resultResp.Body)
		resultResp.Body.Close()
		if err != nil {
			return "", fmt.Errorf("CapSolver result yanıtı okunamadı: %v", err)
		}

		var taskResult capsolverResultResponse
		if err := json.Unmarshal(resultBody, &taskResult); err != nil {
			return "", fmt.Errorf("CapSolver result JSON parse hatası: %v", err)
		}

		if taskResult.ErrorId != 0 {
			return "", fmt.Errorf("CapSolver result hatası, errorId: %d", taskResult.ErrorId)
		}

		if taskResult.Status == "ready" {
			solution = taskResult.Solution.GRecaptchaResponse
			break
		}
	}

	if solution == "" {
		return "", fmt.Errorf("CapSolver çözümü alınamadı, zaman aşımı veya hata")
	}

	return solution, nil
}

func Capsolver() (string, error) {
	solution, err := capsolver_request()
	fmt.Println("Çözüm:", solution)
	if err != nil {
		return "", fmt.Errorf("CapSolver çözüm hatası: %v", err)
	}

	// Tarayıcıyı GUI modunda başlat
	url := launcher.New().Set("browser", "/usr/bin/chromium").Headless(false).MustLaunch()
	browser := rod.New().ControlURL(url).MustConnect()
	defer func() {
		// Tarayıcıyı kapat ve tüm süreçleri temizle
		browser.MustClose()
	}()

	page := browser.MustPage("")
	defer page.Close() // Sayfayı da kapat

	// User-Agent ayarla
	err = proto.EmulationSetUserAgentOverride{
		UserAgent: yemeksepeti_user_agent,
	}.Call(page)
	if err != nil {
		return "", fmt.Errorf("User-Agent ayarlanamadı: %v", err)
	}

	// Sayfaya git ve yüklenmesini bekle
	page.MustNavigate("https://www.yemeksepeti.com")
	page.MustWaitLoad()

	// Captcha elementini kontrol et
	el, err := page.Timeout(5 * time.Second).Element("#g-recaptcha-response")
	if err != nil {
		return "", fmt.Errorf("Captcha elementi bulunamadı: %v", err)
	}

	// Captcha çözümünü yerleştir
	_, err = el.Eval(`(val) => { this.value = val; }`, solution)
	if err != nil {
		return "", fmt.Errorf("Captcha çözümünü yerleştirme hatası: %v", err)
	}

	// handleCaptcha fonksiyonunu çağır
	_, err = page.Eval(`(solution) => handleCaptcha(solution)`, solution)
	if err != nil {
		return "", fmt.Errorf("handleCaptcha çalıştırma hatası: %v", err)
	}

	return solution, nil
}
