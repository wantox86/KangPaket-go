package widget

import (
	"encoding/json"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	fynewidget "fyne.io/fyne/v2/widget"
)

// JsonViewer menampilkan JSON dengan syntax highlighting menggunakan widget.RichText.
// Key → primary (biru), string → success (hijau), number → warning (oranye),
// boolean/null → error (merah/aksen), punctuation → foreground.
type JsonViewer struct {
	fynewidget.BaseWidget

	content  string
	maxBytes int

	richText *fynewidget.RichText
	scroll   *container.Scroll
}

// NewJsonViewer membuat JsonViewer baru dengan batas ukuran maxMB megabyte.
func NewJsonViewer(maxMB int) *JsonViewer {
	v := &JsonViewer{
		maxBytes: maxMB * 1024 * 1024,
	}
	v.richText = fynewidget.NewRichText()
	v.richText.Wrapping = fyne.TextWrapOff
	v.scroll = container.NewVScroll(v.richText)
	v.ExtendBaseWidget(v)
	return v
}

// CreateRenderer implements fyne.Widget.
func (v *JsonViewer) CreateRenderer() fyne.WidgetRenderer {
	return fynewidget.NewSimpleRenderer(v.scroll)
}

// SetContent menerima string JSON, mem-pretty-print, lalu menampilkan dengan warna.
func (v *JsonViewer) SetContent(jsonStr string) {
	v.content = jsonStr
	v.richText.Segments = tokenizeJSON(jsonStr)
	v.richText.Refresh()
	v.Refresh()
}

// SetRaw menampilkan teks apa adanya tanpa parsing JSON (bypass tokenizer).
func (v *JsonViewer) SetRaw(raw string) {
	v.content = raw
	v.richText.Segments = []fynewidget.RichTextSegment{
		&fynewidget.TextSegment{
			Text: raw,
			Style: fynewidget.RichTextStyle{
				Inline:    true,
				TextStyle: fyne.TextStyle{Monospace: true},
			},
		},
	}
	v.richText.Refresh()
	v.Refresh()
}

// tokenizeJSON mem-parse JSON string dan menghasilkan slice RichTextSegment berwarna.
// Input di-pretty-print dulu agar indentasi konsisten.
func tokenizeJSON(input string) []fynewidget.RichTextSegment {
	if strings.TrimSpace(input) == "" {
		return nil
	}

	// Pretty-print agar format konsisten
	var raw interface{}
	if err := json.Unmarshal([]byte(input), &raw); err != nil {
		// Bukan JSON valid — tampil sebagai plain text
		return []fynewidget.RichTextSegment{
			&fynewidget.TextSegment{
				Text: input,
				Style: fynewidget.RichTextStyle{
					Inline:    true,
					TextStyle: fyne.TextStyle{Monospace: true},
				},
			},
		}
	}

	pretty, err := json.MarshalIndent(raw, "", "  ")
	if err != nil {
		return nil
	}
	text := string(pretty)

	var segments []fynewidget.RichTextSegment
	i, n := 0, len(text)

	monoStyle := func(colorName fyne.ThemeColorName) fynewidget.RichTextStyle {
		return fynewidget.RichTextStyle{
			Inline:    true,
			ColorName: colorName,
			TextStyle: fyne.TextStyle{Monospace: true},
		}
	}
	plainStyle := monoStyle("")

	for i < n {
		c := text[i]

		// --- Whitespace (spasi, tab, newline) ---
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' {
			j := i + 1
			for j < n && (text[j] == ' ' || text[j] == '\t' || text[j] == '\n' || text[j] == '\r') {
				j++
			}
			segments = append(segments, &fynewidget.TextSegment{Text: text[i:j], Style: plainStyle})
			i = j
			continue
		}

		// --- String ---
		if c == '"' {
			j := i + 1
			for j < n {
				if text[j] == '\\' {
					j += 2
					continue
				}
				if text[j] == '"' {
					j++
					break
				}
				j++
			}
			str := text[i:j]

			// Lihat ke depan: apakah diikuti ':' (berarti key)?
			k := j
			for k < n && (text[k] == ' ' || text[k] == '\t') {
				k++
			}
			var colorName fyne.ThemeColorName
			if k < n && text[k] == ':' {
				colorName = theme.ColorNamePrimary // key → biru/cyan
			} else {
				colorName = theme.ColorNameSuccess // string value → hijau
			}

			segments = append(segments, &fynewidget.TextSegment{Text: str, Style: monoStyle(colorName)})
			i = j
			continue
		}

		// --- Number ---
		if c == '-' || (c >= '0' && c <= '9') {
			j := i
			if text[j] == '-' {
				j++
			}
			for j < n {
				ch := text[j]
				if (ch >= '0' && ch <= '9') || ch == '.' || ch == 'e' || ch == 'E' || ch == '+' || ch == '-' {
					j++
				} else {
					break
				}
			}
			segments = append(segments, &fynewidget.TextSegment{Text: text[i:j], Style: monoStyle(theme.ColorNameWarning)})
			i = j
			continue
		}

		// --- Keyword: true, false, null ---
		if newI, color, ok := matchJSONKeyword(text, i); ok {
			segments = append(segments, &fynewidget.TextSegment{Text: text[i:newI], Style: monoStyle(color)})
			i = newI
			continue
		}

		// --- Punctuation: { } [ ] , : ---
		segments = append(segments, &fynewidget.TextSegment{Text: string(c), Style: plainStyle})
		i++
	}

	return segments
}

// matchJSONKeyword mencocokkan keyword JSON (true/false/null) pada posisi pos.
func matchJSONKeyword(text string, pos int) (newPos int, colorName fyne.ThemeColorName, matched bool) {
	rest := text[pos:]
	switch {
	case strings.HasPrefix(rest, "true"):
		return pos + 4, theme.ColorNameError, true
	case strings.HasPrefix(rest, "false"):
		return pos + 5, theme.ColorNameError, true
	case strings.HasPrefix(rest, "null"):
		return pos + 4, theme.ColorNameError, true
	}
	return pos, "", false
}
