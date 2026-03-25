// Package config menyimpan konstanta dan nilai default untuk seluruh aplikasi.
package config

const (
	AppName    = "KangPaket"
	AppVersion = "1.0.0-go"
	AppID      = "com.internal.kangpaket"

	// HTTP Methods
	MethodGET     = "GET"
	MethodPOST    = "POST"
	MethodPUT     = "PUT"
	MethodPATCH   = "PATCH"
	MethodDELETE  = "DELETE"
	MethodHEAD    = "HEAD"
	MethodOPTIONS = "OPTIONS"

	// Body types
	BodyTypeNone       = "none"
	BodyTypeRaw        = "raw"
	BodyTypeFormData   = "form-data"
	BodyTypeURLEncoded = "x-www-form-urlencoded"

	// Auth types
	AuthTypeNone   = "none"
	AuthTypeBasic  = "basic"
	AuthTypeBearer = "bearer"
	AuthTypeAPIKey = "api-key"

	// Default settings
	DefaultTimeout       = 30.0
	DefaultMaxResponseMB = 10
	DefaultFontSize      = 13
	DefaultCollection    = "Default"
	DefaultTheme         = "dark"

	// Paths
	ProfilesDir      = "data/profiles"
	SettingsFile     = "data/settings.json"
	RunnerResultsDir = "data/runner_results"

	// HTTP
	UserAgent = "KangPaket/1.0-go"
)

// HTTPMethods adalah daftar semua method yang didukung, berurutan untuk UI.
var HTTPMethods = []string{
	MethodGET,
	MethodPOST,
	MethodPUT,
	MethodPATCH,
	MethodDELETE,
	MethodHEAD,
	MethodOPTIONS,
}
