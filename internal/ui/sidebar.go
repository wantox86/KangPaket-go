package ui

import (
	"fmt"
	"sort"
	"strings"

	"kangpaket/internal/core"
	"kangpaket/internal/model"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

// Sidebar adalah panel kiri yang menampilkan dan mengelola daftar profil.
type Sidebar struct {
	window     fyne.Window
	profileMgr *core.ProfileManager

	// State
	allProfiles   []*model.RequestProfile
	filteredByCol map[string][]*model.RequestProfile

	// UI
	searchEntry    *widget.Entry
	listVBox       *fyne.Container
	outerContainer fyne.CanvasObject

	// Callbacks
	OnProfileSelected  func(p *model.RequestProfile)
	OnProfileDeleted   func(id string)
	OnNewRequest       func()
	OnRunCollection    func(collectionName string)
}

// NewSidebar membuat Sidebar baru.
func NewSidebar(window fyne.Window, pm *core.ProfileManager) *Sidebar {
	s := &Sidebar{
		window:     window,
		profileMgr: pm,
	}
	s.build()
	s.Reload()
	return s
}

func (s *Sidebar) build() {
	// --- Header: title + tombol + ---
	titleLabel := widget.NewLabel("Profil")
	titleLabel.TextStyle = fyne.TextStyle{Bold: true}

	addBtn := widget.NewButton("+", func() {
		if s.OnNewRequest != nil {
			s.OnNewRequest()
		}
	})

	header := container.NewBorder(nil, nil, titleLabel, addBtn, nil)

	// --- Search bar ---
	s.searchEntry = widget.NewEntry()
	s.searchEntry.SetPlaceHolder("Cari nama / URL...")
	s.searchEntry.OnChanged = func(q string) {
		s.applyFilter(q)
	}

	// --- Profile list ---
	s.listVBox = container.NewVBox()
	listScroll := container.NewVScroll(s.listVBox)

	// --- Outer layout ---
	topSection := container.NewVBox(header, s.searchEntry)
	s.outerContainer = container.NewBorder(topSection, nil, nil, nil, listScroll)
}

// Reload memuat ulang semua profil dari disk dan merefresh tampilan.
func (s *Sidebar) Reload() {
	profiles, err := s.profileMgr.LoadAll()
	if err != nil {
		profiles = nil
	}
	s.allProfiles = profiles
	s.applyFilter(s.searchEntry.Text)
}

// applyFilter memfilter profil berdasarkan query dan membangun ulang list.
func (s *Sidebar) applyFilter(query string) {
	q := strings.ToLower(strings.TrimSpace(query))

	if q == "" {
		s.filteredByCol = groupByCollection(s.allProfiles)
	} else {
		var filtered []*model.RequestProfile
		for _, p := range s.allProfiles {
			if strings.Contains(strings.ToLower(p.Name), q) ||
				strings.Contains(strings.ToLower(p.URL), q) {
				filtered = append(filtered, p)
			}
		}
		s.filteredByCol = groupByCollection(filtered)
	}

	s.rebuildList()
}

// rebuildList membangun ulang isi VBox dari filteredByCol saat ini.
func (s *Sidebar) rebuildList() {
	cols := sortedCollectionKeys(s.filteredByCol)
	objects := make([]fyne.CanvasObject, 0)

	if len(cols) == 0 {
		objects = append(objects, container.NewCenter(
			widget.NewLabel("Belum ada profil"),
		))
	}

	for i, col := range cols {
		profiles := s.filteredByCol[col]
		if i > 0 {
			objects = append(objects, widget.NewSeparator())
		}
		objects = append(objects, s.buildCollectionHeader(col, profiles))
		for _, p := range profiles {
			objects = append(objects, s.buildProfileItem(p))
		}
	}

	s.listVBox.Objects = objects
	s.listVBox.Refresh()
}

// buildCollectionHeader membangun widget header untuk satu collection.
func (s *Sidebar) buildCollectionHeader(name string, profiles []*model.RequestProfile) fyne.CanvasObject {
	count := fmt.Sprintf(" (%d)", len(profiles))
	nameLabel := widget.NewLabel(name + count)
	nameLabel.TextStyle = fyne.TextStyle{Bold: true}

	runBtn := widget.NewButton("▶", func() {
		if s.OnRunCollection != nil {
			s.OnRunCollection(name)
		}
	})

	delBtn := widget.NewButton("×", func() {
		s.confirmDeleteCollection(name)
	})

	return container.NewBorder(nil, nil, nil,
		container.NewHBox(runBtn, delBtn),
		nameLabel,
	)
}

// buildProfileItem membangun widget satu baris profil.
func (s *Sidebar) buildProfileItem(p *model.RequestProfile) fyne.CanvasObject {
	methodLabel := widget.NewLabel(p.Method)
	methodLabel.TextStyle = fyne.TextStyle{Monospace: true, Bold: true}

	// Nama profil sebagai tombol — klik untuk load
	nameBtn := widget.NewButton(p.Name, func() {
		if s.OnProfileSelected != nil {
			s.OnProfileSelected(p)
		}
	})

	menuBtn := widget.NewButton("⋮", func() {
		s.showProfileMenu(p)
	})

	return container.NewBorder(nil, nil, methodLabel, menuBtn, nameBtn)
}

// showProfileMenu menampilkan dialog aksi untuk profil yang dipilih.
func (s *Sidebar) showProfileMenu(p *model.RequestProfile) {
	var d dialog.Dialog

	openBtn := widget.NewButton("Buka", func() {
		d.Hide()
		if s.OnProfileSelected != nil {
			s.OnProfileSelected(p)
		}
	})

	renameBtn := widget.NewButton("Rename...", func() {
		d.Hide()
		ShowRenameDialog(s.window, p.Name, func(newName string) {
			p.Name = newName
			if err := s.profileMgr.Save(p); err != nil {
				dialog.ShowError(err, s.window)
				return
			}
			s.Reload()
		})
	})

	duplicateBtn := widget.NewButton("Duplikat", func() {
		d.Hide()
		dup := s.profileMgr.Duplicate(p)
		if err := s.profileMgr.Save(dup); err != nil {
			dialog.ShowError(err, s.window)
			return
		}
		s.Reload()
	})

	moveBtn := widget.NewButton("Pindah ke Collection...", func() {
		d.Hide()
		ShowMoveCollectionDialog(s.window, p.Collection, s.profileMgr.GetCollections(), func(newColl string) {
			p.Collection = newColl
			if err := s.profileMgr.Save(p); err != nil {
				dialog.ShowError(err, s.window)
				return
			}
			s.Reload()
		})
	})

	deleteBtn := widget.NewButton("Hapus", func() {
		d.Hide()
		dialog.ShowConfirm("Hapus Profil",
			fmt.Sprintf("Hapus profil '%s'?\nTindakan ini tidak dapat dibatalkan.", p.Name),
			func(ok bool) {
				if !ok {
					return
				}
				if err := s.profileMgr.Delete(p.ID); err != nil {
					dialog.ShowError(err, s.window)
					return
				}
				if s.OnProfileDeleted != nil {
					s.OnProfileDeleted(p.ID)
				}
				s.Reload()
			}, s.window)
	})

	content := container.NewVBox(
		widget.NewLabelWithStyle(p.Name, fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewLabel(p.Method+" · "+p.Collection),
		widget.NewSeparator(),
		openBtn,
		renameBtn,
		duplicateBtn,
		moveBtn,
		widget.NewSeparator(),
		deleteBtn,
	)

	d = dialog.NewCustom("Aksi Profil", "Tutup", content, s.window)
	d.Show()
}

// confirmDeleteCollection meminta konfirmasi lalu menghapus seluruh profil dalam collection.
func (s *Sidebar) confirmDeleteCollection(name string) {
	dialog.ShowConfirm("Hapus Collection",
		fmt.Sprintf("Hapus collection '%s' beserta semua profil di dalamnya?\nTindakan ini tidak dapat dibatalkan.", name),
		func(ok bool) {
			if !ok {
				return
			}
			deleted, err := s.profileMgr.DeleteCollection(name)
			if err != nil {
				dialog.ShowError(err, s.window)
				return
			}
			// Beritahu AppWindow jika ada profil yang sedang aktif
			if s.OnProfileDeleted != nil {
				for _, id := range deleted {
					s.OnProfileDeleted(id)
				}
			}
			s.Reload()
		}, s.window)
}

// Canvas mengembalikan widget Fyne untuk ditampilkan di layout.
func (s *Sidebar) Canvas() fyne.CanvasObject {
	return s.outerContainer
}

// --- Helpers ---

func groupByCollection(profiles []*model.RequestProfile) map[string][]*model.RequestProfile {
	result := make(map[string][]*model.RequestProfile)
	for _, p := range profiles {
		result[p.Collection] = append(result[p.Collection], p)
	}
	return result
}

func sortedCollectionKeys(m map[string][]*model.RequestProfile) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
