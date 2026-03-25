package widget

import (
	"fmt"
	"strings"

	"kangpaket/internal/model"

	fynewidget "fyne.io/fyne/v2/widget"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
)

// RunnerResultRow adalah widget satu baris hasil runner dengan dua state: collapsed dan expanded.
type RunnerResultRow struct {
	item     *model.RunItemResult
	expanded bool
	onOpen   func(*model.RunItemResult)

	// UI objects
	outer         *fyne.Container
	detailSection *fyne.Container
	toggleBtn     *fynewidget.Button
	headerRow     *fyne.Container
}

// NewRunnerResultRow membuat RunnerResultRow baru.
// onOpen dipanggil saat tombol "Buka di Main Window" diklik.
func NewRunnerResultRow(item *model.RunItemResult, onOpen func(*model.RunItemResult)) *RunnerResultRow {
	r := &RunnerResultRow{
		item:   item,
		onOpen: onOpen,
	}
	r.build()
	return r
}

func (r *RunnerResultRow) build() {
	// --- Status icon ---
	statusIcon := fynewidget.NewLabel(statusEmoji(r.item.Status))
	statusIcon.TextStyle = fyne.TextStyle{Bold: true}

	// --- Summary label (center — gets all available width) ---
	var summaryText string
	if r.item.Error != "" {
		summaryText = fmt.Sprintf("#%d  %s  ERROR: %s",
			r.item.Iteration, r.item.ProfileName, r.item.Error)
	} else {
		summaryText = fmt.Sprintf("#%d  %s  %d  %.0fms  %s",
			r.item.Iteration,
			r.item.ProfileName,
			r.item.StatusCode,
			r.item.ElapsedMS,
			formatBytes(r.item.SizeBytes),
		)
	}
	// Append first failed assertion hint
	for _, ar := range r.item.AssertionResults {
		if !ar.Passed {
			summaryText += "  ⚠ " + ar.Name
			break
		}
	}
	summaryLabel := fynewidget.NewLabel(summaryText)
	summaryLabel.TextStyle = fyne.TextStyle{Monospace: true}
	summaryLabel.Truncation = fyne.TextTruncateEllipsis

	// --- Toggle button ---
	r.toggleBtn = fynewidget.NewButton("▼", func() {
		r.expanded = !r.expanded
		r.refresh()
	})

	r.headerRow = container.NewBorder(nil, nil,
		statusIcon,      // left: status emoji only
		r.toggleBtn,     // right: toggle button only
		summaryLabel,    // center: fills all remaining width
	)

	// --- Detail section ---
	r.detailSection = container.NewVBox()
	r.buildDetail()

	r.outer = container.NewVBox(r.headerRow)
}

func (r *RunnerResultRow) buildDetail() {
	r.detailSection.Objects = nil

	// --- Error message ---
	if r.item.Error != "" {
		errLabel := fynewidget.NewLabel("Error: " + r.item.Error)
		errLabel.Wrapping = fyne.TextWrapWord
		r.detailSection.Add(errLabel)
	}

	// --- Assertions table ---
	if len(r.item.AssertionResults) > 0 {
		r.detailSection.Add(fynewidget.NewLabel("Assertions:"))

		assertionData := r.item.AssertionResults
		assertTable := fynewidget.NewTable(
			func() (int, int) { return len(assertionData) + 1, 4 },
			func() fyne.CanvasObject {
				l := fynewidget.NewLabel("")
				l.Truncation = fyne.TextTruncateEllipsis
				return l
			},
			func(id fynewidget.TableCellID, obj fyne.CanvasObject) {
				l := obj.(*fynewidget.Label)
				if id.Row == 0 {
					l.TextStyle = fyne.TextStyle{Bold: true}
					switch id.Col {
					case 0:
						l.SetText("Assertion")
					case 1:
						l.SetText("Expected")
					case 2:
						l.SetText("Actual")
					case 3:
						l.SetText("Result")
					}
					return
				}
				ar := assertionData[id.Row-1]
				l.TextStyle = fyne.TextStyle{}
				switch id.Col {
				case 0:
					l.SetText(ar.Name)
				case 1:
					l.SetText(ar.Expected)
				case 2:
					l.SetText(ar.Actual)
				case 3:
					if ar.Passed {
						l.SetText("✅ PASS")
					} else {
						l.SetText("❌ FAIL")
					}
				}
			},
		)
		assertTable.SetColumnWidth(0, 180)
		assertTable.SetColumnWidth(1, 140)
		assertTable.SetColumnWidth(2, 140)
		assertTable.SetColumnWidth(3, 80)
		tableHeight := float32((len(assertionData)+1)*30 + 4)
		if tableHeight > 160 {
			tableHeight = 160
		}
		r.detailSection.Add(container.NewGridWrap(
			fyne.NewSize(600, tableHeight),
			assertTable,
		))
	}

	// --- Open in main window button ---
	if r.onOpen != nil {
		openBtn := fynewidget.NewButton("Buka di Main Window", func() {
			r.onOpen(r.item)
		})
		r.detailSection.Add(openBtn)
	}

	r.detailSection.Add(fynewidget.NewSeparator())
}

func (r *RunnerResultRow) refresh() {
	if r.expanded {
		r.toggleBtn.SetText("▲")
		r.outer.Objects = []fyne.CanvasObject{r.headerRow, r.detailSection}
	} else {
		r.toggleBtn.SetText("▼")
		r.outer.Objects = []fyne.CanvasObject{r.headerRow}
	}
	r.outer.Refresh()
}

// Canvas mengembalikan canvas object untuk dimasukkan ke layout.
func (r *RunnerResultRow) Canvas() fyne.CanvasObject {
	return r.outer
}

// statusEmoji mengembalikan emoji berdasarkan status item.
func statusEmoji(status string) string {
	switch status {
	case "success":
		return "✅"
	case "failed":
		return "❌"
	case "error":
		return "⚠️"
	case "skipped":
		return "⏭️"
	default:
		return "•"
	}
}

// StatusColorName mengembalikan theme color name berdasarkan status.
func StatusColorName(status string) fyne.ThemeColorName {
	switch status {
	case "success":
		return theme.ColorNameSuccess
	case "failed", "error":
		return theme.ColorNameError
	default:
		return theme.ColorNameForeground
	}
}

// formatBytes memformat ukuran byte untuk tampilan compact.
func formatBytes(n int) string {
	switch {
	case n >= 1024*1024:
		return fmt.Sprintf("%.1fMB", float64(n)/(1024*1024))
	case n >= 1024:
		return fmt.Sprintf("%.0fKB", float64(n)/1024)
	default:
		return fmt.Sprintf("%dB", n)
	}
}

// iteration label helper
func iterLabel(iter int) string {
	return fmt.Sprintf("#%d", iter)
}

// FormatSummary mengembalikan teks ringkasan satu item untuk status bar atau log.
func FormatSummary(item *model.RunItemResult) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("[%s] %s iter%d",
		strings.ToUpper(item.Status), item.ProfileName, item.Iteration))
	if item.StatusCode > 0 {
		sb.WriteString(fmt.Sprintf(" → %d  %.0fms", item.StatusCode, item.ElapsedMS))
	}
	if item.Error != "" {
		sb.WriteString(" ERROR: " + item.Error)
	}
	return sb.String()
}

// Pastikan iterLabel digunakan untuk menghindari "declared but not used".
var _ = iterLabel
