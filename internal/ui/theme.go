package ui

import (
	"image/color"

	"kangpaket/internal/core"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// kangPaketTheme adalah wrapper theme yang memaksa variant dan ukuran font tertentu.
type kangPaketTheme struct {
	inner    fyne.Theme
	variant  fyne.ThemeVariant
	fontSize float32
}

func (t *kangPaketTheme) Color(n fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	return t.inner.Color(n, t.variant)
}

func (t *kangPaketTheme) Font(s fyne.TextStyle) fyne.Resource {
	return t.inner.Font(s)
}

func (t *kangPaketTheme) Icon(n fyne.ThemeIconName) fyne.Resource {
	return t.inner.Icon(n)
}

func (t *kangPaketTheme) Size(n fyne.ThemeSizeName) float32 {
	if n == theme.SizeNameText {
		return t.fontSize
	}
	return t.inner.Size(n)
}

// ApplyTheme menerapkan pengaturan theme dan font size ke app.
func ApplyTheme(a fyne.App, settings *core.Settings) {
	fontSize := float32(settings.FontSize)
	if fontSize <= 0 {
		fontSize = 13
	}

	if settings.Theme == "system" {
		// Untuk system theme: gunakan default Fyne tanpa override variant.
		// Tetap terapkan font size override.
		a.Settings().SetTheme(&kangPaketTheme{
			inner:    theme.DefaultTheme(),
			variant:  theme.VariantDark, // diabaikan karena system, tapi perlu default
			fontSize: fontSize,
		})
		return
	}

	var variant fyne.ThemeVariant
	if settings.Theme == "light" {
		variant = theme.VariantLight
	} else {
		variant = theme.VariantDark
	}

	a.Settings().SetTheme(&kangPaketTheme{
		inner:    theme.DefaultTheme(),
		variant:  variant,
		fontSize: fontSize,
	})
}
