package ui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"kangpaket/internal/core"
	"kangpaket/internal/model"
	uiwidget "kangpaket/internal/ui/widget"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"
)

// RunnerWindow adalah window terpisah untuk Collection Runner.
type RunnerWindow struct {
	app        fyne.App
	window     fyne.Window
	profileMgr *core.ProfileManager
	engine     *core.RunnerEngine
	settings   *core.Settings

	// Callback ke main window: load profil saat "Buka di Main Window"
	onLoadProfile func(*model.RequestProfile)

	// Config UI
	nameEntry       *widget.Entry
	collectionSel   *widget.Select
	csvPathLabel    *widget.Label
	checkVBox       *fyne.Container
	requestChecks   []*widget.Check
	requestProfiles []*model.RequestProfile
	iterEntry       *widget.Entry
	delayEntry      *widget.Entry
	modeRadio       *widget.RadioGroup
	stopOnFailCheck *widget.Check

	// Tombol aksi
	runBtn    *widget.Button
	stopBtn   *widget.Button
	exportBtn *widget.Button

	// Progress UI
	progressBar   *widget.ProgressBar
	progressLabel *widget.Label
	summaryLabel  *widget.Label
	elapsedLabel  *widget.Label

	// Results
	resultsVBox   *fyne.Container
	currentResult *model.RunnerResult
	running       bool

	// Runtime state
	csvData      []map[string]string
	elapsedStart time.Time
	elapsedStop  chan struct{}
}

// NewRunnerWindow membuat RunnerWindow baru.
func NewRunnerWindow(
	a fyne.App,
	pm *core.ProfileManager,
	client *core.HttpClient,
	settings *core.Settings,
	onLoadProfile func(*model.RequestProfile),
) *RunnerWindow {
	rw := &RunnerWindow{
		app:           a,
		profileMgr:    pm,
		engine:        core.NewRunnerEngine(client, settings),
		settings:      settings,
		onLoadProfile: onLoadProfile,
		elapsedStop:   make(chan struct{}, 1),
	}
	rw.window = a.NewWindow("Collection Runner")
	rw.window.Resize(fyne.NewSize(820, 760))
	rw.build()
	return rw
}

// sectionLabel membuat label tebal untuk judul section.
func sectionLabel(text string) *widget.Label {
	l := widget.NewLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	return l
}

// fieldLabel membuat label biasa untuk nama field.
func fieldLabel(text string) *widget.Label {
	return widget.NewLabel(text)
}

func (rw *RunnerWindow) build() {
	// ============================================================
	// SECTION 1 — KONFIGURASI
	// ============================================================

	// Nama Run
	rw.nameEntry = widget.NewEntry()
	rw.nameEntry.SetText("Run " + time.Now().Format("2006-01-02 15:04"))

	// Collection
	cols := rw.profileMgr.GetCollections()
	rw.collectionSel = widget.NewSelect(cols, func(col string) {
		rw.loadCollectionProfiles(col)
	})
	refreshBtn := widget.NewButton("↺", func() {
		newCols := rw.profileMgr.GetCollections()
		rw.collectionSel.Options = newCols
		rw.collectionSel.Refresh()
	})

	// CSV Data File
	rw.csvPathLabel = widget.NewLabel("(belum dipilih)")
	rw.csvPathLabel.Truncation = fyne.TextTruncateEllipsis
	browseCSVBtn := widget.NewButton("Browse...", rw.onBrowseCSV)
	clearCSVBtn := widget.NewButton("Clear", func() {
		rw.csvData = nil
		rw.csvPathLabel.SetText("(belum dipilih)")
		rw.iterEntry.Enable()
		rw.iterEntry.SetText("1")
	})

	// Request checklist
	rw.checkVBox = container.NewVBox(
		widget.NewLabel("← Pilih collection terlebih dahulu."),
	)
	checkScroll := container.NewVScroll(rw.checkVBox)
	checkScroll.SetMinSize(fyne.NewSize(0, 90))

	selectAllBtn := widget.NewButton("Pilih Semua", func() {
		for _, ch := range rw.requestChecks {
			ch.SetChecked(true)
		}
	})
	selectNoneBtn := widget.NewButton("Batal Semua", func() {
		for _, ch := range rw.requestChecks {
			ch.SetChecked(false)
		}
	})
	checkSection := container.NewBorder(nil,
		container.NewHBox(selectAllBtn, selectNoneBtn),
		nil, nil,
		checkScroll,
	)

	// Iterations + Delay (satu baris)
	rw.iterEntry = widget.NewEntry()
	rw.iterEntry.SetText("1")
	rw.iterEntry.SetPlaceHolder("1")

	rw.delayEntry = widget.NewEntry()
	rw.delayEntry.SetText("100")
	rw.delayEntry.SetPlaceHolder("ms")

	iterDelayRow := container.NewGridWithColumns(4,
		fieldLabel("Iterasi:"), rw.iterEntry,
		fieldLabel("Delay (ms):"), rw.delayEntry,
	)

	// Mode + Stop on failure — satu baris
	rw.modeRadio = widget.NewRadioGroup([]string{"Sequential", "Parallel"}, nil)
	rw.modeRadio.SetSelected("Sequential")
	rw.modeRadio.Horizontal = true
	rw.stopOnFailCheck = widget.NewCheck("Stop on failure", nil)
	modeRow := container.NewHBox(fieldLabel("Mode:"), rw.modeRadio, rw.stopOnFailCheck)

	// Tombol aksi
	rw.runBtn = widget.NewButton("▶  RUN", rw.onRun)
	rw.stopBtn = widget.NewButton("■  STOP", rw.onStop)
	rw.stopBtn.Disable()
	rw.exportBtn = widget.NewButton("Export Hasil", rw.onExport)
	rw.exportBtn.Disable()
	actionRow := container.NewHBox(rw.runBtn, rw.stopBtn, rw.exportBtn)

	// Config section — compact, no outer scroll
	configSection := container.NewVBox(
		sectionLabel("KONFIGURASI RUNNER"),
		widget.NewSeparator(),
		container.NewBorder(nil, nil, fieldLabel("Nama Run:   "), nil, rw.nameEntry),
		container.NewBorder(nil, nil, fieldLabel("Collection:     "), refreshBtn, rw.collectionSel),
		container.NewBorder(nil, nil, fieldLabel("CSV File:        "),
			container.NewHBox(browseCSVBtn, clearCSVBtn), rw.csvPathLabel),
		fieldLabel("Requests:"),
		checkSection,
		iterDelayRow,
		modeRow,
		widget.NewSeparator(),
		actionRow,
	)

	// ============================================================
	// SECTION 2 — PROGRESS
	// ============================================================
	rw.progressBar = widget.NewProgressBar()
	rw.progressLabel = widget.NewLabel("0 / 0")
	rw.summaryLabel = widget.NewLabel("✅ 0  ❌ 0  ⚠️ 0  ⏭ 0")
	rw.elapsedLabel = widget.NewLabel("elapsed: 0s")

	progressSection := container.NewVBox(
		widget.NewSeparator(),
		sectionLabel("PROGRESS"),
		rw.progressBar,
		container.NewHBox(rw.progressLabel, rw.summaryLabel, rw.elapsedLabel),
	)

	// ============================================================
	// SECTION 3 — HASIL
	// ============================================================
	rw.resultsVBox = container.NewVBox()
	resultsScroll := container.NewVScroll(rw.resultsVBox)

	resultsSection := container.NewBorder(
		container.NewVBox(widget.NewSeparator(), sectionLabel("HASIL"), widget.NewSeparator()),
		nil, nil, nil,
		resultsScroll,
	)

	// ============================================================
	// LAYOUT UTAMA — top fixed, results fill remaining space
	// ============================================================
	topArea := container.NewVBox(configSection, progressSection)

	rw.window.SetContent(container.NewBorder(topArea, nil, nil, nil, resultsSection))

	// Auto-select collection pertama jika ada
	if len(cols) > 0 {
		rw.collectionSel.SetSelected(cols[0])
	}
}

// loadCollectionProfiles mengisi checklist dengan profil dari collection yang dipilih.
func (rw *RunnerWindow) loadCollectionProfiles(colName string) {
	profiles, _ := rw.profileMgr.LoadAll()
	rw.requestProfiles = nil
	rw.requestChecks = nil
	rw.checkVBox.Objects = nil

	for _, p := range profiles {
		if p.Collection != colName {
			continue
		}
		profile := p
		ch := widget.NewCheck(fmt.Sprintf("[%s] %s", p.Method, p.Name), nil)
		ch.SetChecked(true)
		rw.requestChecks = append(rw.requestChecks, ch)
		rw.requestProfiles = append(rw.requestProfiles, profile)
		rw.checkVBox.Add(ch)
	}
	if len(rw.requestProfiles) == 0 {
		rw.checkVBox.Add(widget.NewLabel("Tidak ada profil dalam collection ini."))
	}
	rw.checkVBox.Refresh()
}

// onBrowseCSV membuka file dialog untuk memilih CSV.
func (rw *RunnerWindow) onBrowseCSV() {
	fd := dialog.NewFileOpen(func(uc fyne.URIReadCloser, err error) {
		if err != nil {
			dialog.ShowError(err, rw.window)
			return
		}
		if uc == nil {
			return
		}
		path := uc.URI().Path()
		uc.Close()

		rows, err := core.ParseCSVFile(path)
		if err != nil {
			dialog.ShowError(err, rw.window)
			return
		}
		rw.csvData = rows
		rw.iterEntry.SetText(strconv.Itoa(len(rows)))
		rw.iterEntry.Disable()

		var cols []string
		if len(rows) > 0 {
			for k := range rows[0] {
				cols = append(cols, k)
			}
		}
		parts := strings.Split(path, "/")
		rw.csvPathLabel.SetText(fmt.Sprintf("%s (%d baris, kolom: %s)",
			parts[len(parts)-1], len(rows), strings.Join(cols, ", ")))
	}, rw.window)
	fd.SetFilter(storage.NewExtensionFileFilter([]string{".csv"}))
	fd.Show()
}

// onRun memulai eksekusi runner.
func (rw *RunnerWindow) onRun() {
	var selected []*model.RequestProfile
	for i, ch := range rw.requestChecks {
		if ch.Checked && i < len(rw.requestProfiles) {
			selected = append(selected, rw.requestProfiles[i])
		}
	}
	if len(selected) == 0 {
		dialog.ShowError(fmt.Errorf("pilih minimal satu request"), rw.window)
		return
	}

	iterCount, _ := strconv.Atoi(strings.TrimSpace(rw.iterEntry.Text))
	if iterCount < 1 {
		iterCount = 1
	}
	delayMS, _ := strconv.Atoi(strings.TrimSpace(rw.delayEntry.Text))
	if delayMS < 0 {
		delayMS = 0
	}

	runMode := "sequential"
	if rw.modeRadio.Selected == "Parallel" {
		runMode = "parallel"
	}

	profileIDs := make([]string, len(selected))
	for i, p := range selected {
		profileIDs[i] = p.ID
	}

	cfg := &model.RunnerConfig{
		Name:           rw.nameEntry.Text,
		ProfileIDs:     profileIDs,
		IterationCount: iterCount,
		DelayBetweenMS: delayMS,
		StopOnFailure:  rw.stopOnFailCheck.Checked,
		RunMode:        runMode,
		CreatedAt:      time.Now().UTC().Format(time.RFC3339),
	}

	// Reset UI state
	rw.resultsVBox.Objects = nil
	rw.resultsVBox.Refresh()
	rw.progressBar.SetValue(0)
	rw.progressLabel.SetText("0 / 0")
	rw.summaryLabel.SetText("✅ 0  ❌ 0  ⚠️ 0  ⏭ 0")
	rw.elapsedLabel.SetText("elapsed: 0s")
	rw.currentResult = nil
	rw.running = true

	rw.runBtn.Disable()
	rw.stopBtn.Enable()
	rw.exportBtn.Disable()

	// Elapsed ticker
	rw.elapsedStart = time.Now()
	rw.elapsedStop = make(chan struct{}, 1)
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				if !rw.running {
					return
				}
				elapsed := time.Since(rw.elapsedStart).Seconds()
				rw.elapsedLabel.SetText(fmt.Sprintf("elapsed: %.0fs", elapsed))
			case <-rw.elapsedStop:
				return
			}
		}
	}()

	passed, failed, errors, skipped := 0, 0, 0, 0

	total := len(selected) * iterCount
	if len(rw.csvData) > 0 {
		total = len(selected) * len(rw.csvData)
	}

	rw.engine.Run(cfg, selected, rw.csvData,
		func(ir *model.RunItemResult) {
			switch ir.Status {
			case "success":
				passed++
			case "failed":
				failed++
			case "error":
				errors++
			case "skipped":
				skipped++
			}

			row := uiwidget.NewRunnerResultRow(ir, func(item *model.RunItemResult) {
				if rw.onLoadProfile != nil {
					if profile, err := rw.profileMgr.Get(item.ProfileID); err == nil {
						rw.onLoadProfile(profile)
					}
				}
			})
			rw.resultsVBox.Add(row.Canvas())
			rw.resultsVBox.Refresh()

			p, f, e, s := passed, failed, errors, skipped
			rw.summaryLabel.SetText(fmt.Sprintf("✅ %d  ❌ %d  ⚠️ %d  ⏭ %d", p, f, e, s))
		},
		func(doneCt, tot int) {
			if tot > 0 {
				rw.progressBar.SetValue(float64(doneCt) / float64(tot))
				rw.progressLabel.SetText(fmt.Sprintf("%d / %d", doneCt, tot))
			}
		},
		func(result *model.RunnerResult) {
			rw.currentResult = result
			rw.running = false

			select {
			case rw.elapsedStop <- struct{}{}:
			default:
			}

			elapsed := time.Since(rw.elapsedStart).Seconds()
			rw.elapsedLabel.SetText(fmt.Sprintf("elapsed: %.1fs", elapsed))
			rw.progressBar.SetValue(1)
			rw.progressLabel.SetText(fmt.Sprintf("%d / %d", total, total))

			rw.runBtn.Enable()
			rw.stopBtn.Disable()
			rw.exportBtn.Enable()

			dialog.ShowInformation("Runner Selesai",
				fmt.Sprintf("Selesai %d request\n✅ %d sukses  ❌ %d gagal  ⚠️ %d error  ⏭ %d skip\nTotal: %.1fs",
					result.Total, result.Passed, result.Failed, result.Errors, result.Skipped,
					result.TotalElapsedMS/1000),
				rw.window)
		},
	)
}

// onStop menghentikan run yang sedang berjalan.
func (rw *RunnerWindow) onStop() {
	rw.engine.Stop()
	rw.stopBtn.Disable()
}

// onExport membuka pilihan export format (JSON atau CSV).
func (rw *RunnerWindow) onExport() {
	if rw.currentResult == nil {
		return
	}

	jsonBtn := widget.NewButton("Export JSON", func() {
		fd := dialog.NewFileSave(func(uc fyne.URIWriteCloser, err error) {
			if err != nil || uc == nil {
				if err != nil {
					dialog.ShowError(err, rw.window)
				}
				return
			}
			path := uc.URI().Path()
			uc.Close()
			if err := core.ExportResultJSON(rw.currentResult, path); err != nil {
				dialog.ShowError(err, rw.window)
				return
			}
			dialog.ShowInformation("Export", "Hasil diekspor ke JSON.", rw.window)
		}, rw.window)
		fd.SetFileName("runner_result.json")
		fd.SetFilter(storage.NewExtensionFileFilter([]string{".json"}))
		fd.Show()
	})

	csvBtn := widget.NewButton("Export CSV", func() {
		fd := dialog.NewFileSave(func(uc fyne.URIWriteCloser, err error) {
			if err != nil || uc == nil {
				if err != nil {
					dialog.ShowError(err, rw.window)
				}
				return
			}
			path := uc.URI().Path()
			uc.Close()
			if err := core.ExportResultCSV(rw.currentResult, path); err != nil {
				dialog.ShowError(err, rw.window)
				return
			}
			dialog.ShowInformation("Export", "Hasil diekspor ke CSV.", rw.window)
		}, rw.window)
		fd.SetFileName("runner_result.csv")
		fd.SetFilter(storage.NewExtensionFileFilter([]string{".csv"}))
		fd.Show()
	})

	d := dialog.NewCustom("Export Hasil Runner", "Tutup",
		container.NewVBox(jsonBtn, csvBtn),
		rw.window)
	d.Show()
}

// Show menampilkan runner window.
func (rw *RunnerWindow) Show() {
	rw.window.Show()
}
