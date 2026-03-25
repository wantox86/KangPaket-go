package core

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"kangpaket/internal/config"
	"kangpaket/internal/model"

	"github.com/google/uuid"
)

// ParsePostmanFile membaca file Postman Collection v2.0 atau v2.1 dan mengonversinya.
func ParsePostmanFile(path string) (*model.PostmanImportResult, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var raw pmCollection
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("bukan file JSON yang valid: %w", err)
	}

	schema := raw.Info.Schema
	if !strings.Contains(schema, "v2.0.0") && !strings.Contains(schema, "v2.1.0") {
		return nil, fmt.Errorf("format tidak dikenali: bukan Postman Collection v2.0 atau v2.1 (schema: %q)", schema)
	}
	if raw.Info.Name == "" {
		return nil, fmt.Errorf("Postman Collection tidak memiliki nama (koleksi kosong?)")
	}

	result := &model.PostmanImportResult{
		CollectionName: raw.Info.Name,
	}

	// Periksa apakah ada scripts di level collection
	if len(raw.Event) > 0 {
		result.Warnings = append(result.Warnings,
			"Pre-request/test scripts di level collection diabaikan.")
	}

	processItems(raw.Item, raw.Info.Name, "", result)

	return result, nil
}

// processItems memproses items Postman secara rekursif.
// folderPath berisi path folder saat ini, dipisah " / ".
func processItems(items []json.RawMessage, collectionName, folderPath string, result *model.PostmanImportResult) {
	for _, rawItem := range items {
		var item pmItem
		if err := json.Unmarshal(rawItem, &item); err != nil {
			continue
		}

		if len(item.Item) > 0 {
			// Ini adalah folder — rekursi
			subPath := collectionName
			if folderPath != "" {
				subPath = folderPath
			}
			if item.Name != "" {
				subPath = subPath + " / " + item.Name
			}
			// Periksa scripts di folder
			if len(item.Event) > 0 {
				result.Warnings = appendUniqueWarning(result.Warnings,
					"Pre-request/test scripts di folder diabaikan.")
			}
			processItems(item.Item, collectionName, subPath, result)
			continue
		}

		if item.Request == nil {
			// Item tanpa request — skip
			result.Skipped = append(result.Skipped,
				fmt.Sprintf("%s (tidak memiliki request)", item.Name))
			continue
		}

		// Periksa scripts di request
		if len(item.Event) > 0 {
			result.Warnings = appendUniqueWarning(result.Warnings,
				"Pre-request/test scripts di request diabaikan.")
		}

		// Tentukan collection target
		targetColl := folderPath
		if targetColl == "" {
			targetColl = collectionName
		}

		profile, warnings, skip, skipReason := convertRequest(item.Name, targetColl, item.Request)
		result.Warnings = append(result.Warnings, warnings...)
		if skip {
			result.Skipped = append(result.Skipped,
				fmt.Sprintf("%s (%s)", item.Name, skipReason))
			continue
		}
		result.Profiles = append(result.Profiles, *profile)
		result.TotalItems++
	}
}

// convertRequest mengonversi satu pmRequest menjadi RequestProfile.
// Mengembalikan (profile, warnings, skip, skipReason).
func convertRequest(name, collection string, req *pmRequest) (*model.RequestProfile, []string, bool, string) {
	var warnings []string
	now := time.Now().UTC().Format(time.RFC3339)

	profile := &model.RequestProfile{
		ID:          uuid.New().String(),
		Name:        name,
		Collection:  collection,
		Method:      strings.ToUpper(req.Method),
		CreatedAt:   now,
		UpdatedAt:   now,
		VerifySSL:   true,
		FollowRedirects: true,
	}
	if profile.Method == "" {
		profile.Method = config.MethodGET
	}

	// --- URL ---
	rawURL, params := parsePostmanURL(req.URL)
	profile.URL = rawURL
	if len(params) > 0 {
		profile.Params = params
	}

	// Periksa Postman variables {{...}} di URL
	if strings.Contains(rawURL, "{{") {
		warnings = appendUniqueWarning(warnings,
			fmt.Sprintf("Request '%s' mengandung Postman variables ({{...}}) — dibiarkan as-is.", name))
	}

	// --- Headers ---
	profile.Headers = make(map[string]string)
	for _, h := range req.Header {
		if h.Disabled {
			continue
		}
		profile.Headers[h.Key] = h.Value
	}
	if len(profile.Headers) == 0 {
		profile.Headers = nil
	}

	// --- Body ---
	if req.Body != nil {
		switch req.Body.Mode {
		case "raw":
			profile.BodyType = config.BodyTypeRaw
			profile.BodyContent = req.Body.Raw

			// Content-Type dari language option
			lang := strings.ToLower(req.Body.Options.Raw.Language)
			ct := contentTypeFromLanguage(lang)
			if ct != "" && (profile.Headers == nil || profile.Headers["Content-Type"] == "") {
				if profile.Headers == nil {
					profile.Headers = make(map[string]string)
				}
				profile.Headers["Content-Type"] = ct
			}

		case "urlencoded":
			profile.BodyType = config.BodyTypeURLEncoded
			form := make(map[string]string)
			for _, kv := range req.Body.URLEncoded {
				if !kv.Disabled {
					form[kv.Key] = kv.Value
				}
			}
			profile.BodyForm = form

		case "formdata":
			profile.BodyType = config.BodyTypeFormData
			form := make(map[string]string)
			for _, fd := range req.Body.FormData {
				if fd.Disabled {
					continue
				}
				if strings.ToLower(fd.Type) == "file" {
					warnings = appendUniqueWarning(warnings,
						fmt.Sprintf("Request '%s': form-data bertipe file diabaikan (tidak didukung).", name))
					continue
				}
				form[fd.Key] = fd.Value
			}
			profile.BodyForm = form

		case "graphql":
			profile.BodyType = config.BodyTypeRaw
			gql := map[string]interface{}{
				"query": req.Body.GraphQL.Query,
			}
			if req.Body.GraphQL.Variables != "" {
				var vars interface{}
				if json.Unmarshal([]byte(req.Body.GraphQL.Variables), &vars) == nil {
					gql["variables"] = vars
				}
			}
			body, _ := json.Marshal(gql)
			profile.BodyContent = string(body)
			if profile.Headers == nil {
				profile.Headers = make(map[string]string)
			}
			profile.Headers["Content-Type"] = "application/json"
			warnings = appendUniqueWarning(warnings,
				fmt.Sprintf("Request '%s': body GraphQL dikonversi ke JSON raw.", name))

		case "file":
			warnings = append(warnings,
				fmt.Sprintf("Request '%s': body bertipe file diabaikan.", name))
			// Body kosong — lanjut tanpa skip seluruh request

		default:
			if req.Body.Mode != "" && req.Body.Mode != "none" {
				warnings = appendUniqueWarning(warnings,
					fmt.Sprintf("Request '%s': body mode '%s' tidak dikenali, diabaikan.", name, req.Body.Mode))
			}
		}
	}

	// --- Auth ---
	if len(req.Auth) > 0 {
		authType, authData, authWarn := parsePostmanAuth(req.Auth)
		if authWarn != "" {
			warnings = appendUniqueWarning(warnings,
				fmt.Sprintf("Request '%s': auth %s", name, authWarn))
		}
		profile.AuthType = authType
		profile.AuthData = authData
	} else {
		profile.AuthType = config.AuthTypeNone
	}

	return profile, warnings, false, ""
}

// parsePostmanURL mem-parse URL dari RawMessage (bisa string atau object).
func parsePostmanURL(raw json.RawMessage) (string, map[string]string) {
	if len(raw) == 0 {
		return "", nil
	}

	// Coba string terlebih dahulu (v2.0 kadang pakai string polos)
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s, nil
	}

	// Coba object
	var obj struct {
		Raw   string       `json:"raw"`
		Query []pmKeyValue `json:"query"`
	}
	if err := json.Unmarshal(raw, &obj); err == nil {
		params := make(map[string]string)
		for _, q := range obj.Query {
			if !q.Disabled && q.Key != "" {
				params[q.Key] = q.Value
			}
		}
		if len(params) == 0 {
			params = nil
		}
		return obj.Raw, params
	}

	return "", nil
}

// parsePostmanAuth mem-parse auth dari RawMessage.
// Mengembalikan (authType, authData, warningMsg).
func parsePostmanAuth(raw json.RawMessage) (string, map[string]string, string) {
	var obj struct {
		Type   string       `json:"type"`
		Bearer []pmKeyValue `json:"bearer"`
		Basic  []pmKeyValue `json:"basic"`
		APIKey []pmKeyValue `json:"apikey"`
	}
	if err := json.Unmarshal(raw, &obj); err != nil {
		return config.AuthTypeNone, nil, ""
	}

	switch strings.ToLower(obj.Type) {
	case "bearer":
		data := map[string]string{}
		for _, kv := range obj.Bearer {
			if kv.Key == "token" {
				data["token"] = kv.Value
			}
		}
		return config.AuthTypeBearer, data, ""

	case "basic":
		data := map[string]string{}
		for _, kv := range obj.Basic {
			switch kv.Key {
			case "username":
				data["username"] = kv.Value
			case "password":
				data["password"] = kv.Value
			}
		}
		return config.AuthTypeBasic, data, ""

	case "apikey":
		data := map[string]string{}
		for _, kv := range obj.APIKey {
			switch kv.Key {
			case "key":
				data["key_name"] = kv.Value
			case "value":
				data["value"] = kv.Value
			}
		}
		return config.AuthTypeAPIKey, data, ""

	case "noauth", "":
		return config.AuthTypeNone, nil, ""

	default:
		return config.AuthTypeNone, nil,
			fmt.Sprintf("tipe '%s' tidak didukung — auth diabaikan.", obj.Type)
	}
}

// contentTypeFromLanguage mengembalikan Content-Type header dari nama bahasa Postman.
func contentTypeFromLanguage(lang string) string {
	switch lang {
	case "json":
		return "application/json"
	case "xml":
		return "application/xml"
	case "html":
		return "text/html"
	case "text":
		return "text/plain"
	case "javascript":
		return "application/javascript"
	default:
		return ""
	}
}

func appendUniqueWarning(warnings []string, w string) []string {
	for _, existing := range warnings {
		if existing == w {
			return warnings
		}
	}
	return append(warnings, w)
}

// --- Raw Postman JSON structures ---

type pmCollection struct {
	Info  pmInfo            `json:"info"`
	Item  []json.RawMessage `json:"item"`
	Auth  json.RawMessage   `json:"auth"`
	Event []json.RawMessage `json:"event"`
}

type pmInfo struct {
	Name   string `json:"name"`
	Schema string `json:"schema"`
}

type pmItem struct {
	Name    string            `json:"name"`
	Item    []json.RawMessage `json:"item"`
	Request *pmRequest        `json:"request"`
	Event   []json.RawMessage `json:"event"`
}

type pmRequest struct {
	Method string          `json:"method"`
	Header []pmHeader      `json:"header"`
	URL    json.RawMessage `json:"url"`
	Body   *pmBody         `json:"body"`
	Auth   json.RawMessage `json:"auth"`
}

type pmHeader struct {
	Key      string `json:"key"`
	Value    string `json:"value"`
	Disabled bool   `json:"disabled"`
}

type pmBody struct {
	Mode       string        `json:"mode"`
	Raw        string        `json:"raw"`
	URLEncoded []pmKeyValue  `json:"urlencoded"`
	FormData   []pmFormData  `json:"formdata"`
	GraphQL    pmGraphQL     `json:"graphql"`
	Options    pmBodyOptions `json:"options"`
}

type pmKeyValue struct {
	Key      string `json:"key"`
	Value    string `json:"value"`
	Disabled bool   `json:"disabled"`
}

type pmFormData struct {
	Key      string `json:"key"`
	Value    string `json:"value"`
	Type     string `json:"type"`
	Disabled bool   `json:"disabled"`
}

type pmGraphQL struct {
	Query     string `json:"query"`
	Variables string `json:"variables"`
}

type pmBodyOptions struct {
	Raw struct {
		Language string `json:"language"`
	} `json:"raw"`
}
