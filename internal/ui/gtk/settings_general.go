package gtkui

// Settings → General: minimize to tray, language, font size, and the GSK
// renderer (applies after a restart).

import (
	"slices"
	"strings"

	"github.com/diamondburned/gotk4/pkg/gtk/v4"

	"github.com/evertonbazu/whats4/internal/i18n"
	"github.com/evertonbazu/whats4/internal/model"
	"github.com/evertonbazu/whats4/internal/view"
)

func newSettingsGeneral(sc *settingsCtx) gtk.Widgetter {
	col := newSettingsColumn("settings-general")
	sc.build(col, settingsGeneralRows(sc.Host))
	return col
}

func settingsGeneralRows(*Host) []settingsRow {
	var rows []settingsRow
	rows = append(rows, settingsToggleRow("minimize-to-tray", i18n.T("Minimize to system tray"), i18n.Tf("Keep %s running when you close the window", appName),
		func(s model.Settings) bool { return s.MinimizeToTray },
		func(s *model.Settings, on bool) { s.MinimizeToTray = on }, settingsToggleOpts{}))

	langs := i18n.Languages()
	names := make([]string, len(langs))
	for i, l := range langs {
		names[i] = l.Name
	}
	scales := model.FontScales
	sizes := make([]string, len(scales))
	for i, p := range scales {
		sizes[i] = view.FontScaleLabel(p)
	}
	renderers := make([]string, len(view.Renderers))
	for i, r := range view.Renderers {
		renderers[i] = view.RendererLabel(r)
	}
	return append(rows,
		settingsDropdownRow("language", i18n.T("Language"), names,
			func(s model.Settings) int { return languageIndex(langs, s.Language) },
			func(s *model.Settings, i int) { s.Language = langs[i].Tag }), // always the code
		settingsDropdownRow("font-size", i18n.T("Font size"), sizes,
			func(s model.Settings) int { return slices.Index(scales, s.FontScale) },
			func(s *model.Settings, i int) { s.FontScale = scales[i] }),
		settingsTextRow(i18n.T("Use Ctrl + / - to increase or decrease font size")),
		settingsDropdownRow("renderer", i18n.T("Renderer"), renderers,
			func(s model.Settings) int { return slices.Index(view.Renderers, s.Renderer) },
			func(s *model.Settings, i int) { s.Renderer = view.Renderers[i] }),
		settingsTextRow(i18n.T("Applies after restart. The GSK_RENDERER environment variable overrides it."), "settings-row-desc"),
	)
}

// languageIndex is the entry of langs a saved language selects: a code or
// a display name in any letter case (i18n.Normalize); -1 for none.
func languageIndex(langs []i18n.Language, v string) int {
	tag := i18n.Normalize(v)
	return slices.IndexFunc(langs, func(l i18n.Language) bool {
		return tag != "" && (strings.EqualFold(l.Tag, tag) || strings.EqualFold(l.Name, tag))
	})
}
