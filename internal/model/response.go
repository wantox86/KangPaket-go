package model

// ResponseResult menyimpan hasil eksekusi satu HTTP request.
type ResponseResult struct {
	StatusCode int               `json:"status_code"`
	StatusText string            `json:"status_text"`
	Headers    map[string]string `json:"headers"`
	Body       string            `json:"body"`
	ElapsedMS  float64           `json:"elapsed_ms"`
	SizeBytes  int               `json:"size_bytes"`
	Timestamp  string            `json:"timestamp"`
	Error      string            `json:"error,omitempty"`
}
