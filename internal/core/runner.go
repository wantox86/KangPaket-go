package core

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"kangpaket/internal/model"

	"github.com/PaesslerAG/jsonpath"
)

// RunnerEngine mengeksekusi sekumpulan request secara sekuensial atau paralel.
type RunnerEngine struct {
	client   *HttpClient
	settings *Settings
	stopFlag atomic.Bool
}

// NewRunnerEngine membuat RunnerEngine baru.
func NewRunnerEngine(client *HttpClient, settings *Settings) *RunnerEngine {
	return &RunnerEngine{client: client, settings: settings}
}

// Stop menghentikan run yang sedang berjalan.
func (r *RunnerEngine) Stop() {
	r.stopFlag.Store(true)
}

// Run mengeksekusi runner secara asinkron (goroutine background).
// Semua callback aman dipanggil dari goroutine (Fyne thread-safe).
func (r *RunnerEngine) Run(
	cfg *model.RunnerConfig,
	profiles []*model.RequestProfile,
	csvData []map[string]string,
	onItemDone func(*model.RunItemResult),
	onProgress func(done, total int),
	onFinished func(*model.RunnerResult),
) {
	r.stopFlag.Store(false)

	go func() {
		start := time.Now()

		iterCount := cfg.IterationCount
		if iterCount < 1 {
			iterCount = 1
		}
		if len(csvData) > 0 {
			iterCount = len(csvData)
		}

		type workItem struct {
			profile   *model.RequestProfile
			iteration int
			csvRow    map[string]string
		}

		var items []workItem
		for _, p := range profiles {
			for i := 0; i < iterCount; i++ {
				var row map[string]string
				if i < len(csvData) {
					row = csvData[i]
				}
				items = append(items, workItem{p, i + 1, row})
			}
		}

		total := len(items)
		result := &model.RunnerResult{
			Config: *cfg,
			Total:  total,
		}

		var mu sync.Mutex
		doneCount := 0

		record := func(ir *model.RunItemResult) {
			mu.Lock()
			result.Items = append(result.Items, *ir)
			switch ir.Status {
			case "success":
				result.Passed++
			case "failed":
				result.Failed++
			case "error":
				result.Errors++
			case "skipped":
				result.Skipped++
			}
			doneCount++
			dc := doneCount
			mu.Unlock()

			if onItemDone != nil {
				onItemDone(ir)
			}
			if onProgress != nil {
				onProgress(dc, total)
			}
		}

		skippedItem := func(wi workItem) *model.RunItemResult {
			return &model.RunItemResult{
				ProfileID:   wi.profile.ID,
				ProfileName: wi.profile.Name,
				Iteration:   wi.iteration,
				Status:      "skipped",
				Timestamp:   time.Now().UTC().Format(time.RFC3339),
			}
		}

		executeItem := func(wi workItem) *model.RunItemResult {
			ir := &model.RunItemResult{
				ProfileID:   wi.profile.ID,
				ProfileName: wi.profile.Name,
				Iteration:   wi.iteration,
				Timestamp:   time.Now().UTC().Format(time.RFC3339),
			}

			p := substituteCSV(wi.profile, wi.csvRow)
			resp := r.client.Execute(p)

			ir.StatusCode = resp.StatusCode
			ir.ElapsedMS = resp.ElapsedMS
			ir.SizeBytes = resp.SizeBytes
			ir.Error = resp.Error

			if resp.Error != "" {
				ir.Status = "error"
				return ir
			}

			ir.AssertionResults = evaluateAssertions(cfg.Assertions, resp)

			allPassed := true
			for _, ar := range ir.AssertionResults {
				if !ar.Passed {
					allPassed = false
					break
				}
			}
			if allPassed {
				ir.Status = "success"
			} else {
				ir.Status = "failed"
			}
			return ir
		}

		if cfg.RunMode == "parallel" {
			maxWorkers := len(profiles)
			if maxWorkers > 5 {
				maxWorkers = 5
			}
			if maxWorkers < 1 {
				maxWorkers = 1
			}

			sem := make(chan struct{}, maxWorkers)
			var wg sync.WaitGroup
			var parallelStop atomic.Bool

			for _, item := range items {
				if r.stopFlag.Load() || parallelStop.Load() {
					record(skippedItem(item))
					continue
				}
				wg.Add(1)
				sem <- struct{}{}
				go func(wi workItem) {
					defer wg.Done()
					defer func() { <-sem }()

					if r.stopFlag.Load() || parallelStop.Load() {
						record(skippedItem(wi))
						return
					}

					// Recover panics agar runner tidak crash
					defer func() {
						if rec := recover(); rec != nil {
							ir := skippedItem(wi)
							ir.Status = "error"
							ir.Error = fmt.Sprintf("panic: %v", rec)
							record(ir)
						}
					}()

					ir := executeItem(wi)
					record(ir)

					if cfg.StopOnFailure && (ir.Status == "failed" || ir.Status == "error") {
						parallelStop.Store(true)
						r.stopFlag.Store(true)
					}
				}(item)
			}
			wg.Wait()
		} else {
			// Sequential mode
			for _, item := range items {
				if r.stopFlag.Load() {
					record(skippedItem(item))
					continue
				}

				func() {
					defer func() {
						if rec := recover(); rec != nil {
							ir := skippedItem(item)
							ir.Status = "error"
							ir.Error = fmt.Sprintf("panic: %v", rec)
							record(ir)
						}
					}()
					ir := executeItem(item)
					record(ir)

					if cfg.StopOnFailure && (ir.Status == "failed" || ir.Status == "error") {
						r.stopFlag.Store(true)
					}
				}()

				if !r.stopFlag.Load() && cfg.DelayBetweenMS > 0 {
					time.Sleep(time.Duration(cfg.DelayBetweenMS) * time.Millisecond)
				}
			}
		}

		result.TotalElapsedMS = float64(time.Since(start).Milliseconds())
		result.FinishedAt = time.Now().UTC().Format(time.RFC3339)

		if onFinished != nil {
			onFinished(result)
		}
	}()
}

// ParseCSVFile membaca file CSV dan mengembalikan baris sebagai slice of map.
// Baris pertama digunakan sebagai header (nama kolom).
func ParseCSVFile(path string) ([]map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	records, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(records) < 2 {
		return nil, fmt.Errorf("CSV harus memiliki setidaknya satu baris header dan satu baris data")
	}

	headers := records[0]
	var rows []map[string]string
	for _, rec := range records[1:] {
		row := make(map[string]string, len(headers))
		for i, h := range headers {
			if i < len(rec) {
				row[h] = rec[i]
			}
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// ExportResultJSON menyimpan RunnerResult ke file JSON.
func ExportResultJSON(result *model.RunnerResult, path string) error {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// ExportResultCSV menyimpan item-item RunnerResult ke file CSV.
func ExportResultCSV(result *model.RunnerResult, path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	defer w.Flush()

	header := []string{"#", "Profile", "Iteration", "Status", "StatusCode", "ElapsedMS", "SizeBytes", "Error"}
	if err := w.Write(header); err != nil {
		return err
	}

	for i, item := range result.Items {
		row := []string{
			strconv.Itoa(i + 1),
			item.ProfileName,
			strconv.Itoa(item.Iteration),
			item.Status,
			strconv.Itoa(item.StatusCode),
			fmt.Sprintf("%.0f", item.ElapsedMS),
			strconv.Itoa(item.SizeBytes),
			item.Error,
		}
		if err := w.Write(row); err != nil {
			return err
		}
	}
	return nil
}

// --- Helpers ---

// substituteCSV mengganti placeholder {{ColumnName}} dalam profil dengan nilai dari baris CSV.
func substituteCSV(profile *model.RequestProfile, row map[string]string) *model.RequestProfile {
	if len(row) == 0 {
		return profile
	}
	p := *profile

	p.URL = subVars(p.URL, row)
	p.BodyContent = subVars(p.BodyContent, row)

	if profile.Headers != nil {
		p.Headers = make(map[string]string, len(profile.Headers))
		for k, v := range profile.Headers {
			p.Headers[k] = subVars(v, row)
		}
	}
	if profile.Params != nil {
		p.Params = make(map[string]string, len(profile.Params))
		for k, v := range profile.Params {
			p.Params[k] = subVars(v, row)
		}
	}
	if profile.BodyForm != nil {
		p.BodyForm = make(map[string]string, len(profile.BodyForm))
		for k, v := range profile.BodyForm {
			p.BodyForm[k] = subVars(v, row)
		}
	}
	if profile.AuthData != nil {
		p.AuthData = make(map[string]string, len(profile.AuthData))
		for k, v := range profile.AuthData {
			p.AuthData[k] = subVars(v, row)
		}
	}
	return &p
}

func subVars(s string, row map[string]string) string {
	for k, v := range row {
		s = strings.ReplaceAll(s, "{{"+k+"}}", v)
	}
	return s
}

// evaluateAssertions mengevaluasi semua assertion rule terhadap response.
func evaluateAssertions(rules []model.AssertionRule, resp *model.ResponseResult) []model.AssertionResult {
	results := make([]model.AssertionResult, 0, len(rules))
	for _, rule := range rules {
		name := rule.Name
		if name == "" {
			name = rule.Type
		}
		passed, actual := evalOne(rule, resp)
		results = append(results, model.AssertionResult{
			Name:     name,
			Passed:   passed,
			Expected: rule.Expected,
			Actual:   actual,
		})
	}
	return results
}

func evalOne(rule model.AssertionRule, resp *model.ResponseResult) (bool, string) {
	switch rule.Type {
	case model.AssertStatusCodeEquals:
		expected, _ := strconv.Atoi(strings.TrimSpace(rule.Expected))
		return resp.StatusCode == expected, strconv.Itoa(resp.StatusCode)

	case model.AssertStatusCodeIn:
		actual := strconv.Itoa(resp.StatusCode)
		for _, part := range strings.Split(rule.Expected, ",") {
			code, _ := strconv.Atoi(strings.TrimSpace(part))
			if resp.StatusCode == code {
				return true, actual
			}
		}
		return false, actual

	case model.AssertResponseTimeLessThan:
		expected, _ := strconv.ParseFloat(strings.TrimSpace(rule.Expected), 64)
		actual := fmt.Sprintf("%.0f ms", resp.ElapsedMS)
		return resp.ElapsedMS < expected, actual

	case model.AssertBodyContains:
		if strings.Contains(resp.Body, rule.Expected) {
			return true, "(mengandung substring)"
		}
		return false, "(tidak ditemukan)"

	case model.AssertBodyJSONPathEquals:
		var data interface{}
		if err := json.Unmarshal([]byte(resp.Body), &data); err != nil {
			return false, "JSON tidak valid: " + err.Error()
		}
		val, err := jsonpath.Get(rule.Target, data)
		if err != nil {
			return false, "path error: " + err.Error()
		}
		actual := fmt.Sprintf("%v", val)
		return actual == rule.Expected, actual

	case model.AssertHeaderExists:
		for k := range resp.Headers {
			if strings.EqualFold(k, rule.Target) {
				return true, "(ada)"
			}
		}
		return false, "(tidak ada)"

	case model.AssertHeaderEquals:
		for k, v := range resp.Headers {
			if strings.EqualFold(k, rule.Target) {
				return v == rule.Expected, v
			}
		}
		return false, "(header tidak ada)"

	default:
		return false, "tipe assertion tidak dikenal: " + rule.Type
	}
}
