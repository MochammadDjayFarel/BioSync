// client.go - Client HTTP untuk memanggil Python Engine (ML dan LLM)

package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// PredictionRequest - Struct request yang dikirim ke Python Engine untuk prediksi
type PredictionRequest struct {
	DeviceID string        `json:"device_id"`
	Readings []SensorPoint `json:"readings"`
}

// SensorPoint - Struct satu titik data sensor untuk input model ML
type SensorPoint struct {
	MQ7Value   float64   `json:"mq7_value"`
	MQ135Value float64   `json:"mq135_value"`
	PHValue    float64   `json:"ph_value"`
	RecordedAt time.Time `json:"recorded_at"`
}

// PredictionResponse - Struct response dari Python Engine setelah prediksi
type PredictionResponse struct {
	PredictedMQ7    float64 `json:"predicted_mq7"`
	PredictedMQ135  float64 `json:"predicted_mq135"`
	PredictedPH     float64 `json:"predicted_ph"`
	ConfidenceScore float64 `json:"confidence_score"`
	Summary         string  `json:"summary"`
	MLStatus        string  `json:"ml_status"`
	LLMStatus       string  `json:"llm_status"`
}

// Client - Struct client untuk berkomunikasi dengan Python Engine
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// NewClient - Membuat instance baru Client untuk Python Engine
// Parameter baseURL: URL dasar Python Engine (misal: http://localhost:8000)
// Parameter timeoutSeconds: Batas waktu request dalam detik
// Return: pointer ke Client
func NewClient(baseURL string, timeoutSeconds int) *Client {
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: time.Duration(timeoutSeconds) * time.Second,
		},
	}
}

// Predict - Mengirim data sensor ke Python Engine dan mendapatkan hasil prediksi
// Parameter ctx: Context untuk pembatalan request
// Parameter req: Data request berisi device_id dan list pembacaan sensor
// Return: PredictionResponse dan error jika terjadi kesalahan
func (c *Client) Predict(ctx context.Context, req PredictionRequest) (*PredictionResponse, error) {
	// Serialisasi request ke JSON
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("gagal serialisasi request: %w", err)
	}

	// Buat HTTP request dengan context
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.baseURL+"/predict", bytes.NewBuffer(body))
	if err != nil {
		return nil, fmt.Errorf("gagal membuat HTTP request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	// Kirim request ke Python Engine
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("gagal menghubungi Python Engine: %w", err)
	}
	defer resp.Body.Close()

	// Validasi status code response
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Python Engine mengembalikan status %d", resp.StatusCode)
	}

	// Deserialisasi response JSON
	var predResp PredictionResponse
	if err := json.NewDecoder(resp.Body).Decode(&predResp); err != nil {
		return nil, fmt.Errorf("gagal membaca response Python Engine: %w", err)
	}

	return &predResp, nil
}

// HealthCheck - Mengecek apakah Python Engine sedang berjalan
// Return: true jika Python Engine aktif, false jika tidak
func (c *Client) HealthCheck() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/health", nil)
	if err != nil {
		return false
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK
}
