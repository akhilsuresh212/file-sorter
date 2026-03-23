package ui

import (
	g "maragu.dev/gomponents"
	c "maragu.dev/gomponents/components"
	. "maragu.dev/gomponents/html"
)

// TailwindConfig returns the inline tailwind configuration script for all pages.
func TailwindConfig() g.Node {
	return Script(g.Raw(`
	tailwind.config = {
		darkMode: "class",
		theme: {
			extend: {
				colors: {
					"primary": "#16439c",
					"background-light": "#ffffff",
					"background-dark": "#111621",
					"surface-light": "#f9f9f8",
					"border-light": "#eaeaea",
					"text-main": "#222222",
					"text-muted": "#8a8f98",
					"accent-dark": "#111111"
				},
				fontFamily: {
					"display": ["Inter", "sans-serif"],
					"mono": ["JetBrains Mono", "monospace"]
				},
				borderRadius: {
					"DEFAULT": "0.125rem",
					"sm": "0.25rem",
					"md": "0.375rem",
					"lg": "0.5rem",
					"xl": "0.75rem",
					"full": "9999px"
				},
			},
		},
	}
	`))
}

// BaseStyles returns the shared CSS styles used across all pages.
func BaseStyles() g.Node {
	return StyleEl(g.Raw(`
		body {
			font-family: 'Inter', sans-serif;
			background-color: #ffffff;
			color: #222222;
		}
		.mono-text {
			font-family: 'JetBrains Mono', monospace;
		}
		.tree-line {
			position: absolute;
			left: -12px;
			top: 0;
			bottom: 0;
			width: 1px;
			background-color: #eaeaea;
		}
		.tree-branch {
			position: absolute;
			left: -12px;
			top: 16px;
			width: 12px;
			height: 1px;
			background-color: #eaeaea;
		}
		.toggle-checkbox:checked {
			right: 0;
			border-color: #111111;
		}
		.toggle-checkbox:checked + .toggle-label {
			background-color: #111111;
		}
	`))
}

// PageLayout renders a full HTML5 page with shared head resources and the given body content.
func PageLayout(title string, bodyClass string, bodyChildren ...g.Node) g.Node {
	return c.HTML5(c.HTML5Props{
		Title:    title,
		Language: "en",
		Head: []g.Node{
			Meta(g.Attr("charset", "utf-8")),
			Meta(Name("viewport"), Content("width=device-width, initial-scale=1.0")),
			// Tailwind CSS
			Script(Src("https://cdn.tailwindcss.com?plugins=forms,container-queries")),
			// Google Fonts
			Link(Rel("stylesheet"), Href("https://fonts.googleapis.com/css2?family=Material+Symbols+Outlined:wght,FILL@100..700,0..1&display=swap")),
			Link(Rel("stylesheet"), Href("https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700&family=JetBrains+Mono:wght@400;500&display=swap")),
			// Tailwind config
			TailwindConfig(),
			// Base styles
			BaseStyles(),
		},
		Body: []g.Node{
			Class(bodyClass),
			g.Group(bodyChildren),
		},
	})
}
