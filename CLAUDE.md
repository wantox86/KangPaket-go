# CLAUDE.md — KangPaket (Go Edition)

> Internal HTTP API Client Desktop App
> Postman-equivalent, built with Go + Fyne, lightweight, production-ready.
> **Target versi: 1.0.0-go**

---

## 1. Project Overview

**KangPaket** adalah aplikasi desktop HTTP API client untuk kebutuhan internal kantor. Versi ini adalah port dari Python/CustomTkinter ke **Go + Fyne** dengan tujuan utama: binary lebih kecil, startup lebih cepat, RAM lebih efisien, dan distribusi single-file tanpa bundled interpreter.

Semua fitur dari versi Python v1.0.1 dipertahankan:
- Semua HTTP method + auth types + body types
- Profile manager (CRUD, collection, export/import)
- Collection Runner (sequential/parallel, assertions, CSV substitution)
- Postman Collection importer (v2.0 & v2.1)
- Settings global + per-request override

### Stack

| Layer | Pilihan | Alasan |
|---|---|---|
| Language | **Go 1.22+** | Single binary, goroutines native, fast compile |
| GUI Framework | **Fyne v2** | Cross-platform, pure Go, aktif dikembangkan |
| HTTP Client | `net/http` stdlib + wrapper | Cukup untuk semua kebutuhan |
| JSON | `encoding/json` stdlib | Zero dependency |
| UUID | `github.com/google/uuid` | Kecil, stabil |
| JSONPath | `github.com/PaesslerAG/jsonpath` | Untuk assertions runner |
| CSV Parsing | `encoding/csv` stdlib | Built-in |
| Packaging | `go build` + `fyne package` | Native binary, tidak perlu bundler |

---

## 2. Struktur Direktori

```
kangpaket/
├── CLAUDE.md
├── README.md
├── go.mod
├── go.sum
├── main.go                          # Entry point
├── build.bat                        # Build script Windows
├── build.sh                         # Build script Linux/macOS
│
├── internal/
│   ├── config/
│   │   └── config.go                # App-wide constants & defaults
│   │
│   ├── model/
│   │   ├── request.go               # RequestProfile struct
│   │   ├── response.go              # ResponseResult struct
│   │   └── runner.go                # RunnerConfig, RunItemResult, RunnerResult, PostmanImportResult
│   │
│   ├── core/
│   │   ├── httpclient.go            # HTTP request engine
│   │   ├── profilemanager.go        # CRUD profil ke disk
│   │   ├── settings.go              # Settings manager (baca/tulis settings.json)
│   │   ├── runner.go                # Collection runner engine
│   │   └── postmanimporter.go       # Parser Postman Collection v2.0 & v2.1
│   │
│   └── ui/
│       ├── appwindow.go             # Main window & layout root
│       ├── sidebar.go               # Panel kiri: daftar profil
│       ├── requestpanel.go          # Panel tengah: form request
│       ├── responsepanel.go         # Panel kanan/bawah: tampilan response
│       ├── settingsdialog.go        # Dialog pengaturan global
│       ├── profiledialog.go         # Dialog save/rename/delete profil
│       ├── runnerwindow.go          # Window runner
│       ├── postmandialog.go         # Dialog preview import Postman
│       └── widget/
│           ├── keyvalueeditor.go    # Reusable tabel key-value
│           ├── jsonviewer.go        # Syntax-highlighted JSON viewer
│           └── runnerresultrow.go   # Widget satu baris hasil runner
│
├── data/
│   ├── profiles/                    # Direktori penyimpanan profil JSON
│   │   └── .gitkeep
│   ├── runner_results/              # Direktori simpan hasil runner
│   │   └── .gitkeep
│   └── settings.json                # File pengaturan global app
│
└── assets/
    ├── KangPaket-ico.png            # Icon (Fyne pakai PNG)
    └── KangPaket.icns               # Icon macOS (opsional)
```

---

## 3. Models (Go Structs)

### `internal/model/request.go`

```go
package model

type RequestProfile struct {
    ID              string            `json:"id"`
    Name            string            `json:"name"`
    Collection      string            `json:"collection"`
    Method          string            `json:"method"`   // GET POST PUT PATCH DELETE HEAD OPTIONS
    URL             string            `json:"url"`
    Headers         map[string]string `json:"headers"`
    Params          map[string]string `json:"params"`
    BodyType        string            `json:"body_type"`    // none | raw | form-data | x-www-form-urlencoded
    BodyContent     string            `json:"body_content"` // Raw body string
    BodyForm        map[string]string `json:"body_form"`    // Form fields
    AuthType        string            `json:"auth_type"`    // none | basic | bearer | api-key
    AuthData        map[string]string `json:"auth_data"`
    Timeout         float64           `json:"timeout"`          // 0 = pakai default global
    FollowRedirects bool              `json:"follow_redirects"`
    VerifySSL       bool              `json:"verify_ssl"`
    CreatedAt       string            `json:"created_at"` // ISO 8601
    UpdatedAt       string            `json:"updated_at"`
}
```

### `internal/model/response.go`

```go
package model

type ResponseResult struct {
    StatusCode  int               `json:"status_code"`
    StatusText  string            `json:"status_text"`
    Headers     map[string]string `json:"headers"`
    Body        string            `json:"body"`
    ElapsedMS   float64           `json:"elapsed_ms"`
    SizeBytes   int               `json:"size_bytes"`
    Timestamp   string            `json:"timestamp"`
    Error       string            `json:"error,omitempty"`
}
```

### `internal/model/runner.go`

```go
package model

type RunnerConfig struct {
    ID             string   `json:"id"`
    Name           string   `json:"name"`
    ProfileIDs     []string `json:"profile_ids"`
    IterationCount int      `json:"iteration_count"`
    DelayBetweenMS int      `json:"delay_between_ms"`
    StopOnFailure  bool     `json:"stop_on_failure"`
    RunMode        string   `json:"run_mode"` // "sequential" | "parallel"
    CreatedAt      string   `json:"created_at"`
}

type AssertionResult struct {
    Name     string `json:"name"`
    Passed   bool   `json:"passed"`
    Expected string `json:"expected"`
    Actual   string `json:"actual"`
}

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

type RunnerResult struct {
    Config         RunnerConfig   `json:"config"`
    Items          []RunItemResult `json:"items"`
    Total          int            `json:"total"`
    Passed         int            `json:"passed"`
    Failed         int            `json:"failed"`
    Errors         int            `json:"errors"`
    Skipped        int            `json:"skipped"`
    TotalElapsedMS float64        `json:"total_elapsed_ms"`
    FinishedAt     string         `json:"finished_at"`
}

type PostmanImportResult struct {
    CollectionName string           `json:"collection_name"`
    TotalItems     int              `json:"total_items"`
    Profiles       []RequestProfile `json:"profiles"`
    Warnings       []string         `json:"warnings"`
    Skipped        []string         `json:"skipped"`
}
```

---

## 4. Core Modules

### 4.1 `internal/core/httpclient.go`

**Tugas:** Eksekusi HTTP request berdasarkan `RequestProfile`, kembalikan `ResponseResult`.

**Implementasi wajib:**
- Gunakan `net/http` stdlib dengan `http.Client` yang dikonfigurasi per-request.
- Dukung semua method: `GET`, `POST`, `PUT`, `PATCH`, `DELETE`, `HEAD`, `OPTIONS`.
- Dukung body type:
  - `none` → tidak ada body
  - `raw` → `strings.NewReader(bodyContent)`, Content-Type dari headers
  - `form-data` → `multipart.NewWriter`
  - `x-www-form-urlencoded` → `url.Values` encode
- Dukung auth type:
  - `none` → tidak ada auth
  - `bearer` → header `Authorization: Bearer <token>`
  - `basic` → `req.SetBasicAuth(username, password)`
  - `api-key` → header custom sesuai `auth_data["key_name"]` dan `auth_data["value"]`
- Tangkap semua error ke `ResponseResult.Error`.
- Hitung `ElapsedMS` dengan `time.Since(start).Milliseconds()`.
- Hitung `SizeBytes` dari `len(body)`.
- Set `http.Client.Transport` dengan custom `http.Transport` untuk kontrol TLS verify (`InsecureSkipVerify`).
- Set timeout via `http.Client.Timeout` (0 = no timeout).
- Follow redirects: set `http.Client.CheckRedirect` untuk kontrol.

```go
type HttpClient struct {
    settings *Settings
}

func NewHttpClient(settings *Settings) *HttpClient

func (c *HttpClient) Execute(profile *model.RequestProfile) *model.ResponseResult
```

### 4.2 `internal/core/profilemanager.go`

**Tugas:** CRUD profil request, simpan ke disk, export/import JSON.

```go
type ProfileManager struct {
    dataDir string // path ke data/profiles/
}

func NewProfileManager(dataDir string) *ProfileManager

func (pm *ProfileManager) LoadAll() ([]*model.RequestProfile, error)
func (pm *ProfileManager) Save(profile *model.RequestProfile) error
func (pm *ProfileManager) Delete(id string) error
func (pm *ProfileManager) DeleteCollection(name string) ([]string, error)
    // Hapus semua profil dalam collection, return list ID yang dihapus
func (pm *ProfileManager) Get(id string) (*model.RequestProfile, error)
func (pm *ProfileManager) Duplicate(profile *model.RequestProfile) *model.RequestProfile
    // UUID baru, nama + " (copy)"
func (pm *ProfileManager) GetCollections() []string
    // Sorted unique collection names
func (pm *ProfileManager) GetByCollection() map[string][]*model.RequestProfile
func (pm *ProfileManager) Export(profiles []*model.RequestProfile, path string) error
func (pm *ProfileManager) Import(path string) ([]*model.RequestProfile, error)
    // ID konflik → UUID baru; nama konflik → suffix " (imported)"
```

**Format file:**
- Satu file per profil: `data/profiles/<uuid>.json`
- Format export:

```json
{
  "version": "1.0",
  "app": "KangPaket",
  "exported_at": "2025-01-01T00:00:00Z",
  "profiles": [ ... ]
}
```

### 4.3 `internal/core/settings.go`

**Tugas:** Baca/tulis `data/settings.json`.

```go
type Settings struct {
    DefaultTimeout    float64 `json:"default_timeout"`     // detik, default 30
    FollowRedirects   bool    `json:"follow_redirects"`    // default true
    VerifySSL         bool    `json:"verify_ssl"`          // default true
    MaxResponseSizeMB int     `json:"max_response_size_mb"` // default 10
    Theme             string  `json:"theme"`               // "dark" | "light" | "system"
    FontSize          int     `json:"font_size"`           // default 13
    DefaultCollection string  `json:"default_collection"`  // default "Default"
    ProxyEnabled      bool    `json:"proxy_enabled"`
    ProxyHTTP         string  `json:"proxy_http"`
    ProxyHTTPS        string  `json:"proxy_https"`
}

func LoadSettings(path string) (*Settings, error)
func (s *Settings) Save(path string) error
func (s *Settings) ResetToDefaults()
```

### 4.4 `internal/core/runner.go`

**Tugas:** Eksekusi sekumpulan `RequestProfile` secara sekuensial atau paralel, evaluasi assertions, emit progress via channel/callback.

```go
type RunnerEngine struct {
    client   *HttpClient
    settings *Settings
    stopCh   chan struct{}
}

func NewRunnerEngine(client *HttpClient, settings *Settings) *RunnerEngine

func (r *RunnerEngine) Run(
    config *model.RunnerConfig,
    profiles []*model.RequestProfile,
    csvData []map[string]string,      // nil jika tidak ada CSV
    onItemDone func(*model.RunItemResult),
    onProgress func(done, total int),
    onFinished func(*model.RunnerResult),
)

func (r *RunnerEngine) Stop()
```

**Logika eksekusi:**

1. **Sequential mode:**
   - Iterasi profil sesuai urutan `config.ProfileIDs`
   - Setiap profil dieksekusi `IterationCount` kali (atau jumlah baris CSV jika csvData ada)
   - Sleep `DelayBetweenMS` antar request via `time.Sleep`
   - `StopOnFailure`: jika gagal, sisa item jadi "skipped"

2. **Parallel mode:**
   - Gunakan goroutines dengan `sync.WaitGroup`
   - Max goroutine = `min(len(profiles), 5)` via `semaphore` (buffered channel)
   - Hasil dikumpulkan thread-safe via `sync.Mutex`
   - `StopOnFailure`: set atomic flag, goroutine lain cek sebelum eksekusi

3. **Assertions (7 jenis):**
   - `status_code_equals` → `result.StatusCode == expected`
   - `status_code_in` → `slices.Contains(expected, result.StatusCode)`
   - `response_time_less_than` → `result.ElapsedMS < float64(ms)`
   - `body_contains` → `strings.Contains(result.Body, substring)`
   - `body_json_path_equals` → gunakan `github.com/PaesslerAG/jsonpath`
   - `header_exists` → cek `result.Headers[name]`
   - `header_equals` → `result.Headers[name] == expected`

4. **Variable substitution via CSV:**
   - Placeholder `{{ColumnName}}` di url, headers, params, body_content, body_form, auth_data
   - Gunakan `strings.ReplaceAll` per kolom CSV
   - Jika `csvData` diberikan → jumlah iterasi = `len(csvData)`

5. **Thread-safe UI update:**
   - Semua callback (`onItemDone`, `onProgress`, `onFinished`) dipanggil dari goroutine background
   - UI Fyne aman di-update dari goroutine manapun via `fyne.Do()` atau langsung (Fyne thread-safe)

### 4.5 `internal/core/postmanimporter.go`

**Tugas:** Parse file Postman Collection v2.0 & v2.1 → `PostmanImportResult`.

```go
type PostmanImportError struct {
    Message string
}
func (e *PostmanImportError) Error() string { return e.Message }

func ParsePostmanFile(path string) (*model.PostmanImportResult, error)
```

**Logika mapping** — identik dengan versi Python:

| Aspek | Logika |
|---|---|
| Deteksi versi | Cek `info.schema` mengandung `v2.0.0` atau `v2.1.0` |
| Folder nested | Rekursif, flatten ke `"CollectionName / FolderA / FolderB"` |
| URL | v2.1: `url.raw`; v2.0: string atau object |
| Query params | `url.query[]` → skip `disabled=true` |
| Headers | `header[]` → skip `disabled=true` |
| Body mode `raw` | `body.raw` → `body_content`; language → Content-Type header |
| Body mode `urlencoded` | `body.urlencoded[]` → `body_form` |
| Body mode `formdata` | `body.formdata[]` → `body_form`; skip `type=file` + warning |
| Body mode `graphql` | Serialize ke JSON string + warning |
| Body mode `file` | Skip + warning |
| Auth `bearer` | `auth.bearer[key=token].value` |
| Auth `basic` | `auth.basic[key=username/password]` |
| Auth `apikey` | `auth.apikey[key=key/value/in]` |
| Auth lain (oauth2, aws) | Skip + warning |
| Variables `{{...}}` | Biarkan as-is + warning |
| Scripts/events | Abaikan + warning global jika ada |

---

## 5. UI Modules

> Fyne tidak menggunakan tkinter. Komponen utama: `fyne.io/fyne/v2/widget`, `container`, `canvas`, `dialog`, `theme`.
> Semua UI update aman dari goroutine manapun (Fyne thread-safe).
> Gunakan `fyne.Window` untuk main window, `fyne.NewWindow` untuk window terpisah (runner, settings).

### 5.1 `internal/ui/appwindow.go` — Main Window

**Layout:**
- `container.NewBorder` atau `container.NewHSplit`:
  - **Kiri (220px):** Sidebar
  - **Tengah+Kanan:** `container.NewVSplit` → Request panel (atas) + Response panel (bawah)
- Menu bar via `fyne.NewMainMenu`
- Status bar bawah: `widget.Label`

**Menu `File`:**
- New Request
- Save Profile
- Export Profiles
- Import Profiles (format KangPaket)
- Import from Postman
- Settings (`Ctrl+,`)
- Exit

**Menu `Tools`:**
- Collection Runner
- Copy as cURL
- Clear Response

**Menu `Help`:**
- About KangPaket

**Keyboard shortcuts:**
- `Ctrl+Enter` → Send
- `Ctrl+S` → Save Profile
- `Ctrl+N` → New Request
- `Ctrl+,` → Settings
- `Ctrl+E` → Export Profiles
- `Ctrl+L` → Clear Response

### 5.2 `internal/ui/sidebar.go` — Panel Kiri

**Komponen:**
- Search bar: `widget.Entry` dengan placeholder "Cari nama / URL..."
- Daftar profil: `widget.Tree` atau custom `widget.List` dengan grouping per collection
- Setiap collection header: label nama + tombol ▶ (run) + tombol × (delete collection)
- Setiap profil item: method badge (label berwarna) + nama profil
- Klik profil → load ke request panel
- Right-click / long-press → context menu: Open, Rename, Duplicate, Move to Collection, Delete
- Tombol `+` di atas untuk new request

### 5.3 `internal/ui/requestpanel.go` — Panel Request

**Komponen:**
1. **URL Bar Row:**
   - `widget.Select` untuk method (warna label per method via custom renderer)
   - `widget.Entry` URL (monospace)
   - `widget.Button` SEND (prominent, warna hijau)
   - `widget.Button` Save (teks "Save" atau "Save •" jika dirty)
   - `widget.Button` Delete (merah, hanya aktif untuk profil tersimpan)

2. **Tab request:** `container.NewAppTabs`
   - **Params** → `KeyValueEditor`
   - **Headers** → `KeyValueEditor` + preset quick-add buttons
   - **Body** → `widget.RadioGroup` (none/raw/form-data/urlencoded) + area konten dinamis
     - Raw: `widget.Select` Content-Type + `widget.Entry` multiline (monospace) + tombol Format JSON
     - Form/urlencoded: `KeyValueEditor`
   - **Auth** → `widget.Select` type + form dinamis per type
   - **Settings** → timeout, follow_redirects, verify_ssl per-request override

### 5.4 `internal/ui/responsepanel.go` — Panel Response

**Status bar response:**
- Label status code (warna sesuai 2xx/3xx/4xx/5xx)
- Label elapsed ms
- Label size bytes/KB/MB
- Tombol Copy body
- Tombol Save to File

**Tab response:** `container.NewAppTabs`
- **Body** → auto-detect JSON → `JsonViewer`; image → label info; lainnya → `widget.Entry` readonly (monospace)
  - Toggle Pretty/Raw
  - Warning banner jika truncated
- **Headers** → `widget.Table` read-only (Name | Value) + tombol Copy All
- **Cookies** → parse `Set-Cookie` → `widget.Table` (Name | Value | Domain | Path | Expires)
- **Info** → `widget.Form` read-only: timestamp, status, elapsed, size, error

### 5.5 `internal/ui/widget/keyvalueeditor.go`

Widget custom reusable. Implementasi dengan `widget.BaseWidget`:

```go
type KeyValueEditor struct {
    widget.BaseWidget
    rows       []kvRow
    OnChanged  func(data map[string]string)
}

type kvRow struct {
    enabled bool
    key     string
    value   string
}

func NewKeyValueEditor() *KeyValueEditor
func (e *KeyValueEditor) GetData() map[string]string   // hanya row yang enabled
func (e *KeyValueEditor) SetData(data map[string]string)
```

Setiap baris render: `widget.Check` | `widget.Entry` key | `widget.Entry` value | `widget.Button` ×
Tombol "+ Add Row" di bawah list.

### 5.6 `internal/ui/widget/jsonviewer.go`

Syntax-highlighted JSON viewer menggunakan `widget.RichText`:
- Parse JSON string → tokenize → map token type ke `widget.RichTextStyle`
- Warna token:
  - Key (string sebelum `:`) → cyan `#61affe`
  - String value → hijau `#49cc90`
  - Number → oranye `#fca130`
  - Boolean/null → ungu `#9012fe`
  - Punctuation → foreground default
- Scroll via `container.NewScroll`
- Truncate jika > max_response_size_mb: tampilkan pesan warning di atas

```go
type JsonViewer struct {
    widget.BaseWidget
    content  string
    maxBytes int
}

func NewJsonViewer(maxMB int) *JsonViewer
func (v *JsonViewer) SetContent(json string)
func (v *JsonViewer) SetRaw(raw string) // bypass JSON parse, tampil as-is
```

### 5.7 `internal/ui/settingsdialog.go`

Gunakan `dialog.ShowCustom` dengan form:
- Default Timeout → `widget.Entry` (float)
- Max Response Size MB → `widget.Entry` (int)
- Follow Redirects → `widget.Check`
- Verify SSL → `widget.Check`
- Theme → `widget.Select` (Dark/Light/System)
- Font Size → `widget.Slider` atau `widget.Entry`
- Proxy Enable → `widget.Check`
- Proxy HTTP/HTTPS → `widget.Entry`
- Default Collection → `widget.Entry`
- Tombol Save, Cancel, Reset to Defaults

### 5.8 `internal/ui/runnerwindow.go` — Runner Window

Window top-level terpisah: `app.NewWindow("Collection Runner")`.

**Layout — identik dengan versi Python:**

```
┌─────────────────────────────────────────────────────┐
│  RUNNER CONFIGURATION                               │
│  Run Name: [________________]                       │
│  Collection: [Dropdown ▾]  [Refresh]                │
│  Data File (CSV): [Browse] [Clear]                  │
│  Requests: [Ordered checklist] [Select All/None]    │
│  Iterations: [1] Delay (ms): [0]                    │
│  Mode: (●) Sequential  ( ) Parallel                 │
│  Stop on failure: [✓]                               │
│  [▶ RUN]  [■ STOP]  [Export Results]               │
├─────────────────────────────────────────────────────┤
│  PROGRESS                                           │
│  ProgressBar ████████░░ 8/15                        │
│  ✅ 6  ❌ 2  ⚠ 0  ⏭ 0   elapsed: 3.2s             │
├─────────────────────────────────────────────────────┤
│  RESULTS (scrollable)                               │
│  RunnerResultRow × N                                │
└─────────────────────────────────────────────────────┘
```

- Collection dropdown → auto-populate checklist profil
- CSV data file: `dialog.ShowFileOpen` filter `*.csv` → parse header → tampilkan info kolom
- Progress: `widget.ProgressBar` + label counter
- Summary chips: label text dengan warna per status
- Elapsed counter: `time.Ticker` setiap 1 detik selama run
- Results: `container.NewVScroll` berisi list `RunnerResultRow`

### 5.9 `internal/ui/widget/runnerresultrow.go`

Widget custom dua state (collapsed/expanded):

**Collapsed:**
```
[✅] #3  [POST]  Login API        200 OK   142ms  1.2KB
[❌] #4  [GET]   Get User Profile 404      89ms   0.3KB  [status_code_equals FAILED]
```

**Expanded (klik toggle):**
- `JsonViewer` response body (max 50 baris)
- `widget.Table` assertions: Assertion | Expected | Actual | Result
- `widget.Button` "Open in Main Window"

### 5.10 `internal/ui/postmandialog.go` — Dialog Import Postman

Gunakan `dialog.ShowCustom` atau `fyne.NewWindow`:

```
File: my-api.postman_collection.json
Format: Postman Collection v2.1 ✅
Collection: "My API Collection"
Request ditemukan: 24
Import ke collection: [My API Collection ▾]

PREVIEW (scrollable list dengan checkbox per item):
[✓] POST Login
[✓] GET  Get User Profile
[⚠] GET  Get Orders  ← URL mengandung {{baseUrl}}
[✗] (skip) Raw GraphQL

▼ WARNINGS (3)
• 3 request mengandung variables
• Pre-request scripts diabaikan

[Batal]  [Import 22 Request]
```

- Checkbox per item: `widget.Check`
- Collection target: `widget.Select` (existing) + opsi ketik baru
- Warnings collapsible: `widget.Accordion`
- Tombol Import: label update dinamis sesuai jumlah checked
- Setelah import → tutup dialog, refresh sidebar, tampilkan `dialog.ShowInformation` sukses

---

## 6. `go.mod`

```
module kangpaket

go 1.22

require (
    fyne.io/fyne/v2 v2.5.0
    github.com/google/uuid v1.6.0
    github.com/PaesslerAG/jsonpath v0.1.1
)
```

---

## 7. `main.go`

```go
package main

import (
    "kangpaket/internal/core"
    "kangpaket/internal/ui"

    "fyne.io/fyne/v2/app"
)

func main() {
    a := app.NewWithID("com.internal.kangpaket")
    a.SetIcon(resourceKangPaketIcoPng) // embed via fyne bundle

    settings, _ := core.LoadSettings("data/settings.json")
    client := core.NewHttpClient(settings)
    pm := core.NewProfileManager("data/profiles")

    w := ui.NewAppWindow(a, settings, client, pm)
    w.ShowAndRun()
}
```

---

## 8. Build & Distribution

> Build `.exe` **wajib** dari Windows native (CMD/PowerShell).
> Go menghasilkan binary sesuai OS & ARCH tempat build dijalankan, atau via cross-compile.

### A. Setup awal (sekali)

```bat
:: Install Go 1.22+ dari https://go.dev/dl/
go version

:: Install Fyne CLI (untuk package dengan icon)
go install fyne.io/fyne/v2/cmd/fyne@latest

:: Download dependencies
cd C:\Users\<nama>\projects\kangpaket
go mod tidy
```

### B. Development (jalankan tanpa build)

```bat
go run main.go
```

### C. `build.bat` — Build `.exe` Windows

```bat
@echo off
echo ==============================
echo  KangPaket - Build Windows EXE
echo ==============================

:: Build dengan ldflags untuk hilangkan console window
go build -ldflags="-H windowsgui -s -w" -o dist\KangPaket.exe .

echo.
if exist dist\KangPaket.exe (
    echo [OK] Build sukses: dist\KangPaket.exe
    for %%A in (dist\KangPaket.exe) do echo [INFO] Ukuran: %%~zA bytes
) else (
    echo [GAGAL] exe tidak ditemukan
    exit /b 1
)
```

> Flag `-H windowsgui` → sembunyikan console window (seperti `--windowed` di PyInstaller).
> Flag `-s -w` → strip debug info → binary lebih kecil.

Jalankan: `build.bat` → output: `dist\KangPaket.exe` (~15–25MB, single file, zero dependency)

### D. `build.bat` dengan fyne package (include icon di exe)

```bat
fyne package -os windows -icon assets\KangPaket-ico.png -name KangPaket -appID com.internal.kangpaket
```

### E. `build.sh` — Build Linux (dari WSL2 jika perlu)

```bash
#!/bin/bash
go build -ldflags="-s -w" -o dist/KangPaket .
echo "[OK] dist/KangPaket"
```

### F. Cross-compile dari Windows → Linux (opsional)

```bat
set GOOS=linux
set GOARCH=amd64
go build -ldflags="-s -w" -o dist\KangPaket-linux .
```

### G. Ringkasan

| Kegiatan | Command |
|---|---|
| Run development | `go run main.go` |
| Build `.exe` Windows | `build.bat` atau `go build -ldflags="-H windowsgui -s -w" -o dist\KangPaket.exe .` |
| Build dengan icon | `fyne package -os windows -icon assets\KangPaket-ico.png` |
| Build Linux (dari WSL2) | `go build -ldflags="-s -w" -o dist/KangPaket .` |
| Cross-compile ke Linux | `GOOS=linux go build ...` dari Windows |

---

## 9. Sprint Plan

> Semua fitur merujuk ke spec versi Python v1.0.1 — fungsi identik, hanya implementasi diganti Go + Fyne.

### Sprint 1 — Foundation & Core Engine
**Goal:** App bisa kirim request dan tampilkan response.

- [ ] Setup `go.mod`, struktur direktori, `main.go`
- [ ] Implement semua structs di `internal/model/`
- [ ] Implement `httpclient.go` (semua method, auth, body, error handling)
- [ ] Implement `settings.go` dengan defaults
- [ ] Main window layout (3-panel dengan Fyne container)
- [ ] URL bar + method select + SEND button
- [ ] Response panel: Body (plain text) + status code
- [ ] **Test:** `go run main.go` → kirim GET ke httpbin.org/get, response tampil

### Sprint 2 — Request Builder Lengkap
**Goal:** Tab Params, Headers, Body, Auth fungsional.

- [ ] Implement `KeyValueEditor` widget custom
- [ ] Tab Params → append ke URL query string
- [ ] Tab Headers → merge + preset buttons (Content-Type, Accept, Authorization)
- [ ] Tab Body → semua mode + Format JSON button
- [ ] Tab Auth → bearer, basic, api-key
- [ ] Tab Settings per-request override

### Sprint 3 — Response Panel & JSON Viewer
**Goal:** Response syntax-highlighted, tab lengkap.

- [ ] Implement `JsonViewer` widget dengan `widget.RichText`
- [ ] Auto-detect JSON response → JsonViewer; lainnya → plain text
- [ ] Toggle Pretty/Raw
- [ ] Tab Headers (read-only table + Copy All)
- [ ] Tab Cookies (parse Set-Cookie)
- [ ] Tab Info
- [ ] Status bar response (status code berwarna, elapsed, size)
- [ ] Truncation warning

### Sprint 4 — Profile Manager & Sidebar
**Goal:** Simpan, muat, kelola profil.

- [ ] Implement `profilemanager.go` (CRUD, duplicate, delete collection)
- [ ] Sidebar dengan grouping collection (`widget.Tree` atau custom list)
- [ ] Search/filter real-time
- [ ] Klik profil → load ke request panel
- [ ] Context menu profil: Open, Rename, Duplicate, Move to Collection, Delete
- [ ] Tombol ▶ dan × pada collection header
- [ ] Save Profile dialog, dirty flag ("Save •")
- [ ] Tombol Delete di URL bar

### Sprint 5 — Export/Import & Settings Dialog
**Goal:** Portabilitas profil dan konfigurasi global.

- [ ] Export/import profil JSON (handle ID & nama konflik)
- [ ] `settingsdialog.go` lengkap
- [ ] Apply settings ke httpclient (timeout, ssl, proxy, redirect)
- [ ] Theme switching via `fyne.Settings`
- [ ] Font size → update `fyne.Theme` custom

### Sprint 6 — Polish, Menu & Utilities
**Goal:** App siap pakai untuk tim internal.

- [ ] Menu bar lengkap (File/Tools/Help) dengan keyboard shortcuts
- [ ] "Copy as cURL" (builder dari `RequestProfile`)
- [ ] Status bar bawah (last request info)
- [ ] Error dialog dengan contextual tips
- [ ] About dialog (versi, Go version, platform)
- [ ] Window icon via `fyne bundle` atau `app.SetIcon`
- [ ] `build.bat` + `build.sh`

### Sprint 7 — Collection Runner
**Goal:** Runner end-to-end dengan goroutines.

- [ ] Implement `runner.go` (sequential + parallel dengan goroutines + WaitGroup)
- [ ] 7 jenis assertions
- [ ] Variable substitution via CSV (`{{ColumnName}}`)
- [ ] Implement `runnerresultrow.go` (collapsed + expanded)
- [ ] Implement `runnerwindow.go` (config, progress, live results, export)
- [ ] Integrasi ke menu Tools + sidebar ▶ button
- [ ] Export hasil ke JSON dan CSV
- [ ] **Test:** Run 5+ profil, verifikasi goroutines tidak race condition (`go test -race`)

### Sprint 8 — Postman Collection Importer
**Goal:** Import `.postman_collection.json` v2.0 & v2.1.

- [ ] Implement `postmanimporter.go` (parser rekursif, semua mapping field)
- [ ] Implement `postmandialog.go` (preview checklist, warnings, target collection)
- [ ] Integrasi ke menu File → Import from Postman
- [ ] **Test:** Import collection publik (Petstore/JSONPlaceholder), verifikasi semua field ter-map benar

---

## 10. Coding Standards & Conventions

### Umum
- Go 1.22+ dengan idiomatic Go style
- Semua exported function dan type harus ada doc comment
- Error handling eksplisit — tidak ada `_` untuk error di code path utama
- Gunakan `errors.New` atau `fmt.Errorf` dengan context yang jelas
- Konstanta UI string di `internal/config/config.go`
- Semua operasi file harus handle error, jangan panic

### Fyne UI
- Gunakan `fyne.Theme` custom untuk warna konsisten
- Warna method HTTP (via `color.RGBA`):
  - GET → `#61affe`
  - POST → `#49cc90`
  - PUT → `#fca130`
  - PATCH → `#50e3c2`
  - DELETE → `#f93e3e`
  - HEAD → `#9012fe`
  - OPTIONS → `#0d5aa7`
- Warna status code:
  - 2xx → `#49cc90`
  - 3xx → `#fca130`
  - 4xx/5xx → `#f93e3e`
- Font monospace untuk URL entry, body textarea, response viewer:
  gunakan `fyne.TextStyle{Monospace: true}`
- Dialog menggunakan `dialog.ShowCustom` agar modal

### HTTP Client
- Default timeout: 30 detik (`30 * time.Second`)
- Timeout 0 → `http.Client.Timeout = 0` (no timeout)
- Selalu set `User-Agent: KangPaket/1.0-go` di setiap request
- Jangan cache response

### File & Data
- UUID v4: `uuid.New().String()` dari `github.com/google/uuid`
- ISO 8601: `time.Now().UTC().Format(time.RFC3339)`
- JSON dengan `json.MarshalIndent(v, "", "  ")`
- Direktori `data/profiles/` dibuat otomatis: `os.MkdirAll`

### Concurrency
- Gunakan goroutines dan channels, bukan thread pool manual
- Semua akses ke shared state di runner harus lewat `sync.Mutex`
- Gunakan `sync/atomic` untuk stop flag di runner
- Jalankan `go test -race ./...` sebelum setiap release

---

## 11. Error Handling Priorities

| Kondisi | Behavior |
|---|---|
| URL kosong saat Send | Tampilkan pesan inline di URL entry, jangan kirim |
| URL invalid | `dialog.ShowError` sebelum send |
| Connection timeout | Tampilkan di tab Info + status "TIMEOUT" |
| Connection refused | Tampilkan error detail di response panel |
| SSL error | Tampilkan error + saran nonaktifkan Verify SSL |
| Response > max size | Truncate + warning banner |
| Profile file corrupt | Skip + log, lanjutkan load profil lain |
| Import JSON invalid | `dialog.ShowError` dengan detail |
| Disk full saat save | `dialog.ShowError`, jangan crash |
| Runner: 0 profil dipilih | Disable tombol RUN + hint label |
| Runner: goroutine panic | Recover + tandai item sebagai "error" |
| Runner: stop ditrigger | Request aktif selesai, sisanya "skipped" |
| Runner: export gagal | `dialog.ShowError`, hasil tetap tampil |
| Postman: bukan JSON valid | `dialog.ShowError` |
| Postman: bukan Postman Collection | `dialog.ShowError` format tidak dikenali |
| Postman: collection kosong | `dialog.ShowError` |
| Postman: file > 10MB | `dialog.ShowConfirm` warning sebelum parse |

---

## 12. Out of Scope (V1)

- WebSocket / GraphQL / gRPC support
- Global environment variables (di luar konteks CSV runner)
- Request chaining dengan data passing antar request
- Team sync / cloud storage
- History log request otomatis
- Pre-request / post-request scripts
- Mock server
- Runner: scheduling / cron otomatis
- Postman import: OpenAPI / Swagger / Insomnia
- Postman import: OAuth2 / AWS Signature auth conversion

> **Catatan:** Variable substitution `{{ColumnName}}` sudah diimplementasikan via CSV Data File di Runner.

---

## Notes untuk Claude Code

1. **Mulai dari Sprint 1** — jangan skip sprint. Verifikasi `go run main.go` berjalan sebelum lanjut.
2. **Fyne widget custom** — untuk `KeyValueEditor` dan `JsonViewer`, extend `widget.BaseWidget` dan implement `CreateRenderer()`.
3. **Fyne thread safety** — update UI dari goroutine background boleh langsung (Fyne sudah thread-safe), tidak perlu channel khusus. Tapi untuk operasi berat, tetap gunakan goroutine agar UI tidak freeze.
4. **Jangan import library di luar `go.mod`** tanpa konfirmasi. Jalankan `go mod tidy` setelah tambah dependency.
5. **Test race condition:** `go test -race ./...` wajib dijalankan sebelum Sprint 7 dianggap selesai.
6. **Fyne reference:** https://docs.fyne.io/
7. **Fyne widget custom reference:** https://docs.fyne.io/extend/custom-widget
8. **Postman Collection v2.1 schema:** https://schema.postman.com/collection/json/v2.1.0/draft-07/collection.json
9. **Build target Windows:** gunakan `build.bat`, flag `-H windowsgui` wajib ada agar tidak muncul console window.
10. **Icon:** embed icon via `fyne bundle assets/KangPaket-ico.png > internal/ui/bundled.go` lalu gunakan `resourceKangPaketIcoPng` di `main.go`.
