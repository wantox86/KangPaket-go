package core

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"kangpaket/internal/model"
)

// ProfileManager mengelola CRUD profil request yang disimpan ke disk.
type ProfileManager struct {
	dataDir string
}

// NewProfileManager membuat ProfileManager baru untuk direktori yang diberikan.
func NewProfileManager(dataDir string) *ProfileManager {
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		// Log saja, jangan panic
		fmt.Fprintf(os.Stderr, "profilemanager: gagal membuat direktori %s: %v\n", dataDir, err)
	}
	return &ProfileManager{dataDir: dataDir}
}

// LoadAll memuat semua profil dari disk. File yang corrupt di-skip.
func (pm *ProfileManager) LoadAll() ([]*model.RequestProfile, error) {
	entries, err := os.ReadDir(pm.dataDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var profiles []*model.RequestProfile
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		path := filepath.Join(pm.dataDir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "profilemanager: skip %s: %v\n", entry.Name(), err)
			continue
		}
		var p model.RequestProfile
		if err := json.Unmarshal(data, &p); err != nil {
			fmt.Fprintf(os.Stderr, "profilemanager: corrupt %s: %v\n", entry.Name(), err)
			continue
		}
		profiles = append(profiles, &p)
	}
	return profiles, nil
}

// Save menyimpan profil ke disk. Buat ID baru jika belum ada.
func (pm *ProfileManager) Save(profile *model.RequestProfile) error {
	if profile.ID == "" {
		profile.ID = uuid.New().String()
		profile.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	profile.UpdatedAt = time.Now().UTC().Format(time.RFC3339)

	data, err := json.MarshalIndent(profile, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal profil: %w", err)
	}
	path := filepath.Join(pm.dataDir, profile.ID+".json")
	return os.WriteFile(path, data, 0644)
}

// Delete menghapus profil berdasarkan ID.
func (pm *ProfileManager) Delete(id string) error {
	path := filepath.Join(pm.dataDir, id+".json")
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// DeleteCollection menghapus semua profil dalam collection dan mengembalikan list ID yang dihapus.
func (pm *ProfileManager) DeleteCollection(name string) ([]string, error) {
	profiles, err := pm.LoadAll()
	if err != nil {
		return nil, err
	}
	var deleted []string
	for _, p := range profiles {
		if p.Collection == name {
			if err := pm.Delete(p.ID); err != nil {
				return deleted, err
			}
			deleted = append(deleted, p.ID)
		}
	}
	return deleted, nil
}

// Get mengambil satu profil berdasarkan ID.
func (pm *ProfileManager) Get(id string) (*model.RequestProfile, error) {
	path := filepath.Join(pm.dataDir, id+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var p model.RequestProfile
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

// Duplicate membuat salinan profil dengan UUID baru dan nama ditambah " (copy)".
func (pm *ProfileManager) Duplicate(profile *model.RequestProfile) *model.RequestProfile {
	now := time.Now().UTC().Format(time.RFC3339)
	copy := *profile
	copy.ID = uuid.New().String()
	copy.Name = profile.Name + " (copy)"
	copy.CreatedAt = now
	copy.UpdatedAt = now

	// Deep copy maps
	copy.Headers = cloneMap(profile.Headers)
	copy.Params = cloneMap(profile.Params)
	copy.BodyForm = cloneMap(profile.BodyForm)
	copy.AuthData = cloneMap(profile.AuthData)

	return &copy
}

// GetCollections mengembalikan daftar nama collection unik, terurut.
func (pm *ProfileManager) GetCollections() []string {
	profiles, _ := pm.LoadAll()
	seen := map[string]bool{}
	for _, p := range profiles {
		seen[p.Collection] = true
	}
	var cols []string
	for c := range seen {
		cols = append(cols, c)
	}
	sort.Strings(cols)
	return cols
}

// GetByCollection mengembalikan map collection → list profil.
func (pm *ProfileManager) GetByCollection() map[string][]*model.RequestProfile {
	profiles, _ := pm.LoadAll()
	result := map[string][]*model.RequestProfile{}
	for _, p := range profiles {
		result[p.Collection] = append(result[p.Collection], p)
	}
	return result
}

// exportEnvelope adalah format file export KangPaket.
type exportEnvelope struct {
	Version    string                 `json:"version"`
	App        string                 `json:"app"`
	ExportedAt string                 `json:"exported_at"`
	Profiles   []model.RequestProfile `json:"profiles"`
}

// Export menyimpan list profil ke file JSON di path yang diberikan.
func (pm *ProfileManager) Export(profiles []*model.RequestProfile, path string) error {
	env := exportEnvelope{
		Version:    "1.0",
		App:        "KangPaket",
		ExportedAt: time.Now().UTC().Format(time.RFC3339),
	}
	for _, p := range profiles {
		env.Profiles = append(env.Profiles, *p)
	}
	data, err := json.MarshalIndent(env, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// Import membaca profil dari file export. ID konflik → UUID baru; nama konflik → " (imported)".
func (pm *ProfileManager) Import(path string) ([]*model.RequestProfile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var env exportEnvelope
	if err := json.Unmarshal(data, &env); err != nil {
		return nil, fmt.Errorf("format file tidak valid: %w", err)
	}

	existing, _ := pm.LoadAll()
	existingIDs := map[string]bool{}
	existingNames := map[string]bool{}
	for _, p := range existing {
		existingIDs[p.ID] = true
		existingNames[p.Name] = true
	}

	now := time.Now().UTC().Format(time.RFC3339)
	var imported []*model.RequestProfile
	for i := range env.Profiles {
		p := env.Profiles[i]
		if existingIDs[p.ID] {
			p.ID = uuid.New().String()
		}
		if existingNames[p.Name] {
			p.Name = p.Name + " (imported)"
		}
		p.UpdatedAt = now
		imported = append(imported, &p)
	}
	return imported, nil
}

func cloneMap(m map[string]string) map[string]string {
	if m == nil {
		return nil
	}
	c := make(map[string]string, len(m))
	for k, v := range m {
		c[k] = v
	}
	return c
}
