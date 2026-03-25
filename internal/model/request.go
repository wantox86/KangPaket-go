// Package model mendefinisikan struct data utama aplikasi.
package model

// RequestProfile menyimpan semua konfigurasi sebuah HTTP request.
type RequestProfile struct {
	ID              string            `json:"id"`
	Name            string            `json:"name"`
	Collection      string            `json:"collection"`
	Method          string            `json:"method"`           // GET POST PUT PATCH DELETE HEAD OPTIONS
	URL             string            `json:"url"`
	Headers         map[string]string `json:"headers"`
	Params          map[string]string `json:"params"`
	BodyType        string            `json:"body_type"`        // none | raw | form-data | x-www-form-urlencoded
	BodyContent     string            `json:"body_content"`     // Raw body string
	BodyForm        map[string]string `json:"body_form"`        // Form fields
	AuthType        string            `json:"auth_type"`        // none | basic | bearer | api-key
	AuthData        map[string]string `json:"auth_data"`
	Timeout         float64           `json:"timeout"`          // 0 = pakai default global
	FollowRedirects bool              `json:"follow_redirects"`
	VerifySSL       bool              `json:"verify_ssl"`
	CreatedAt       string            `json:"created_at"`       // ISO 8601
	UpdatedAt       string            `json:"updated_at"`
}
