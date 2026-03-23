package ui

import (
	g "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

// MaterialIcon renders a Google Material Symbols Outlined icon.
func MaterialIcon(name string, sizeClass string) g.Node {
	return Span(
		Class("material-symbols-outlined "+sizeClass),
		g.Text(name),
	)
}

// PageHeader renders the top navigation bar shared across main pages.
func PageHeader(path string) g.Node {
	return Header(
		Class("flex items-center justify-between border-b border-border-light px-8 h-16 shrink-0"),
		// Left: path display
		Div(
			Class("flex items-center gap-3"),
			Div(
				Class("flex items-center gap-2 text-text-muted text-sm tracking-[-0.01em]"),
				MaterialIcon("folder", "text-[18px]"),
				Span(g.Attr("id", "header-path"), g.Text(path)),
			),
			Button(
				Class("flex items-center text-text-muted hover:text-text-main transition-colors p-1 rounded-sm hover:bg-surface-light"),
				g.Attr("title", "Change Directory"),
				MaterialIcon("folder_open", "text-[18px]"),
			),
		),
		// Right: controls
		Div(
			Class("flex items-center gap-6"),
			// Media Mode Toggle
			A(
				Class("flex items-center gap-3 relative group hover:opacity-80 transition-opacity"),
				Href("/"),
				Div(
					Class("flex items-center gap-2"),
					Span(Class("text-xs font-medium text-text-muted select-none"), g.Text("Media Mode")),
					MediaToggle(),
				),
			),
			// Settings link
			A(
				Class("text-text-muted hover:text-text-main transition-colors p-2 rounded-sm hover:bg-surface-light flex items-center"),
				Href("/settings"),
				MaterialIcon("settings", "text-[20px]"),
			),
			// Sort button
			A(
				Class("bg-accent-dark hover:bg-black text-white text-xs font-medium h-8 px-5 rounded-sm transition-colors flex items-center gap-2"),
				Href("/processing"),
				MaterialIcon("play_arrow", "text-[16px]"),
				g.Text("Sort"),
			),
		),
	)
}

// MediaToggle renders the media mode toggle switch.
func MediaToggle() g.Node {
	return Div(
		Class("relative inline-block w-8 align-middle select-none transition duration-200 ease-in"),
		Input(
			Type("checkbox"),
			g.Attr("checked", ""),
			Class("toggle-checkbox absolute block w-4 h-4 rounded-full bg-white border-2 border-border-light appearance-none cursor-pointer right-4 checked:right-0 transition-all duration-200"),
			ID("media-mode-toggle"),
			Name("toggle"),
		),
		Label(
			Class("toggle-label block overflow-hidden h-4 rounded-full bg-border-light cursor-pointer transition-colors duration-200"),
			g.Attr("for", "media-mode-toggle"),
		),
	)
}

// FileRow renders a single file entry row (used in the "Current State" pane).
func FileRow(name string, sizeStr string) g.Node {
	return Div(
		Class("flex items-center justify-between h-8 px-4 rounded-sm hover:bg-surface-light cursor-pointer group transition-colors"),
		Div(
			Class("flex items-center gap-3"),
			Span(Class("material-symbols-outlined text-[18px] text-text-muted group-hover:text-text-main transition-colors"), g.Text("description")),
			Span(Class("text-sm text-text-main"), g.Text(name)),
		),
		Span(Class("text-xs text-text-muted"), g.Text(sizeStr)),
	)
}

// TreeFolder renders a folder node in the proposed-structure tree.
func TreeFolder(name string, isRoot bool, children ...g.Node) g.Node {
	rootClass := ""
	if isRoot {
		rootClass = "mt-2"
	}
	return Div(
		Class(rootClass),
		Div(
			Class("flex items-center gap-3 h-8 px-4 rounded-sm hover:bg-surface-light cursor-pointer group transition-colors"),
			Span(Class("material-symbols-outlined text-[18px] text-accent-dark"), g.Text("folder")),
			Span(Class("text-sm font-semibold text-text-main"), g.Text(name)),
		),
		Div(
			Class("ml-9 relative"),
			Div(Class("tree-line")),
			g.Group(children),
		),
	)
}

// TreeFile renders a file node in the proposed-structure tree.
func TreeFile(name string, sizeStr string) g.Node {
	return Div(
		Class("flex items-center justify-between h-8 px-4 rounded-sm hover:bg-surface-light cursor-pointer group transition-colors relative"),
		Div(Class("tree-branch")),
		Div(
			Class("flex items-center gap-3"),
			Span(Class("material-symbols-outlined text-[18px] text-text-muted group-hover:text-text-main transition-colors"), g.Text("description")),
			Span(Class("text-sm text-text-main"), g.Text(name)),
		),
		Span(Class("text-xs text-text-muted"), g.Text(sizeStr)),
	)
}

// CommandBar renders the bottom terminal-style command preview bar.
func CommandBar(targetDir string) g.Node {
	return Footer(
		Class("h-16 shrink-0 border-t border-border-light bg-surface-light flex items-center px-8"),
		Div(
			Class("flex items-center gap-3 text-text-muted w-full"),
			MaterialIcon("terminal", "text-[16px]"),
			Div(
				g.Attr("id", "command-preview"),
				Class("mono-text text-[13px] flex-1 truncate text-accent-dark"),
				g.Text("file-sort -t "+targetDir),
			),
			Button(
				Class("text-text-muted hover:text-text-main transition-colors p-1 rounded-sm hover:bg-border-light"),
				g.Attr("title", "Copy Command"),
				MaterialIcon("content_copy", "text-[16px]"),
			),
		),
	)
}
