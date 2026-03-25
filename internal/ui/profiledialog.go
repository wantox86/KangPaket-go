package ui

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

// ShowSaveProfileDialog menampilkan dialog untuk menyimpan profil request.
// currentName dan currentCollection di-pre-fill dari state form saat ini.
func ShowSaveProfileDialog(
	window fyne.Window,
	currentName string,
	currentCollection string,
	existingCollections []string,
	onSave func(name, collection string),
) {
	nameEntry := widget.NewEntry()
	nameEntry.SetText(currentName)
	nameEntry.SetPlaceHolder("Nama profil...")

	collEntry := widget.NewEntry()
	collEntry.SetText(currentCollection)
	collEntry.SetPlaceHolder("Nama collection...")

	var hintText string
	if len(existingCollections) > 0 {
		hintText = "Collection tersedia: " + strings.Join(existingCollections, " · ")
	}
	hint := widget.NewLabel(hintText)
	hint.Wrapping = fyne.TextWrapWord

	form := widget.NewForm(
		widget.NewFormItem("Nama", nameEntry),
		widget.NewFormItem("Collection", collEntry),
	)

	content := container.NewVBox(form, hint)

	d := dialog.NewCustomConfirm("Simpan Profil", "Simpan", "Batal", content, func(ok bool) {
		if !ok || onSave == nil {
			return
		}
		name := strings.TrimSpace(nameEntry.Text)
		coll := strings.TrimSpace(collEntry.Text)
		if name == "" {
			name = "New Request"
		}
		if coll == "" {
			coll = "Default"
		}
		onSave(name, coll)
	}, window)
	d.Resize(fyne.NewSize(420, 240))
	d.Show()
}

// ShowRenameDialog menampilkan dialog untuk mengubah nama profil.
func ShowRenameDialog(window fyne.Window, currentName string, onRename func(newName string)) {
	entry := widget.NewEntry()
	entry.SetText(currentName)
	entry.SetPlaceHolder("Nama baru...")

	form := widget.NewForm(widget.NewFormItem("Nama Baru", entry))

	d := dialog.NewCustomConfirm("Rename Profil", "Simpan", "Batal", form, func(ok bool) {
		if !ok || onRename == nil {
			return
		}
		name := strings.TrimSpace(entry.Text)
		if name != "" {
			onRename(name)
		}
	}, window)
	d.Resize(fyne.NewSize(360, 160))
	d.Show()
}

// ShowMoveCollectionDialog menampilkan dialog untuk memindahkan profil ke collection lain.
func ShowMoveCollectionDialog(
	window fyne.Window,
	currentCollection string,
	existingCollections []string,
	onMove func(newCollection string),
) {
	entry := widget.NewEntry()
	entry.SetText(currentCollection)
	entry.SetPlaceHolder("Nama collection tujuan...")

	var hintText string
	if len(existingCollections) > 0 {
		hintText = "Ada: " + strings.Join(existingCollections, " · ")
	}
	hint := widget.NewLabel(hintText)
	hint.Wrapping = fyne.TextWrapWord

	form := widget.NewForm(widget.NewFormItem("Collection", entry))
	content := container.NewVBox(form, hint)

	d := dialog.NewCustomConfirm("Pindah ke Collection", "Pindah", "Batal", content, func(ok bool) {
		if !ok || onMove == nil {
			return
		}
		coll := strings.TrimSpace(entry.Text)
		if coll != "" {
			onMove(coll)
		}
	}, window)
	d.Resize(fyne.NewSize(380, 200))
	d.Show()
}
