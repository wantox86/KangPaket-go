package model

// Assertion type constants.
const (
	AssertStatusCodeEquals     = "status_code_equals"
	AssertStatusCodeIn         = "status_code_in"
	AssertResponseTimeLessThan = "response_time_less_than"
	AssertBodyContains         = "body_contains"
	AssertBodyJSONPathEquals   = "body_json_path_equals"
	AssertHeaderExists         = "header_exists"
	AssertHeaderEquals         = "header_equals"
)

// AssertionRule mendefinisikan satu aturan assertion untuk runner.
type AssertionRule struct {
	Name     string `json:"name"`     // Label assertion (opsional)
	Type     string `json:"type"`     // Tipe assertion (konstanta di atas)
	Target   string `json:"target"`   // Header name atau JSONPath expression
	Expected string `json:"expected"` // Nilai yang diharapkan
}

// RunnerConfig menyimpan konfigurasi eksekusi collection runner.
type RunnerConfig struct {
	ID             string          `json:"id"`
	Name           string          `json:"name"`
	ProfileIDs     []string        `json:"profile_ids"`
	IterationCount int             `json:"iteration_count"`
	DelayBetweenMS int             `json:"delay_between_ms"`
	StopOnFailure  bool            `json:"stop_on_failure"`
	RunMode        string          `json:"run_mode"` // "sequential" | "parallel"
	Assertions     []AssertionRule `json:"assertions,omitempty"`
	CreatedAt      string          `json:"created_at"`
}

// AssertionResult menyimpan hasil evaluasi satu assertion.
type AssertionResult struct {
	Name     string `json:"name"`
	Passed   bool   `json:"passed"`
	Expected string `json:"expected"`
	Actual   string `json:"actual"`
}

// RunItemResult menyimpan hasil eksekusi satu request dalam runner.
type RunItemResult struct {
	ProfileID        string            `json:"profile_id"`
	ProfileName      string            `json:"profile_name"`
	Iteration        int               `json:"iteration"`
	Status           string            `json:"status"` // "success" | "failed" | "error" | "skipped"
	StatusCode       int               `json:"status_code"`
	ElapsedMS        float64           `json:"elapsed_ms"`
	SizeBytes        int               `json:"size_bytes"`
	Error            string            `json:"error,omitempty"`
	AssertionResults []AssertionResult `json:"assertion_results"`
	Timestamp        string            `json:"timestamp"`
}

// RunnerResult menyimpan keseluruhan hasil satu sesi runner.
type RunnerResult struct {
	Config         RunnerConfig    `json:"config"`
	Items          []RunItemResult `json:"items"`
	Total          int             `json:"total"`
	Passed         int             `json:"passed"`
	Failed         int             `json:"failed"`
	Errors         int             `json:"errors"`
	Skipped        int             `json:"skipped"`
	TotalElapsedMS float64         `json:"total_elapsed_ms"`
	FinishedAt     string          `json:"finished_at"`
}

// PostmanImportResult menyimpan hasil parsing file Postman Collection.
type PostmanImportResult struct {
	CollectionName string           `json:"collection_name"`
	TotalItems     int              `json:"total_items"`
	Profiles       []RequestProfile `json:"profiles"`
	Warnings       []string         `json:"warnings"`
	Skipped        []string         `json:"skipped"`
}
