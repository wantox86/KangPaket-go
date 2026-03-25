package ui

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"

	"kangpaket/internal/config"
	"kangpaket/internal/core"
	"kangpaket/internal/model"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"
)

// AppWindow adalah jendela utama aplikasi KangPaket.
type AppWindow struct {
	app           fyne.App
	window        fyne.Window
	settings      *core.Settings
	client        *core.HttpClient
	profileMgr    *core.ProfileManager
	sidebar       *Sidebar
	requestPanel  *RequestPanel
	responsePanel *ResponsePanel
	statusBar     *widget.Label
}

// NewAppWindow membuat dan mengonfigurasi jendela utama.
func NewAppWindow(
	a fyne.App,
	settings *core.Settings,
	client *core.HttpClient,
	pm *core.ProfileManager,
) *AppWindow {
	aw := &AppWindow{
		app:        a,
		settings:   settings,
		client:     client,
		profileMgr: pm,
	}

	aw.window = a.NewWindow("KangPaket")
	aw.window.Resize(fyne.NewSize(1200, 800))
	aw.window.SetMaster()

	aw.sidebar = NewSidebar(aw.window, pm)
	aw.requestPanel = NewRequestPanel()
	aw.responsePanel = NewResponsePanel(aw.window, settings.MaxResponseSizeMB)

	aw.wireCallbacks()
	aw.buildMenuBar()
	aw.addShortcuts()

	// Terapkan theme dari settings saat startup
	ApplyTheme(a, settings)

	// Status bar bawah
	aw.statusBar = widget.NewLabel("Ready — KangPaket " + config.AppVersion)

	// Layout: kiri=sidebar, kanan=(request atas + response bawah)
	rightSplit := container.NewVSplit(
		aw.requestPanel.Canvas(),
		aw.responsePanel.Canvas(),
	)
	rightSplit.SetOffset(0.35)

	mainSplit := container.NewHSplit(
		aw.sidebar.Canvas(),
		rightSplit,
	)
	mainSplit.SetOffset(0.18)

	aw.window.SetContent(
		container.NewBorder(nil, aw.statusBar, nil, nil, mainSplit),
	)
	return aw
}

// wireCallbacks menghubungkan semua callback antar komponen.
func (aw *AppWindow) wireCallbacks() {
	// Request panel
	aw.requestPanel.OnSend = aw.onSend
	aw.requestPanel.OnSave = aw.onSave
	aw.requestPanel.OnDelete = aw.onDelete

	// Sidebar
	aw.sidebar.OnProfileSelected = func(p *model.RequestProfile) {
		aw.requestPanel.LoadProfile(p)
	}
	aw.sidebar.OnProfileDeleted = func(id string) {
		if aw.requestPanel.GetCurrentProfileID() == id {
			aw.requestPanel.ClearForm()
		}
	}
	aw.sidebar.OnNewRequest = func() {
		aw.requestPanel.ClearForm()
	}
	aw.sidebar.OnRunCollection = func(colName string) {
		rw := NewRunnerWindow(aw.app, aw.profileMgr, aw.client, aw.settings,
			func(p *model.RequestProfile) {
				aw.requestPanel.LoadProfile(p)
				aw.window.RequestFocus()
			})
		// Pre-select collection
		rw.collectionSel.SetSelected(colName)
		rw.Show()
	}
}

// buildMenuBar membangun menu bar utama aplikasi.
func (aw *AppWindow) buildMenuBar() {
	// --- Menu File ---
	newItem := fyne.NewMenuItem("New Request", func() {
		aw.requestPanel.ClearForm()
	})
	saveItem := fyne.NewMenuItem("Save Profile", aw.onSave)
	exportItem := fyne.NewMenuItem("Export Profiles...", aw.onExport)
	importItem := fyne.NewMenuItem("Import Profiles...", aw.onImport)
	importPostmanItem := fyne.NewMenuItem("Import from Postman...", aw.onImportPostman)
	settingsItem := fyne.NewMenuItem("Settings", aw.onSettings)
	quitItem := fyne.NewMenuItem("Quit", func() { aw.app.Quit() })

	fileMenu := fyne.NewMenu("File",
		newItem,
		saveItem,
		fyne.NewMenuItemSeparator(),
		exportItem,
		importItem,
		importPostmanItem,
		fyne.NewMenuItemSeparator(),
		settingsItem,
		fyne.NewMenuItemSeparator(),
		quitItem,
	)

	// --- Menu Tools ---
	runnerItem := fyne.NewMenuItem("Collection Runner", func() {
		rw := NewRunnerWindow(aw.app, aw.profileMgr, aw.client, aw.settings,
			func(p *model.RequestProfile) {
				aw.requestPanel.LoadProfile(p)
				aw.window.RequestFocus()
			})
		rw.Show()
	})
	curlItem := fyne.NewMenuItem("Copy as cURL", aw.onCopyAsCurl)
	clearItem := fyne.NewMenuItem("Clear Response", aw.onClearResponse)

	toolsMenu := fyne.NewMenu("Tools",
		runnerItem,
		curlItem,
		clearItem,
	)

	// --- Menu Help ---
	aboutItem := fyne.NewMenuItem("About KangPaket", aw.onAbout)
	helpMenu := fyne.NewMenu("Help", aboutItem)

	aw.window.SetMainMenu(fyne.NewMainMenu(fileMenu, toolsMenu, helpMenu))
}

// addShortcuts mendaftarkan keyboard shortcuts ke canvas.
func (aw *AppWindow) addShortcuts() {
	c := aw.window.Canvas()

	// Ctrl+Enter → Send
	c.AddShortcut(&desktop.CustomShortcut{
		KeyName:  fyne.KeyReturn,
		Modifier: fyne.KeyModifierControl,
	}, func(_ fyne.Shortcut) { aw.onSend() })

	// Ctrl+S → Save
	c.AddShortcut(&desktop.CustomShortcut{
		KeyName:  fyne.KeyS,
		Modifier: fyne.KeyModifierControl,
	}, func(_ fyne.Shortcut) { aw.onSave() })

	// Ctrl+N → New Request
	c.AddShortcut(&desktop.CustomShortcut{
		KeyName:  fyne.KeyN,
		Modifier: fyne.KeyModifierControl,
	}, func(_ fyne.Shortcut) { aw.requestPanel.ClearForm() })

	// Ctrl+E → Export
	c.AddShortcut(&desktop.CustomShortcut{
		KeyName:  fyne.KeyE,
		Modifier: fyne.KeyModifierControl,
	}, func(_ fyne.Shortcut) { aw.onExport() })

	// Ctrl+L → Clear Response
	c.AddShortcut(&desktop.CustomShortcut{
		KeyName:  fyne.KeyL,
		Modifier: fyne.KeyModifierControl,
	}, func(_ fyne.Shortcut) { aw.onClearResponse() })
}

// onSend dipanggil saat tombol SEND diklik.
func (aw *AppWindow) onSend() {
	profile := aw.requestPanel.GetProfile()

	if profile.URL == "" {
		dialog.ShowError(errors.New("URL tidak boleh kosong"), aw.window)
		return
	}

	aw.responsePanel.SetLoading(true)
	aw.statusBar.SetText(fmt.Sprintf("Mengirim... %s %s", profile.Method, profile.URL))

	go func() {
		result := aw.client.Execute(profile)
		aw.responsePanel.SetResult(result)
		aw.updateStatusBar(profile, result)
	}()
}

// updateStatusBar memperbarui status bar bawah setelah request selesai.
func (aw *AppWindow) updateStatusBar(profile *model.RequestProfile, result *model.ResponseResult) {
	var text string
	if result.Error != "" {
		text = fmt.Sprintf("%s %s  →  Error: %s",
			profile.Method, profile.URL, result.Error)
	} else {
		size := statusFormatBytes(result.SizeBytes)
		text = fmt.Sprintf("%s %s  →  %s  %.0fms  %s",
			profile.Method, profile.URL,
			result.StatusText,
			result.ElapsedMS,
			size,
		)
	}
	aw.statusBar.SetText(text)
}

// statusFormatBytes memformat ukuran byte untuk status bar.
func statusFormatBytes(n int) string {
	switch {
	case n >= 1024*1024:
		return fmt.Sprintf("%.2f MB", float64(n)/(1024*1024))
	case n >= 1024:
		return fmt.Sprintf("%.1f KB", float64(n)/1024)
	default:
		return fmt.Sprintf("%d B", n)
	}
}

// onSave dipanggil saat tombol Save diklik.
func (aw *AppWindow) onSave() {
	profile := aw.requestPanel.GetProfile()
	profileID := aw.requestPanel.GetCurrentProfileID()

	if profileID != "" {
		// Profil sudah pernah disimpan — update langsung tanpa dialog.
		// Pertahankan nama dan collection dari data yang tersimpan di disk.
		profile.ID = profileID
		if existing, err := aw.profileMgr.Get(profileID); err == nil {
			profile.Name = existing.Name
			profile.Collection = existing.Collection
		}
		if err := aw.profileMgr.Save(profile); err != nil {
			dialog.ShowError(err, aw.window)
			return
		}
		aw.requestPanel.SetSaved()
		aw.sidebar.Reload()
		return
	}

	// Profil baru — tampilkan dialog untuk mengisi nama dan collection.
	ShowSaveProfileDialog(
		aw.window,
		"New Request",
		aw.settings.DefaultCollection,
		aw.profileMgr.GetCollections(),
		func(name, collection string) {
			profile.Name = name
			profile.Collection = collection

			if err := aw.profileMgr.Save(profile); err != nil {
				dialog.ShowError(err, aw.window)
				return
			}

			aw.requestPanel.SetCurrentProfileID(profile.ID)
			aw.requestPanel.SetSaved()
			aw.sidebar.Reload()
		},
	)
}

// onDelete dipanggil saat tombol Delete di URL bar diklik.
func (aw *AppWindow) onDelete(id string) {
	dialog.ShowConfirm("Hapus Profil",
		"Yakin ingin menghapus profil ini?\nTindakan ini tidak dapat dibatalkan.",
		func(ok bool) {
			if !ok {
				return
			}
			if err := aw.profileMgr.Delete(id); err != nil {
				dialog.ShowError(err, aw.window)
				return
			}
			aw.requestPanel.ClearForm()
			aw.sidebar.Reload()
		}, aw.window)
}

// onExport mengekspor semua profil ke file JSON yang dipilih pengguna.
func (aw *AppWindow) onExport() {
	profiles, err := aw.profileMgr.LoadAll()
	if err != nil {
		dialog.ShowError(err, aw.window)
		return
	}
	if len(profiles) == 0 {
		dialog.ShowInformation("Export", "Tidak ada profil untuk diekspor.", aw.window)
		return
	}

	fd := dialog.NewFileSave(func(uc fyne.URIWriteCloser, err error) {
		if err != nil {
			dialog.ShowError(err, aw.window)
			return
		}
		if uc == nil {
			return
		}
		path := uc.URI().Path()
		uc.Close() // tutup dulu, Export akan menulis ulang ke path ini

		if err := aw.profileMgr.Export(profiles, path); err != nil {
			dialog.ShowError(err, aw.window)
			return
		}
		dialog.ShowInformation("Export",
			fmt.Sprintf("%d profil berhasil diekspor.", len(profiles)),
			aw.window)
	}, aw.window)

	fd.SetFileName("kangpaket_profiles.json")
	fd.SetFilter(storage.NewExtensionFileFilter([]string{".json"}))
	fd.Show()
}

// onImport mengimpor profil dari file JSON format KangPaket.
func (aw *AppWindow) onImport() {
	fd := dialog.NewFileOpen(func(uc fyne.URIReadCloser, err error) {
		if err != nil {
			dialog.ShowError(err, aw.window)
			return
		}
		if uc == nil {
			return
		}
		path := uc.URI().Path()
		uc.Close()

		imported, err := aw.profileMgr.Import(path)
		if err != nil {
			dialog.ShowError(err, aw.window)
			return
		}

		for _, p := range imported {
			if err := aw.profileMgr.Save(p); err != nil {
				dialog.ShowError(err, aw.window)
				return
			}
		}

		aw.sidebar.Reload()
		dialog.ShowInformation("Import",
			fmt.Sprintf("%d profil berhasil diimport.", len(imported)),
			aw.window)
	}, aw.window)

	fd.SetFilter(storage.NewExtensionFileFilter([]string{".json"}))
	fd.Show()
}

// onImportPostman membuka file dialog lalu menampilkan Postman import dialog.
func (aw *AppWindow) onImportPostman() {
	fd := dialog.NewFileOpen(func(uc fyne.URIReadCloser, err error) {
		if err != nil {
			dialog.ShowError(err, aw.window)
			return
		}
		if uc == nil {
			return
		}
		path := uc.URI().Path()
		uc.Close()

		checkAndParsePostman(aw, path)
	}, aw.window)
	fd.SetFilter(storage.NewExtensionFileFilter([]string{".json"}))
	fd.Show()
}

// checkAndParsePostman memeriksa ukuran file lalu mem-parse dan membuka dialog.
func checkAndParsePostman(aw *AppWindow, path string) {
	const maxBytes = 10 * 1024 * 1024

	if fi, err := openFileInfo(path); err == nil && fi > maxBytes {
		dialog.ShowConfirm("File Besar",
			fmt.Sprintf("File berukuran %.1f MB. Parsing mungkin memakan waktu. Lanjutkan?",
				float64(fi)/(1024*1024)),
			func(ok bool) {
				if ok {
					doParsePostman(aw, path)
				}
			}, aw.window)
		return
	}
	doParsePostman(aw, path)
}

// openFileInfo mengembalikan ukuran file dalam bytes.
func openFileInfo(path string) (int64, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	return fi.Size(), nil
}

// doParsePostman mem-parse file dan membuka PostmanImportDialog.
func doParsePostman(aw *AppWindow, path string) {
	result, err := core.ParsePostmanFile(path)
	if err != nil {
		dialog.ShowError(err, aw.window)
		return
	}
	if result.TotalItems == 0 && len(result.Profiles) == 0 {
		dialog.ShowError(fmt.Errorf("tidak ada request yang bisa diimport dari file ini"), aw.window)
		return
	}

	ShowPostmanImportDialog(aw.window, aw.app, result, aw.profileMgr, func(count int) {
		aw.sidebar.Reload()
	})
}

// onSettings membuka dialog pengaturan global.
func (aw *AppWindow) onSettings() {
	ShowSettingsDialog(aw.window, aw.app, aw.settings, nil)
}

// onAbout menampilkan dialog informasi aplikasi.
func (aw *AppWindow) onAbout() {
	dialog.ShowInformation("Tentang KangPaket",
		fmt.Sprintf(
			"KangPaket %s\n\nHTTP API Client untuk kebutuhan internal\nDibangun dengan Go + Fyne v2",
			config.AppVersion,
		),
		aw.window)
}

// onCopyAsCurl menyalin perintah cURL dari request aktif ke clipboard.
func (aw *AppWindow) onCopyAsCurl() {
	profile := aw.requestPanel.GetProfile()
	if profile.URL == "" {
		dialog.ShowError(errors.New("URL belum diisi"), aw.window)
		return
	}
	curl := buildCurlCommand(profile)
	aw.window.Clipboard().SetContent(curl)
	dialog.ShowInformation("Copy as cURL", "Perintah cURL telah disalin ke clipboard.", aw.window)
}

// onClearResponse mereset panel response dan status bar.
func (aw *AppWindow) onClearResponse() {
	aw.responsePanel.Clear()
	aw.statusBar.SetText("Ready — KangPaket " + config.AppVersion)
}

// ShowAndRun menampilkan window dan memulai event loop Fyne.
func (aw *AppWindow) ShowAndRun() {
	aw.window.ShowAndRun()
}

// buildCurlCommand membangun perintah cURL dari RequestProfile.
func buildCurlCommand(profile *model.RequestProfile) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("curl -X %s", profile.Method))

	// Headers dari profil
	for k, v := range profile.Headers {
		sb.WriteString(fmt.Sprintf(" \\\n  -H %q", k+": "+v))
	}

	// Auth
	switch profile.AuthType {
	case config.AuthTypeBearer:
		sb.WriteString(fmt.Sprintf(" \\\n  -H %q",
			"Authorization: Bearer "+profile.AuthData["token"]))
	case config.AuthTypeBasic:
		sb.WriteString(fmt.Sprintf(" \\\n  --user %q",
			profile.AuthData["username"]+":"+profile.AuthData["password"]))
	case config.AuthTypeAPIKey:
		if kn := profile.AuthData["key_name"]; kn != "" {
			sb.WriteString(fmt.Sprintf(" \\\n  -H %q",
				kn+": "+profile.AuthData["value"]))
		}
	}

	// Body
	switch profile.BodyType {
	case config.BodyTypeRaw:
		if profile.BodyContent != "" {
			sb.WriteString(fmt.Sprintf(" \\\n  --data-raw %q", profile.BodyContent))
		}
	case config.BodyTypeURLEncoded:
		vals := url.Values{}
		for k, v := range profile.BodyForm {
			vals.Set(k, v)
		}
		sb.WriteString(fmt.Sprintf(" \\\n  --data-urlencode %q", vals.Encode()))
	}

	// URL dengan query params
	reqURL := profile.URL
	if len(profile.Params) > 0 {
		if u, err := url.Parse(reqURL); err == nil {
			q := u.Query()
			for k, v := range profile.Params {
				q.Set(k, v)
			}
			u.RawQuery = q.Encode()
			reqURL = u.String()
		}
	}
	sb.WriteString(fmt.Sprintf(" \\\n  %q", reqURL))

	return sb.String()
}
