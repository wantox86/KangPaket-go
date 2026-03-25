package ui

import (
	"encoding/json"
	"strconv"
	"strings"

	"kangpaket/internal/config"
	"kangpaket/internal/model"
	uiwidget "kangpaket/internal/ui/widget"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// RequestPanel adalah panel tengah berisi URL bar dan tab-tab request builder.
type RequestPanel struct {
	// URL bar
	methodSelect *widget.Select
	urlEntry     *widget.Entry
	sendBtn      *widget.Button
	saveBtn      *widget.Button
	deleteBtn    *widget.Button

	// State: profil yang sedang dimuat
	currentProfileID string
	isDirty          bool

	// Tab: Params
	paramsEditor *uiwidget.KeyValueEditor

	// Tab: Headers
	headersEditor *uiwidget.KeyValueEditor

	// Tab: Body
	bodyModeRadio    *widget.RadioGroup
	rawContentType   *widget.Select
	rawBodyEntry     *widget.Entry
	formDataEditor   *uiwidget.KeyValueEditor
	urlencodedEditor *uiwidget.KeyValueEditor
	bodyContent      *fyne.Container // content switcher

	// Tab: Auth
	authTypeSelect     *widget.Select
	bearerTokenEntry   *widget.Entry
	basicUsernameEntry *widget.Entry
	basicPasswordEntry *widget.Entry
	apiKeyNameEntry    *widget.Entry
	apiKeyValueEntry   *widget.Entry
	authContent        *fyne.Container // content switcher

	// Tab: Settings (per-request override)
	timeoutEntry         *widget.Entry
	followRedirectsCheck *widget.Check
	verifySSLCheck       *widget.Check

	// Callbacks
	OnSend   func()
	OnSave   func()
	OnDelete func(profileID string)

	container fyne.CanvasObject
}

// NewRequestPanel membuat RequestPanel baru.
func NewRequestPanel() *RequestPanel {
	rp := &RequestPanel{}
	rp.build()
	return rp
}

func (rp *RequestPanel) build() {
	rp.buildURLBar()
	tabs := container.NewAppTabs(
		container.NewTabItem("Params", rp.buildParamsTab()),
		container.NewTabItem("Headers", rp.buildHeadersTab()),
		container.NewTabItem("Body", rp.buildBodyTab()),
		container.NewTabItem("Auth", rp.buildAuthTab()),
		container.NewTabItem("Settings", rp.buildSettingsTab()),
	)
	tabs.SetTabLocation(container.TabLocationTop)

	urlBarRow := rp.buildURLBarRow()
	rp.container = container.NewBorder(urlBarRow, nil, nil, nil, tabs)
}

// buildURLBarRow membangun baris URL: [Method] [URL Entry] [Delete] [Save] [SEND]
func (rp *RequestPanel) buildURLBarRow() fyne.CanvasObject {
	// Buat semua widget lebih dulu sebelum memasang OnChanged / SetSelected,
	// agar callback tidak menemukan pointer nil saat dipanggil.
	rp.methodSelect = widget.NewSelect(config.HTTPMethods, nil)

	rp.urlEntry = widget.NewEntry()
	rp.urlEntry.SetPlaceHolder("https://api.example.com/endpoint")
	rp.urlEntry.TextStyle = fyne.TextStyle{Monospace: true}

	rp.sendBtn = widget.NewButton("SEND", func() {
		if rp.OnSend != nil {
			rp.OnSend()
		}
	})

	rp.saveBtn = widget.NewButton("Save", func() {
		if rp.OnSave != nil {
			rp.OnSave()
		}
	})

	rp.deleteBtn = widget.NewButton("Delete", func() {
		if rp.OnDelete != nil && rp.currentProfileID != "" {
			rp.OnDelete(rp.currentProfileID)
		}
	})
	rp.deleteBtn.Disable()

	// Pasang callback setelah semua widget terinisialisasi
	rp.methodSelect.OnChanged = func(_ string) { rp.setDirty(true) }
	rp.urlEntry.OnChanged = func(_ string) { rp.setDirty(true) }

	// SetSelected setelah saveBtn ada — tidak akan panic
	rp.methodSelect.SetSelected(config.MethodGET)

	return container.NewBorder(nil, nil,
		rp.methodSelect,
		container.NewHBox(rp.deleteBtn, rp.saveBtn, rp.sendBtn),
		rp.urlEntry,
	)
}

// buildURLBar dipisah agar bisa dipanggil sendiri (untuk compat Sprint 1).
func (rp *RequestPanel) buildURLBar() {}

// --- Tab: Params ---

func (rp *RequestPanel) buildParamsTab() fyne.CanvasObject {
	rp.paramsEditor = uiwidget.NewKeyValueEditor()
	return rp.paramsEditor
}

// --- Tab: Headers ---

func (rp *RequestPanel) buildHeadersTab() fyne.CanvasObject {
	rp.headersEditor = uiwidget.NewKeyValueEditor()

	// Quick-add preset buttons
	presets := container.NewHBox(
		widget.NewLabel("Quick add:"),
		widget.NewButton("Content-Type: JSON", func() {
			rp.headersEditor.AddRow("Content-Type", "application/json")
		}),
		widget.NewButton("Accept: JSON", func() {
			rp.headersEditor.AddRow("Accept", "application/json")
		}),
		widget.NewButton("Authorization", func() {
			rp.headersEditor.AddRow("Authorization", "Bearer ")
		}),
	)

	return container.NewBorder(presets, nil, nil, nil, rp.headersEditor)
}

// --- Tab: Body ---

func (rp *RequestPanel) buildBodyTab() fyne.CanvasObject {
	// Raw body sub-widgets
	rp.rawContentType = widget.NewSelect([]string{
		"application/json",
		"text/plain",
		"text/html",
		"application/xml",
		"text/xml",
	}, nil)
	rp.rawContentType.SetSelected("application/json")

	rp.rawBodyEntry = widget.NewMultiLineEntry()
	rp.rawBodyEntry.TextStyle = fyne.TextStyle{Monospace: true}
	rp.rawBodyEntry.SetPlaceHolder("Request body...")
	rp.rawBodyEntry.Wrapping = fyne.TextWrapOff

	formatBtn := widget.NewButton("Format JSON", func() {
		if formatted, ok := prettyJSON(rp.rawBodyEntry.Text); ok {
			rp.rawBodyEntry.SetText(formatted)
		}
	})

	rawTopBar := container.NewBorder(nil, nil, nil, formatBtn, rp.rawContentType)
	rawContainer := container.NewBorder(rawTopBar, nil, nil, nil, rp.rawBodyEntry)

	// Form editors
	rp.formDataEditor = uiwidget.NewKeyValueEditor()
	rp.urlencodedEditor = uiwidget.NewKeyValueEditor()

	// Dynamic content area
	rp.bodyContent = container.NewStack()

	// Body mode radio
	rp.bodyModeRadio = widget.NewRadioGroup(
		[]string{config.BodyTypeNone, config.BodyTypeRaw, config.BodyTypeFormData, config.BodyTypeURLEncoded},
		func(mode string) {
			switch mode {
			case config.BodyTypeNone:
				rp.bodyContent.Objects = nil
			case config.BodyTypeRaw:
				rp.bodyContent.Objects = []fyne.CanvasObject{rawContainer}
			case config.BodyTypeFormData:
				rp.bodyContent.Objects = []fyne.CanvasObject{rp.formDataEditor}
			case config.BodyTypeURLEncoded:
				rp.bodyContent.Objects = []fyne.CanvasObject{rp.urlencodedEditor}
			}
			rp.bodyContent.Refresh()
		},
	)
	rp.bodyModeRadio.Horizontal = true
	rp.bodyModeRadio.SetSelected(config.BodyTypeNone)

	return container.NewBorder(rp.bodyModeRadio, nil, nil, nil, rp.bodyContent)
}

// --- Tab: Auth ---

func (rp *RequestPanel) buildAuthTab() fyne.CanvasObject {
	// Bearer
	rp.bearerTokenEntry = widget.NewEntry()
	rp.bearerTokenEntry.SetPlaceHolder("Bearer token...")
	bearerForm := widget.NewForm(
		widget.NewFormItem("Token", rp.bearerTokenEntry),
	)

	// Basic
	rp.basicUsernameEntry = widget.NewEntry()
	rp.basicUsernameEntry.SetPlaceHolder("Username")
	rp.basicPasswordEntry = widget.NewPasswordEntry()
	rp.basicPasswordEntry.SetPlaceHolder("Password")
	basicForm := widget.NewForm(
		widget.NewFormItem("Username", rp.basicUsernameEntry),
		widget.NewFormItem("Password", rp.basicPasswordEntry),
	)

	// API Key
	rp.apiKeyNameEntry = widget.NewEntry()
	rp.apiKeyNameEntry.SetPlaceHolder("Header name (e.g. X-API-Key)")
	rp.apiKeyValueEntry = widget.NewEntry()
	rp.apiKeyValueEntry.SetPlaceHolder("Value")
	apiKeyForm := widget.NewForm(
		widget.NewFormItem("Key Name", rp.apiKeyNameEntry),
		widget.NewFormItem("Value", rp.apiKeyValueEntry),
	)

	// Dynamic content area
	rp.authContent = container.NewStack()

	rp.authTypeSelect = widget.NewSelect(
		[]string{config.AuthTypeNone, config.AuthTypeBearer, config.AuthTypeBasic, config.AuthTypeAPIKey},
		func(authType string) {
			switch authType {
			case config.AuthTypeNone:
				rp.authContent.Objects = nil
			case config.AuthTypeBearer:
				rp.authContent.Objects = []fyne.CanvasObject{bearerForm}
			case config.AuthTypeBasic:
				rp.authContent.Objects = []fyne.CanvasObject{basicForm}
			case config.AuthTypeAPIKey:
				rp.authContent.Objects = []fyne.CanvasObject{apiKeyForm}
			}
			rp.authContent.Refresh()
		},
	)
	rp.authTypeSelect.SetSelected(config.AuthTypeNone)

	authTypeRow := container.NewHBox(widget.NewLabel("Auth Type:"), rp.authTypeSelect)
	return container.NewBorder(authTypeRow, nil, nil, nil, rp.authContent)
}

// --- Tab: Settings (per-request override) ---

func (rp *RequestPanel) buildSettingsTab() fyne.CanvasObject {
	rp.timeoutEntry = widget.NewEntry()
	rp.timeoutEntry.SetText("0")
	rp.timeoutEntry.SetPlaceHolder("0 = gunakan default global")

	rp.followRedirectsCheck = widget.NewCheck("Follow Redirects", nil)
	rp.followRedirectsCheck.SetChecked(true)

	rp.verifySSLCheck = widget.NewCheck("Verify SSL Certificate", nil)
	rp.verifySSLCheck.SetChecked(true)

	form := widget.NewForm(
		widget.NewFormItem("Timeout (detik)", rp.timeoutEntry),
	)

	return container.NewVBox(form, rp.followRedirectsCheck, rp.verifySSLCheck)
}

// --- Public API ---

// GetProfile mengumpulkan semua nilai dari form dan mengembalikan RequestProfile.
func (rp *RequestPanel) GetProfile() *model.RequestProfile {
	timeout, _ := strconv.ParseFloat(strings.TrimSpace(rp.timeoutEntry.Text), 64)

	headers := rp.headersEditor.GetData()

	profile := &model.RequestProfile{
		Method:          rp.methodSelect.Selected,
		URL:             rp.urlEntry.Text,
		Headers:         headers,
		Params:          rp.paramsEditor.GetData(),
		BodyType:        rp.bodyModeRadio.Selected,
		AuthType:        rp.authTypeSelect.Selected,
		Timeout:         timeout,
		FollowRedirects: rp.followRedirectsCheck.Checked,
		VerifySSL:       rp.verifySSLCheck.Checked,
	}

	// Body content berdasarkan mode
	switch profile.BodyType {
	case config.BodyTypeRaw:
		profile.BodyContent = rp.rawBodyEntry.Text
		// Tambahkan Content-Type ke headers jika belum ada
		if rp.rawContentType.Selected != "" {
			if _, exists := profile.Headers["Content-Type"]; !exists {
				if profile.Headers == nil {
					profile.Headers = make(map[string]string)
				}
				profile.Headers["Content-Type"] = rp.rawContentType.Selected
			}
		}
	case config.BodyTypeFormData:
		profile.BodyForm = rp.formDataEditor.GetData()
	case config.BodyTypeURLEncoded:
		profile.BodyForm = rp.urlencodedEditor.GetData()
	}

	// Auth data berdasarkan tipe
	switch profile.AuthType {
	case config.AuthTypeBearer:
		profile.AuthData = map[string]string{
			"token": rp.bearerTokenEntry.Text,
		}
	case config.AuthTypeBasic:
		profile.AuthData = map[string]string{
			"username": rp.basicUsernameEntry.Text,
			"password": rp.basicPasswordEntry.Text,
		}
	case config.AuthTypeAPIKey:
		profile.AuthData = map[string]string{
			"key_name": rp.apiKeyNameEntry.Text,
			"value":    rp.apiKeyValueEntry.Text,
		}
	}

	return profile
}

// LoadProfile mengisi semua form dari RequestProfile yang diberikan.
func (rp *RequestPanel) LoadProfile(p *model.RequestProfile) {
	rp.methodSelect.SetSelected(p.Method)
	rp.urlEntry.SetText(p.URL)
	rp.paramsEditor.SetData(p.Params)
	rp.headersEditor.SetData(p.Headers)

	rp.bodyModeRadio.SetSelected(p.BodyType)
	rp.rawBodyEntry.SetText(p.BodyContent)
	if p.BodyType == config.BodyTypeFormData {
		rp.formDataEditor.SetData(p.BodyForm)
	} else if p.BodyType == config.BodyTypeURLEncoded {
		rp.urlencodedEditor.SetData(p.BodyForm)
	}

	rp.authTypeSelect.SetSelected(p.AuthType)
	if p.AuthData != nil {
		rp.bearerTokenEntry.SetText(p.AuthData["token"])
		rp.basicUsernameEntry.SetText(p.AuthData["username"])
		rp.basicPasswordEntry.SetText(p.AuthData["password"])
		rp.apiKeyNameEntry.SetText(p.AuthData["key_name"])
		rp.apiKeyValueEntry.SetText(p.AuthData["value"])
	}

	if p.Timeout > 0 {
		rp.timeoutEntry.SetText(strconv.FormatFloat(p.Timeout, 'f', -1, 64))
	} else {
		rp.timeoutEntry.SetText("0")
	}
	rp.followRedirectsCheck.SetChecked(p.FollowRedirects)
	rp.verifySSLCheck.SetChecked(p.VerifySSL)

	// Track profil yang dimuat
	rp.currentProfileID = p.ID
	rp.setDirty(false)
	rp.deleteBtn.Enable()
}

// ClearForm mereset semua form ke state kosong (new request).
func (rp *RequestPanel) ClearForm() {
	rp.methodSelect.SetSelected(config.MethodGET)
	rp.urlEntry.SetText("")
	rp.paramsEditor.SetData(nil)
	rp.headersEditor.SetData(nil)
	rp.bodyModeRadio.SetSelected(config.BodyTypeNone)
	rp.rawBodyEntry.SetText("")
	rp.formDataEditor.SetData(nil)
	rp.urlencodedEditor.SetData(nil)
	rp.authTypeSelect.SetSelected(config.AuthTypeNone)
	rp.bearerTokenEntry.SetText("")
	rp.basicUsernameEntry.SetText("")
	rp.basicPasswordEntry.SetText("")
	rp.apiKeyNameEntry.SetText("")
	rp.apiKeyValueEntry.SetText("")
	rp.timeoutEntry.SetText("0")
	rp.followRedirectsCheck.SetChecked(true)
	rp.verifySSLCheck.SetChecked(true)

	rp.currentProfileID = ""
	rp.setDirty(false)
	rp.deleteBtn.Disable()
}

// setDirty mengubah state dirty dan memperbarui teks tombol Save.
func (rp *RequestPanel) setDirty(dirty bool) {
	rp.isDirty = dirty
	if dirty {
		rp.saveBtn.SetText("Save •")
	} else {
		rp.saveBtn.SetText("Save")
	}
}

// SetSaved dipanggil setelah profil berhasil disimpan — reset dirty flag.
func (rp *RequestPanel) SetSaved() {
	rp.setDirty(false)
}

// SetCurrentProfileID menyimpan ID profil yang sedang aktif.
func (rp *RequestPanel) SetCurrentProfileID(id string) {
	rp.currentProfileID = id
	if id != "" {
		rp.deleteBtn.Enable()
	}
}

// GetCurrentProfileID mengembalikan ID profil yang sedang aktif.
func (rp *RequestPanel) GetCurrentProfileID() string {
	return rp.currentProfileID
}

// SetURL mengisi URL entry secara programatik.
func (rp *RequestPanel) SetURL(u string) {
	rp.urlEntry.SetText(u)
}

// SetMethod mengisi method select secara programatik.
func (rp *RequestPanel) SetMethod(m string) {
	rp.methodSelect.SetSelected(m)
}

// Canvas mengembalikan widget Fyne untuk ditampilkan di layout.
func (rp *RequestPanel) Canvas() fyne.CanvasObject {
	return rp.container
}

// prettyJSON mem-format string JSON agar lebih mudah dibaca.
// Mengembalikan (formatted, true) jika valid JSON, (original, false) jika tidak.
func prettyJSON(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return s, false
	}
	var v interface{}
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		return s, false
	}
	formatted, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return s, false
	}
	return string(formatted), true
}
