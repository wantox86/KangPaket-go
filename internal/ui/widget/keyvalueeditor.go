// Package widget berisi custom widget reusable untuk KangPaket.
package widget

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	fynewidget "fyne.io/fyne/v2/widget"
)

// KeyValueEditor adalah widget tabel key-value yang dapat diedit.
// Digunakan untuk headers, params, dan form fields pada RequestPanel.
type KeyValueEditor struct {
	fynewidget.BaseWidget

	// OnChanged dipanggil setiap kali data berubah (key/value/enabled).
	OnChanged func(data map[string]string)

	rows   []*kvRowData
	vbox   *fyne.Container
	scroll *container.Scroll
}

type kvRowData struct {
	enabled bool
	key     string
	value   string

	checkW *fynewidget.Check
	keyW   *fynewidget.Entry
	valW   *fynewidget.Entry
	delW   *fynewidget.Button
	rowW   *fyne.Container
}

// NewKeyValueEditor membuat KeyValueEditor baru dengan satu baris kosong.
func NewKeyValueEditor() *KeyValueEditor {
	e := &KeyValueEditor{}
	e.vbox = container.NewVBox()
	e.scroll = container.NewVScroll(e.vbox)
	e.newRow("", "", true)
	e.buildVBox()
	e.ExtendBaseWidget(e)
	return e
}

// CreateRenderer implements fyne.Widget — menggunakan SimpleRenderer yang membungkus scroll.
func (e *KeyValueEditor) CreateRenderer() fyne.WidgetRenderer {
	return fynewidget.NewSimpleRenderer(e.scroll)
}

// GetData mengembalikan map key-value hanya untuk baris yang aktif (enabled) dan key tidak kosong.
func (e *KeyValueEditor) GetData() map[string]string {
	result := make(map[string]string)
	for _, r := range e.rows {
		if r.enabled && r.key != "" {
			result[r.key] = r.value
		}
	}
	return result
}

// SetData mengisi editor dengan data dari map, mengganti semua baris yang ada.
func (e *KeyValueEditor) SetData(data map[string]string) {
	e.rows = nil
	for k, v := range data {
		e.newRow(k, v, true)
	}
	if len(e.rows) == 0 {
		e.newRow("", "", true)
	}
	e.buildVBox()
	e.Refresh()
}

// AddRow menambah satu baris dengan key dan value yang diberikan.
func (e *KeyValueEditor) AddRow(key, value string) {
	e.newRow(key, value, true)
	e.buildVBox()
	e.Refresh()
	e.notifyChanged()
}

// newRow membuat kvRowData beserta semua widget-nya dan menambahkan ke e.rows.
func (e *KeyValueEditor) newRow(key, value string, enabled bool) {
	row := &kvRowData{enabled: enabled, key: key, value: value}

	row.checkW = fynewidget.NewCheck("", func(b bool) {
		row.enabled = b
		e.notifyChanged()
	})
	row.checkW.SetChecked(enabled)

	row.keyW = fynewidget.NewEntry()
	row.keyW.SetText(key)
	row.keyW.SetPlaceHolder("Key")
	row.keyW.OnChanged = func(s string) {
		row.key = s
		e.notifyChanged()
	}

	row.valW = fynewidget.NewEntry()
	row.valW.SetText(value)
	row.valW.SetPlaceHolder("Value")
	row.valW.OnChanged = func(s string) {
		row.value = s
		e.notifyChanged()
	}

	row.delW = fynewidget.NewButton("×", func() {
		e.deleteRow(row)
	})

	// Layout baris: [✓] | [Key Entry] [Value Entry] | [×]
	row.rowW = container.NewBorder(nil, nil, row.checkW, row.delW,
		container.NewGridWithColumns(2, row.keyW, row.valW),
	)

	e.rows = append(e.rows, row)
}

// deleteRow menghapus baris dari daftar dan merefresh tampilan.
func (e *KeyValueEditor) deleteRow(target *kvRowData) {
	newRows := make([]*kvRowData, 0, len(e.rows))
	for _, r := range e.rows {
		if r != target {
			newRows = append(newRows, r)
		}
	}
	e.rows = newRows
	if len(e.rows) == 0 {
		e.newRow("", "", true)
	}
	e.buildVBox()
	e.Refresh()
	e.notifyChanged()
}

// buildVBox membangun ulang isi VBox dari slice rows saat ini + tombol Add.
func (e *KeyValueEditor) buildVBox() {
	objects := make([]fyne.CanvasObject, 0, len(e.rows)+1)
	for _, r := range e.rows {
		objects = append(objects, r.rowW)
	}
	addBtn := fynewidget.NewButton("+ Tambah Baris", func() {
		e.newRow("", "", true)
		e.buildVBox()
		e.Refresh()
	})
	objects = append(objects, addBtn)
	e.vbox.Objects = objects
	e.vbox.Refresh()
}

// notifyChanged memanggil OnChanged jika terdaftar.
func (e *KeyValueEditor) notifyChanged() {
	if e.OnChanged != nil {
		e.OnChanged(e.GetData())
	}
}
