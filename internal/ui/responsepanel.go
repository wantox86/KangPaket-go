package ui

import (
	"fmt"
	"sort"
	"strings"

	"kangpaket/internal/model"
	uiwidget "kangpaket/internal/ui/widget"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// ResponsePanel adalah panel bawah yang menampilkan hasil HTTP response.
type ResponsePanel struct {
	window   fyne.Window
	maxBytes int

	// Status bar
	statusRichText *widget.RichText
	metaLabel      *widget.Label
	copyBodyBtn    *widget.Button

	// Tabs
	tabs *container.AppTabs

	// Tab: Body
	bodyStack  *fyne.Container
	jsonViewer *uiwidget.JsonViewer
	bodyEntry  *widget.Entry
	toggleBtn  *widget.Button
	truncWarn  *widget.Label
	prettyMode bool
	isJSON     bool

	// Tab: Headers
	headerData   [][2]string
	headersTable *widget.Table

	// Tab: Cookies
	cookieData   [][5]string
	cookiesTable *widget.Table

	// Tab: Info
	infoTimestamp *widget.Label
	infoStatus    *widget.Label
	infoElapsed   *widget.Label
	infoSize      *widget.Label
	infoError     *widget.Label

	currentResult  *model.ResponseResult
	outerContainer fyne.CanvasObject
}

// NewResponsePanel membuat ResponsePanel baru.
// window digunakan untuk clipboard. maxMB adalah batas ukuran response yang ditampilkan.
func NewResponsePanel(window fyne.Window, maxMB int) *ResponsePanel {
	rp := &ResponsePanel{
		window:     window,
		maxBytes:   maxMB * 1024 * 1024,
		prettyMode: true,
	}
	rp.build()
	return rp
}

func (rp *ResponsePanel) build() {
	// --- Status bar ---
	rp.statusRichText = widget.NewRichTextWithText("Ready")

	rp.metaLabel = widget.NewLabel("")

	rp.copyBodyBtn = widget.NewButton("Copy Body", func() {
		if rp.currentResult != nil {
			rp.window.Clipboard().SetContent(rp.currentResult.Body)
		}
	})
	rp.copyBodyBtn.Disable()

	statusBar := container.NewBorder(nil, nil,
		rp.statusRichText,
		container.NewHBox(rp.metaLabel, rp.copyBodyBtn),
		nil,
	)

	// --- Tabs ---
	rp.tabs = container.NewAppTabs(
		container.NewTabItem("Body", rp.buildBodyTab()),
		container.NewTabItem("Headers", rp.buildHeadersTab()),
		container.NewTabItem("Cookies", rp.buildCookiesTab()),
		container.NewTabItem("Info", rp.buildInfoTab()),
	)
	rp.tabs.SetTabLocation(container.TabLocationTop)

	rp.outerContainer = container.NewBorder(statusBar, nil, nil, nil, rp.tabs)
}

// --- Tab: Body ---

func (rp *ResponsePanel) buildBodyTab() fyne.CanvasObject {
	rp.truncWarn = widget.NewLabel("")
	rp.truncWarn.Hide()

	rp.toggleBtn = widget.NewButton("Raw", func() {
		rp.prettyMode = !rp.prettyMode
		rp.refreshBodyView()
	})
	rp.toggleBtn.Disable()

	topBar := container.NewBorder(nil, nil, rp.truncWarn, rp.toggleBtn, nil)

	rp.jsonViewer = uiwidget.NewJsonViewer(rp.maxBytes / (1024 * 1024))

	rp.bodyEntry = widget.NewMultiLineEntry()
	rp.bodyEntry.TextStyle = fyne.TextStyle{Monospace: true}
	rp.bodyEntry.Wrapping = fyne.TextWrapOff
	rp.bodyEntry.SetPlaceHolder("Response akan tampil di sini...")

	rp.bodyStack = container.NewStack()

	return container.NewBorder(topBar, nil, nil, nil, rp.bodyStack)
}

func (rp *ResponsePanel) refreshBodyView() {
	if rp.currentResult == nil {
		return
	}
	if rp.isJSON && rp.prettyMode {
		rp.jsonViewer.SetContent(rp.currentResult.Body)
		rp.bodyStack.Objects = []fyne.CanvasObject{rp.jsonViewer}
		rp.toggleBtn.SetText("Raw")
	} else {
		rp.bodyEntry.SetText(rp.currentResult.Body)
		rp.bodyStack.Objects = []fyne.CanvasObject{rp.bodyEntry}
		if rp.isJSON {
			rp.toggleBtn.SetText("Pretty")
		} else {
			rp.toggleBtn.SetText("Pretty")
			rp.toggleBtn.Disable()
		}
	}
	rp.bodyStack.Refresh()
}

// --- Tab: Headers ---

func (rp *ResponsePanel) buildHeadersTab() fyne.CanvasObject {
	rp.headersTable = widget.NewTable(
		func() (int, int) { return len(rp.headerData) + 1, 2 },
		func() fyne.CanvasObject {
			l := widget.NewLabel("")
			l.Truncation = fyne.TextTruncateEllipsis
			return l
		},
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			l := obj.(*widget.Label)
			switch {
			case id.Row == 0:
				if id.Col == 0 {
					l.SetText("Name")
				} else {
					l.SetText("Value")
				}
				l.TextStyle = fyne.TextStyle{Bold: true}
			case id.Row-1 < len(rp.headerData):
				l.SetText(rp.headerData[id.Row-1][id.Col])
				l.TextStyle = fyne.TextStyle{}
			}
		},
	)
	rp.headersTable.SetColumnWidth(0, 220)
	rp.headersTable.SetColumnWidth(1, 500)

	copyAllBtn := widget.NewButton("Copy All", func() {
		var sb strings.Builder
		for _, row := range rp.headerData {
			fmt.Fprintf(&sb, "%s: %s\n", row[0], row[1])
		}
		rp.window.Clipboard().SetContent(sb.String())
	})

	return container.NewBorder(nil, nil, nil, copyAllBtn, rp.headersTable)
}

func (rp *ResponsePanel) updateHeaders(headers map[string]string) {
	rp.headerData = make([][2]string, 0, len(headers))
	for k, v := range headers {
		rp.headerData = append(rp.headerData, [2]string{k, v})
	}
	sort.Slice(rp.headerData, func(i, j int) bool {
		return rp.headerData[i][0] < rp.headerData[j][0]
	})
	rp.headersTable.Refresh()
}

// --- Tab: Cookies ---

func (rp *ResponsePanel) buildCookiesTab() fyne.CanvasObject {
	cols := []string{"Name", "Value", "Domain", "Path", "Expires"}
	rp.cookiesTable = widget.NewTable(
		func() (int, int) { return len(rp.cookieData) + 1, len(cols) },
		func() fyne.CanvasObject {
			l := widget.NewLabel("")
			l.Truncation = fyne.TextTruncateEllipsis
			return l
		},
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			l := obj.(*widget.Label)
			switch {
			case id.Row == 0:
				l.SetText(cols[id.Col])
				l.TextStyle = fyne.TextStyle{Bold: true}
			case id.Row-1 < len(rp.cookieData):
				l.SetText(rp.cookieData[id.Row-1][id.Col])
				l.TextStyle = fyne.TextStyle{}
			}
		},
	)
	rp.cookiesTable.SetColumnWidth(0, 120)
	rp.cookiesTable.SetColumnWidth(1, 150)
	rp.cookiesTable.SetColumnWidth(2, 150)
	rp.cookiesTable.SetColumnWidth(3, 100)
	rp.cookiesTable.SetColumnWidth(4, 200)

	return rp.cookiesTable
}

func (rp *ResponsePanel) updateCookies(headers map[string]string) {
	rp.cookieData = nil
	for k, v := range headers {
		if !strings.EqualFold(k, "set-cookie") {
			continue
		}
		// Tiap Set-Cookie dipisahkan \n (lihat httpclient.go)
		for _, line := range strings.Split(v, "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			rp.cookieData = append(rp.cookieData, parseSetCookie(line))
		}
	}
	rp.cookiesTable.Refresh()
}

// parseSetCookie mem-parse satu nilai Set-Cookie header.
// Format: name=value; Domain=x; Path=/; Expires=date
func parseSetCookie(s string) [5]string {
	var info [5]string
	parts := strings.Split(s, ";")
	for i, part := range parts {
		part = strings.TrimSpace(part)
		if i == 0 {
			idx := strings.IndexByte(part, '=')
			if idx >= 0 {
				info[0] = part[:idx]
				info[1] = part[idx+1:]
			} else {
				info[0] = part
			}
			continue
		}
		lower := strings.ToLower(part)
		switch {
		case strings.HasPrefix(lower, "domain="):
			info[2] = part[len("domain="):]
		case strings.HasPrefix(lower, "path="):
			info[3] = part[len("path="):]
		case strings.HasPrefix(lower, "expires="):
			info[4] = part[len("expires="):]
		}
	}
	return info
}

// --- Tab: Info ---

func (rp *ResponsePanel) buildInfoTab() fyne.CanvasObject {
	rp.infoTimestamp = widget.NewLabel("-")
	rp.infoStatus = widget.NewLabel("-")
	rp.infoElapsed = widget.NewLabel("-")
	rp.infoSize = widget.NewLabel("-")
	rp.infoError = widget.NewLabel("-")
	rp.infoError.Wrapping = fyne.TextWrapWord

	form := widget.NewForm(
		widget.NewFormItem("Timestamp", rp.infoTimestamp),
		widget.NewFormItem("Status", rp.infoStatus),
		widget.NewFormItem("Elapsed", rp.infoElapsed),
		widget.NewFormItem("Size", rp.infoSize),
		widget.NewFormItem("Error", rp.infoError),
	)
	return container.NewVScroll(form)
}

func (rp *ResponsePanel) updateInfo(result *model.ResponseResult) {
	rp.infoTimestamp.SetText(result.Timestamp)
	rp.infoStatus.SetText(result.StatusText)
	rp.infoElapsed.SetText(fmt.Sprintf("%.0f ms", result.ElapsedMS))
	rp.infoSize.SetText(formatBytes(result.SizeBytes))
	if result.Error != "" {
		tip := contextualTip(result.Error)
		if tip != "" {
			rp.infoError.SetText(result.Error + "\n\n" + tip)
		} else {
			rp.infoError.SetText(result.Error)
		}
	} else {
		rp.infoError.SetText("-")
	}
}

// contextualTip mengembalikan saran berdasarkan pesan error.
func contextualTip(errMsg string) string {
	lower := strings.ToLower(errMsg)
	switch {
	case strings.Contains(lower, "certificate") ||
		strings.Contains(lower, "x509") ||
		strings.Contains(lower, "tls handshake"):
		return "Saran: Nonaktifkan 'Verify SSL Certificate' di tab Settings per-request atau Settings global."
	case strings.Contains(lower, "connection refused"):
		return "Saran: Pastikan server sedang berjalan dan alamat URL sudah benar."
	case strings.Contains(lower, "timeout") || strings.Contains(lower, "deadline exceeded"):
		return "Saran: Tambah nilai timeout di tab Settings per-request atau Settings global."
	case strings.Contains(lower, "no such host") ||
		strings.Contains(lower, "lookup") ||
		strings.Contains(lower, "dns"):
		return "Saran: Periksa URL dan koneksi internet Anda."
	case strings.Contains(lower, "connection reset") ||
		strings.Contains(lower, "broken pipe") ||
		strings.Contains(lower, "eof"):
		return "Saran: Koneksi terputus di tengah jalan. Coba kirim ulang atau periksa server."
	default:
		return ""
	}
}

// --- Public API ---

// SetLoading menampilkan state loading.
func (rp *ResponsePanel) SetLoading(loading bool) {
	if loading {
		rp.setStatusText("Mengirim...", "")
		rp.metaLabel.SetText("")
		rp.bodyStack.Objects = nil
		rp.bodyStack.Refresh()
		rp.copyBodyBtn.Disable()
		rp.toggleBtn.Disable()
	}
}

// SetResult mengisi panel dengan ResponseResult.
func (rp *ResponsePanel) SetResult(result *model.ResponseResult) {
	rp.currentResult = result

	// --- Status bar ---
	if result.Error != "" {
		rp.setStatusText("Error", theme.ColorNameError)
		rp.metaLabel.SetText(result.Error)
	} else {
		rp.setStatusText(result.StatusText, colorNameForStatus(result.StatusCode))
		rp.metaLabel.SetText(fmt.Sprintf("%.0f ms  |  %s",
			result.ElapsedMS, formatBytes(result.SizeBytes)))
	}

	// --- Body ---
	rp.isJSON = detectJSON(result)
	rp.prettyMode = true
	rp.toggleBtn.Enable()
	if !rp.isJSON {
		rp.toggleBtn.Disable()
	}
	rp.refreshBodyView()

	// Truncation warning
	if len(result.Body) > rp.maxBytes {
		rp.truncWarn.SetText(fmt.Sprintf("⚠ Dipotong — melebihi batas ukuran"))
		rp.truncWarn.Show()
	} else {
		rp.truncWarn.Hide()
	}

	// --- Headers, Cookies, Info ---
	rp.updateHeaders(result.Headers)
	rp.updateCookies(result.Headers)
	rp.updateInfo(result)

	rp.copyBodyBtn.Enable()
	rp.tabs.SelectIndex(0) // kembali ke tab Body
}

// Clear mereset panel ke state kosong.
func (rp *ResponsePanel) Clear() {
	rp.currentResult = nil
	rp.setStatusText("Ready", "")
	rp.metaLabel.SetText("")
	rp.bodyStack.Objects = nil
	rp.bodyStack.Refresh()
	rp.headerData = nil
	rp.headersTable.Refresh()
	rp.cookieData = nil
	rp.cookiesTable.Refresh()
	rp.infoTimestamp.SetText("-")
	rp.infoStatus.SetText("-")
	rp.infoElapsed.SetText("-")
	rp.infoSize.SetText("-")
	rp.infoError.SetText("-")
	rp.truncWarn.Hide()
	rp.copyBodyBtn.Disable()
	rp.toggleBtn.Disable()
}

// Canvas mengembalikan widget Fyne untuk ditampilkan di layout.
func (rp *ResponsePanel) Canvas() fyne.CanvasObject {
	return rp.outerContainer
}

// --- Helpers ---

func (rp *ResponsePanel) setStatusText(text string, colorName fyne.ThemeColorName) {
	rp.statusRichText.Segments = []widget.RichTextSegment{
		&widget.TextSegment{
			Text: text,
			Style: widget.RichTextStyle{
				Inline:    true,
				ColorName: colorName,
				TextStyle: fyne.TextStyle{Bold: true},
			},
		},
	}
	rp.statusRichText.Refresh()
}

func colorNameForStatus(code int) fyne.ThemeColorName {
	switch {
	case code >= 200 && code < 300:
		return theme.ColorNameSuccess
	case code >= 300 && code < 400:
		return theme.ColorNameWarning
	default:
		return theme.ColorNameError
	}
}

// detectJSON menentukan apakah response body adalah JSON.
func detectJSON(result *model.ResponseResult) bool {
	if result.Error != "" {
		return false
	}
	ct := result.Headers["Content-Type"]
	if strings.Contains(ct, "application/json") {
		return true
	}
	body := strings.TrimSpace(result.Body)
	return len(body) > 0 && (body[0] == '{' || body[0] == '[')
}

func formatBytes(n int) string {
	switch {
	case n >= 1024*1024:
		return fmt.Sprintf("%.2f MB", float64(n)/(1024*1024))
	case n >= 1024:
		return fmt.Sprintf("%.1f KB", float64(n)/1024)
	default:
		return fmt.Sprintf("%d B", n)
	}
}
