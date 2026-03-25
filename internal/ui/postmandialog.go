package ui

import (
	"fmt"
	"strings"

	"kangpaket/internal/core"
	"kangpaket/internal/model"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

// ShowPostmanImportDialog menampilkan dialog preview dan konfirmasi import Postman Collection.
func ShowPostmanImportDialog(
	parent fyne.Window,
	app fyne.App,
	result *model.PostmanImportResult,
	pm *core.ProfileManager,
	onImported func(count int),
) {
	win := app.NewWindow("Import Postman Collection")
	win.Resize(fyne.NewSize(680, 580))

	// --- Header info ---
	infoForm := widget.NewForm(
		widget.NewFormItem("Collection", widget.NewLabel(result.CollectionName)),
		widget.NewFormItem("Request ditemukan", widget.NewLabel(
			fmt.Sprintf("%d", result.TotalItems))),
	)
	if len(result.Skipped) > 0 {
		infoForm.Append("Dilewati", widget.NewLabel(fmt.Sprintf("%d item", len(result.Skipped))))
	}

	// --- Target collection entry ---
	existingCols := pm.GetCollections()
	targetEntry := widget.NewEntry()
	targetEntry.SetText(result.CollectionName)
	targetEntry.SetPlaceHolder("Nama collection tujuan...")

	var hintText string
	if len(existingCols) > 0 {
		hintText = "Ada: " + strings.Join(existingCols, " · ")
	}
	collHint := widget.NewLabel(hintText)
	collHint.Wrapping = fyne.TextWrapWord

	// --- Preview checklist ---
	type previewItem struct {
		check   *widget.Check
		profile model.RequestProfile
		hasVar  bool
	}
	items := make([]previewItem, len(result.Profiles))
	for i, p := range result.Profiles {
		hasVar := strings.Contains(p.URL, "{{")
		label := fmt.Sprintf("[%s] %s", p.Method, p.Name)
		if hasVar {
			label += " ⚠"
		}
		ch := widget.NewCheck(label, nil)
		ch.SetChecked(true)
		items[i] = previewItem{ch, p, hasVar}
	}

	checkVBox := container.NewVBox()
	for _, it := range items {
		checkVBox.Add(it.check)
	}
	if len(items) == 0 {
		checkVBox.Add(widget.NewLabel("Tidak ada request yang bisa diimport."))
	}
	checkScroll := container.NewVScroll(checkVBox)
	checkScroll.SetMinSize(fyne.NewSize(0, 200))

	selectAllBtn := widget.NewButton("Pilih Semua", func() {
		for _, it := range items {
			it.check.SetChecked(true)
		}
	})
	selectNoneBtn := widget.NewButton("Batal Semua", func() {
		for _, it := range items {
			it.check.SetChecked(false)
		}
	})

	previewSection := container.NewBorder(nil,
		container.NewHBox(selectAllBtn, selectNoneBtn),
		nil, nil,
		checkScroll,
	)

	// --- Warnings accordion ---
	var warningsContent fyne.CanvasObject
	if len(result.Warnings) > 0 {
		warnVBox := container.NewVBox()
		for _, w := range result.Warnings {
			warnVBox.Add(widget.NewLabel("• " + w))
		}
		warnScroll := container.NewVScroll(warnVBox)
		warnScroll.SetMinSize(fyne.NewSize(0, 80))

		accordion := widget.NewAccordion(
			widget.NewAccordionItem(
				fmt.Sprintf("Peringatan (%d)", len(result.Warnings)),
				warnScroll,
			),
		)
		warningsContent = accordion
	}

	// --- Skipped list ---
	var skippedContent fyne.CanvasObject
	if len(result.Skipped) > 0 {
		skipVBox := container.NewVBox()
		for _, s := range result.Skipped {
			skipVBox.Add(widget.NewLabel("✗ " + s))
		}
		skippedContent = container.NewVBox(
			widget.NewLabelWithStyle("Dilewati:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			container.NewVScroll(skipVBox),
		)
	}

	// --- Import button (label dinamis) ---
	importBtn := widget.NewButton("Import", nil)
	cancelBtn := widget.NewButton("Batal", func() { win.Close() })

	updateImportBtn := func() {
		count := 0
		for _, it := range items {
			if it.check.Checked {
				count++
			}
		}
		importBtn.SetText(fmt.Sprintf("Import %d Request", count))
		if count == 0 {
			importBtn.Disable()
		} else {
			importBtn.Enable()
		}
	}

	// Pasang listener ke semua check
	for i := range items {
		items[i].check.OnChanged = func(_ bool) {
			updateImportBtn()
		}
	}
	updateImportBtn()

	importBtn.OnTapped = func() {
		targetColl := strings.TrimSpace(targetEntry.Text)
		if targetColl == "" {
			targetColl = result.CollectionName
		}

		var toImport []model.RequestProfile
		for _, it := range items {
			if it.check.Checked {
				p := it.profile
				p.Collection = targetColl
				toImport = append(toImport, p)
			}
		}
		if len(toImport) == 0 {
			return
		}

		// Cek konflik nama dengan profil yang sudah ada
		existing, _ := pm.LoadAll()
		existingNames := map[string]bool{}
		for _, ep := range existing {
			existingNames[ep.Name] = true
		}

		savedCount := 0
		for _, p := range toImport {
			profile := p
			if existingNames[profile.Name] {
				profile.Name = profile.Name + " (imported)"
			}
			if err := pm.Save(&profile); err != nil {
				dialog.ShowError(err, win)
				return
			}
			savedCount++
		}

		win.Close()
		if onImported != nil {
			onImported(savedCount)
		}
		dialog.ShowInformation("Import Berhasil",
			fmt.Sprintf("%d request berhasil diimport ke collection '%s'.", savedCount, targetColl),
			parent)
	}

	// --- Layout ---
	collRow := container.NewVBox(
		widget.NewLabelWithStyle("Import ke Collection:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		targetEntry,
		collHint,
	)

	previewLabel := widget.NewLabelWithStyle(
		fmt.Sprintf("Preview (%d request):", len(result.Profiles)),
		fyne.TextAlignLeading,
		fyne.TextStyle{Bold: true},
	)

	mainContent := container.NewVBox(
		infoForm,
		widget.NewSeparator(),
		collRow,
		widget.NewSeparator(),
		previewLabel,
		previewSection,
	)

	if warningsContent != nil {
		mainContent.Add(widget.NewSeparator())
		mainContent.Add(warningsContent)
	}
	if skippedContent != nil {
		mainContent.Add(widget.NewSeparator())
		mainContent.Add(skippedContent)
	}

	mainScroll := container.NewVScroll(mainContent)

	bottomBar := container.NewBorder(nil, nil, cancelBtn, importBtn, nil)

	win.SetContent(container.NewBorder(nil, bottomBar, nil, nil, mainScroll))
	win.Show()
}
