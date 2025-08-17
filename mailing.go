package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"

	"golang.org/x/oauth2/jwt"
	"google.golang.org/api/gmail/v1"
	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"
)

const (
	recipient_email = "******@xyz.com, *******@abc.com"
	sender_email    = "*******" // me yerine gerçek e-posta
)

func get_sheet_service_mailing() (*sheets.Service, error) {
	ctx := context.Background()
	srv, err := sheets.NewService(ctx, option.WithCredentialsFile(credentials_file))
	if err != nil {
		return nil, fmt.Errorf("sheets servisi bağlanamadı: %v", err)
	}
	return srv, nil
}

func get_gmail_service() (*gmail.Service, error) {
	ctx := context.Background()

	credentials_bytes, err := os.ReadFile(credentials_file)
	if err != nil {
		return nil, fmt.Errorf("credentials okunamadı: %v", err)
	}

	var credentials_map map[string]string
	if err := json.Unmarshal(credentials_bytes, &credentials_map); err != nil {
		return nil, fmt.Errorf("credentials parse edilemedi: %v", err)
	}

	config := jwt.Config{
		Email:        credentials_map["client_email"],
		PrivateKey:   []byte(credentials_map["private_key"]),
		PrivateKeyID: credentials_map["private_key_id"],
		TokenURL:     credentials_map["token_uri"],
		Scopes:       []string{gmail.GmailSendScope},
		Subject:      "*************", // Gönderen e-posta adresi
	}

	srv, err := gmail.NewService(ctx, option.WithTokenSource(config.TokenSource(ctx)))
	if err != nil {
		return nil, fmt.Errorf("gmail servisi başlatılamadı: %v", err)
	}

	return srv, nil
}

func fetch_latest_errors(srv *sheets.Service, num_rows int) ([][]interface{}, error) {
	// Başlık satırını al
	header_range := output_sheet + "!A1:G1"
	header_resp, err := srv.Spreadsheets.Values.Get(error_spreadsheet_id, header_range).Do()
	if err != nil {
		return nil, fmt.Errorf("başlık satırı alınamadı: %v", err)
	}
	if len(header_resp.Values) == 0 {
		return nil, fmt.Errorf("başlık satırı boş")
	}

	// Tüm verileri al ve son num_rows satırı seç
	data_range := output_sheet + "!A2:G"
	data_resp, err := srv.Spreadsheets.Values.Get(error_spreadsheet_id, data_range).Do()
	if err != nil {
		return nil, fmt.Errorf("hata verileri alınamadı: %v", err)
	}

	// Son num_rows satırı al
	var latest_rows [][]interface{}
	latest_rows = append(latest_rows, header_resp.Values[0]) // Başlık satırını ekle
	if len(data_resp.Values) > 0 {
		start_idx := len(data_resp.Values) - num_rows
		if start_idx < 0 {
			start_idx = 0
		}
		latest_rows = append(latest_rows, data_resp.Values[start_idx:]...)
	} else {
		fmt.Println("Sheet'te veri satırı yok.")
	}

	return latest_rows, nil
}

func create_html_table(rows [][]interface{}) string {
	var builder strings.Builder
	builder.WriteString("<html><body><h2>Son Hatalar</h2><table border='1' style='border-collapse: collapse;'>")

	// Başlık ve veri satırlarını ekle
	for i, row := range rows {
		builder.WriteString("<tr>")
		for _, cell := range row {
			tag := "td"
			if i == 0 {
				tag = "th"
			}
			builder.WriteString(fmt.Sprintf("<%s style='padding: 5px;'>%v</%s>", tag, cell, tag))
		}
		builder.WriteString("</tr>")
	}

	builder.WriteString("</table></body></html>")
	return builder.String()
}

func send_email(srv *gmail.Service, rows [][]interface{}) error {
	subject := "HATALAR Sheet'inden Son Eklenen Hatalar"
	html_body := create_html_table(rows)

	// Mail mesajını oluştur
	var message strings.Builder
	message.WriteString(fmt.Sprintf("To: %s\r\n", recipient_email))
	message.WriteString(fmt.Sprintf("From: %s\r\n", sender_email))
	message.WriteString(fmt.Sprintf("Subject: %s\r\n", subject))
	message.WriteString("Content-Type: text/html; charset=utf-8\r\n")
	message.WriteString("\r\n")
	message.WriteString(html_body)

	// Base64 encode
	// Base64 encode (padding olmadan)
	encoded_message := base64.RawURLEncoding.EncodeToString([]byte(message.String()))

	// Gmail API ile mail gönder
	_, err := srv.Users.Messages.Send("me", &gmail.Message{
		Raw: encoded_message,
	}).Do()

	if err != nil {
		log.Fatalf("Gmail API gönderim hatası: %v", err)
	}

	return nil
}

func mailing(num_rows int) error {
	// Sheets servisini başlat
	sheet_srv, err := get_sheet_service_mailing()
	if err != nil {
		return fmt.Errorf("sheets servisi başlatılamadı: %v", err)
	}

	// Son num_rows satırı al
	rows, err := fetch_latest_errors(sheet_srv, num_rows)
	if err != nil {
		return fmt.Errorf("son hatalar alınamadı: %v", err)
	}

	// Gmail servisini başlat
	gmail_srv, err := get_gmail_service()
	if err != nil {
		return fmt.Errorf("gmail servisi başlatılamadı: %v", err)
	}

	// Mail gönder
	if len(rows) > 1 { // Başlık satırı hariç veri varsa
		err = send_email(gmail_srv, rows)
		if err != nil {
			return fmt.Errorf("mail gönderimi başarısız: %v", err)
		}
	} else {
		fmt.Println("Gönderilecek yeni hata yok.")
	}
	return nil
}
