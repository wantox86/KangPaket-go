package core

import (
	"bytes"
	"crypto/tls"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"time"

	"kangpaket/internal/config"
	"kangpaket/internal/model"
)

// HttpClient adalah wrapper di atas net/http yang mengeksekusi request berdasarkan RequestProfile.
type HttpClient struct {
	settings *Settings
}

// NewHttpClient membuat HttpClient baru dengan settings yang diberikan.
func NewHttpClient(settings *Settings) *HttpClient {
	return &HttpClient{settings: settings}
}

// Execute mengeksekusi HTTP request sesuai RequestProfile dan mengembalikan ResponseResult.
func (c *HttpClient) Execute(profile *model.RequestProfile) *model.ResponseResult {
	start := time.Now()
	result := &model.ResponseResult{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}

	// --- Build HTTP client ---
	timeout := time.Duration(c.settings.DefaultTimeout * float64(time.Second))
	if profile.Timeout > 0 {
		timeout = time.Duration(profile.Timeout * float64(time.Second))
	}

	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: !profile.VerifySSL, //nolint:gosec
		},
	}

	if c.settings.ProxyEnabled && c.settings.ProxyHTTP != "" {
		proxyURL, err := url.Parse(c.settings.ProxyHTTP)
		if err == nil {
			transport.Proxy = http.ProxyURL(proxyURL)
		}
	}

	httpClient := &http.Client{
		Timeout:   timeout,
		Transport: transport,
	}

	if !profile.FollowRedirects {
		httpClient.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		}
	}

	// --- Build URL dengan query params ---
	reqURL := profile.URL
	if len(profile.Params) > 0 {
		u, err := url.Parse(reqURL)
		if err != nil {
			result.Error = fmt.Sprintf("URL tidak valid: %v", err)
			result.ElapsedMS = float64(time.Since(start).Milliseconds())
			return result
		}
		q := u.Query()
		for k, v := range profile.Params {
			q.Set(k, v)
		}
		u.RawQuery = q.Encode()
		reqURL = u.String()
	}

	// --- Build body ---
	var bodyReader io.Reader
	var bodyContentType string

	switch profile.BodyType {
	case config.BodyTypeRaw:
		bodyReader = strings.NewReader(profile.BodyContent)

	case config.BodyTypeFormData:
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		for k, v := range profile.BodyForm {
			if err := mw.WriteField(k, v); err != nil {
				result.Error = fmt.Sprintf("form-data field %q: %v", k, err)
				result.ElapsedMS = float64(time.Since(start).Milliseconds())
				return result
			}
		}
		mw.Close()
		bodyReader = &buf
		bodyContentType = mw.FormDataContentType()

	case config.BodyTypeURLEncoded:
		vals := url.Values{}
		for k, v := range profile.BodyForm {
			vals.Set(k, v)
		}
		bodyReader = strings.NewReader(vals.Encode())
		bodyContentType = "application/x-www-form-urlencoded"

	default: // "none" atau kosong
		bodyReader = nil
	}

	// --- Build request ---
	req, err := http.NewRequest(profile.Method, reqURL, bodyReader)
	if err != nil {
		result.Error = fmt.Sprintf("gagal membuat request: %v", err)
		result.ElapsedMS = float64(time.Since(start).Milliseconds())
		return result
	}

	// Set User-Agent selalu
	req.Header.Set("User-Agent", config.UserAgent)

	// Set Content-Type untuk body type yang butuh (jika belum di-override header profil)
	if bodyContentType != "" {
		req.Header.Set("Content-Type", bodyContentType)
	}

	// Set headers dari profil (bisa override Content-Type di atas)
	for k, v := range profile.Headers {
		req.Header.Set(k, v)
	}

	// --- Set auth ---
	switch profile.AuthType {
	case config.AuthTypeBearer:
		req.Header.Set("Authorization", "Bearer "+profile.AuthData["token"])
	case config.AuthTypeBasic:
		req.SetBasicAuth(profile.AuthData["username"], profile.AuthData["password"])
	case config.AuthTypeAPIKey:
		keyName := profile.AuthData["key_name"]
		keyValue := profile.AuthData["value"]
		if keyName != "" {
			req.Header.Set(keyName, keyValue)
		}
	}

	// --- Eksekusi ---
	resp, err := httpClient.Do(req)
	if err != nil {
		result.Error = err.Error()
		result.ElapsedMS = float64(time.Since(start).Milliseconds())
		return result
	}
	defer resp.Body.Close()

	// Baca body dengan batas ukuran
	maxBytes := int64(c.settings.MaxResponseSizeMB) * 1024 * 1024
	limitedReader := io.LimitReader(resp.Body, maxBytes+1)
	bodyBytes, err := io.ReadAll(limitedReader)
	if err != nil {
		result.Error = fmt.Sprintf("gagal membaca response body: %v", err)
		result.ElapsedMS = float64(time.Since(start).Milliseconds())
		return result
	}

	// Kumpulkan headers response
	// Set-Cookie dipisah dengan \n agar parser cookie bisa membedakan tiap cookie.
	respHeaders := make(map[string]string, len(resp.Header))
	for k, v := range resp.Header {
		if k == "Set-Cookie" {
			respHeaders[k] = strings.Join(v, "\n")
		} else {
			respHeaders[k] = strings.Join(v, ", ")
		}
	}

	result.StatusCode = resp.StatusCode
	result.StatusText = resp.Status
	result.Headers = respHeaders
	result.Body = string(bodyBytes)
	result.SizeBytes = len(bodyBytes)
	result.ElapsedMS = float64(time.Since(start).Milliseconds())

	return result
}
