package ui

import (
	"strconv"
	"strings"

	"kangpaket/internal/config"
	"kangpaket/internal/core"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

// ShowSettingsDialog menampilkan dialog pengaturan global aplikasi.
func ShowSettingsDialog(
	window fyne.Window,
	app fyne.App,
	settings *core.Settings,
	onApply func(),
) {
	// --- Form fields ---
	timeoutEntry := widget.NewEntry()
	timeoutEntry.SetText(strconv.FormatFloat(settings.DefaultTimeout, 'f', -1, 64))
	timeoutEntry.SetPlaceHolder("Detik (default 30)")

	maxSizeEntry := widget.NewEntry()
	maxSizeEntry.SetText(strconv.Itoa(settings.MaxResponseSizeMB))
	maxSizeEntry.SetPlaceHolder("MB (default 10)")

	themeSelect := widget.NewSelect([]string{"dark", "light", "system"}, nil)
	themeSelect.SetSelected(settings.Theme)

	fontSizeEntry := widget.NewEntry()
	fontSizeEntry.SetText(strconv.Itoa(settings.FontSize))
	fontSizeEntry.SetPlaceHolder("px (default 13)")

	defaultCollEntry := widget.NewEntry()
	defaultCollEntry.SetText(settings.DefaultCollection)
	defaultCollEntry.SetPlaceHolder("Default")

	followRedirectsCheck := widget.NewCheck("Follow Redirects", nil)
	followRedirectsCheck.SetChecked(settings.FollowRedirects)

	verifySSLCheck := widget.NewCheck("Verify SSL Certificate", nil)
	verifySSLCheck.SetChecked(settings.VerifySSL)

	proxyEnabledCheck := widget.NewCheck("Enable Proxy", nil)
	proxyEnabledCheck.SetChecked(settings.ProxyEnabled)

	proxyHTTPEntry := widget.NewEntry()
	proxyHTTPEntry.SetText(settings.ProxyHTTP)
	proxyHTTPEntry.SetPlaceHolder("http://proxy:8080")

	proxyHTTPSEntry := widget.NewEntry()
	proxyHTTPSEntry.SetText(settings.ProxyHTTPS)
	proxyHTTPSEntry.SetPlaceHolder("http://proxy:8080")

	// --- Reset button ---
	resetBtn := widget.NewButton("Reset ke Default", func() {
		timeoutEntry.SetText(strconv.FormatFloat(config.DefaultTimeout, 'f', -1, 64))
		maxSizeEntry.SetText(strconv.Itoa(config.DefaultMaxResponseMB))
		themeSelect.SetSelected(config.DefaultTheme)
		fontSizeEntry.SetText(strconv.Itoa(config.DefaultFontSize))
		defaultCollEntry.SetText(config.DefaultCollection)
		followRedirectsCheck.SetChecked(true)
		verifySSLCheck.SetChecked(true)
		proxyEnabledCheck.SetChecked(false)
		proxyHTTPEntry.SetText("")
		proxyHTTPSEntry.SetText("")
	})

	// --- Layout ---
	form := widget.NewForm(
		widget.NewFormItem("Default Timeout (detik)", timeoutEntry),
		widget.NewFormItem("Max Response Size (MB)", maxSizeEntry),
		widget.NewFormItem("Theme", themeSelect),
		widget.NewFormItem("Font Size (px)", fontSizeEntry),
		widget.NewFormItem("Default Collection", defaultCollEntry),
		widget.NewFormItem("Proxy HTTP", proxyHTTPEntry),
		widget.NewFormItem("Proxy HTTPS", proxyHTTPSEntry),
	)

	checks := container.NewVBox(
		followRedirectsCheck,
		verifySSLCheck,
		proxyEnabledCheck,
	)

	content := container.NewVBox(
		form,
		widget.NewSeparator(),
		checks,
		widget.NewSeparator(),
		resetBtn,
	)

	d := dialog.NewCustomConfirm("Pengaturan", "Simpan", "Batal", content,
		func(ok bool) {
			if !ok {
				return
			}

			// Apply nilai ke settings
			if t, err := strconv.ParseFloat(strings.TrimSpace(timeoutEntry.Text), 64); err == nil && t >= 0 {
				settings.DefaultTimeout = t
			}
			if ms, err := strconv.Atoi(strings.TrimSpace(maxSizeEntry.Text)); err == nil && ms > 0 {
				settings.MaxResponseSizeMB = ms
			}
			settings.Theme = themeSelect.Selected
			if fs, err := strconv.Atoi(strings.TrimSpace(fontSizeEntry.Text)); err == nil && fs > 0 {
				settings.FontSize = fs
			}
			if dc := strings.TrimSpace(defaultCollEntry.Text); dc != "" {
				settings.DefaultCollection = dc
			}
			settings.FollowRedirects = followRedirectsCheck.Checked
			settings.VerifySSL = verifySSLCheck.Checked
			settings.ProxyEnabled = proxyEnabledCheck.Checked
			settings.ProxyHTTP = strings.TrimSpace(proxyHTTPEntry.Text)
			settings.ProxyHTTPS = strings.TrimSpace(proxyHTTPSEntry.Text)

			// Simpan ke disk
			if err := settings.Save(config.SettingsFile); err != nil {
				dialog.ShowError(err, window)
				return
			}

			// Terapkan theme + font size
			ApplyTheme(app, settings)

			if onApply != nil {
				onApply()
			}
		}, window)

	d.Resize(fyne.NewSize(480, 560))
	d.Show()
}
