package admin

import (
	"fmt"
	"html/template"
)

// iconPaths are the panel's line icons (24×24 grid, drawn with the current
// text colour). Inline SVG: no icon font or extra request needed.
var iconPaths = map[string]string{
	"home":     `<path d="M3 13h7V4H3zM14 20h7v-9h-7zM14 4v3h7V4zM3 20h7v-3H3z"/>`,
	"orders":   `<path d="M6 3h12v18l-3-2-3 2-3-2-3 2zM9 8h6M9 12h6"/>`,
	"products": `<path d="M12 3l8 4.5v9L12 21l-8-4.5v-9zM4 7.5l8 4.5 8-4.5M12 12v9"/>`,
	"tag":      `<path d="M3 12V4a1 1 0 0 1 1-1h8l9 9-9 9zM7.5 7.5h.01"/>`,
	"settings": `<path d="M4 7h9M17 7h3M4 17h3M11 17h9"/><circle cx="15" cy="7" r="2"/><circle cx="9" cy="17" r="2"/>`,
	"store":    `<path d="M4 10v10h16V10M3 10l2-6h14l2 6zM10 20v-6h4v6"/>`,
	"external": `<path d="M14 4h6v6M20 4l-9 9M18 14v6H4V6h6"/>`,
	"logout":   `<path d="M10 4H4v16h6M15 8l4 4-4 4M19 12H9"/>`,
	"back":     `<path d="M19 12H5M11 6l-6 6 6 6"/>`,
	"next":     `<path d="M9 6l6 6-6 6"/>`,
	"down":     `<path d="M6 9l6 6 6-6"/>`,
	"plus":     `<path d="M12 5v14M5 12h14"/>`,
	"close":    `<path d="M6 6l12 12M18 6L6 18"/>`,
	"check":    `<path d="M5 12.5l4.5 4.5L19 7.5"/>`,
	"edit":     `<path d="M4 20h4L19 9l-4-4L4 16zM13 7l4 4"/>`,
	"trash":    `<path d="M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13M10 11v5M14 11v5"/>`,
	"archive":  `<path d="M3 4h18v5H3zM5 9v11h14V9M10 13h4"/>`,
	"restore":  `<path d="M4 9h10a6 6 0 0 1 0 12H8M8 5L4 9l4 4"/>`,
	"camera":   `<path d="M4 7h4l1.5-3h5L16 7h4v13H4z"/><circle cx="12" cy="13" r="3.5"/>`,
	"chat":     `<path d="M4 4h16v12H10l-5 4v-4H4z"/>`,
	"truck":    `<path d="M2 6h12v11H2zM14 10h4l4 4v3h-8"/><circle cx="7" cy="18" r="2"/><circle cx="17.5" cy="18" r="2"/>`,
	"layers":   `<path d="M12 3l9 5-9 5-9-5zM3 13l9 5 9-5"/>`,
	"download": `<path d="M12 4v11M7 10.5l5 5 5-5M5 20h14"/>`,
	"eye":      `<path d="M2 12s3.5-6.5 10-6.5S22 12 22 12s-3.5 6.5-10 6.5S2 12 2 12z"/><circle cx="12" cy="12" r="2.8"/>`,
	"search":   `<circle cx="11" cy="11" r="6.5"/><path d="M16 16l4.5 4.5"/>`,
	"alert":    `<path d="M12 3.5L22 20H2zM12 10v4M12 17h.01"/>`,
	"bell":     `<path d="M6 16V11a6 6 0 0 1 12 0v5l2 2H4zM10 21h4"/>`,
}

// icon renders a decorative icon; the text next to it carries the meaning.
// An unknown name is an error, so a typo shows up in the page tests.
func icon(name string) (template.HTML, error) {
	p, ok := iconPaths[name]
	if !ok {
		return "", fmt.Errorf("unknown icon %q", name)
	}
	return template.HTML(`<svg class="ico" viewBox="0 0 24 24" aria-hidden="true">` + p + `</svg>`), nil
}
