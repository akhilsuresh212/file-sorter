package ui

import (
	g "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

// IndexPage renders the main file sorter dashboard.
func IndexPage() g.Node {
	return PageLayout(
		"Notion-Style File Sorter",
		"bg-background-light dark:bg-background-dark text-text-main h-screen flex flex-col overflow-hidden",
		PageHeader("~/Downloads"),
		// Main content area
		Main(
			Class("flex-1 flex overflow-hidden"),
			// Left pane: Current State
			Section(
				Class("flex-1 border-r border-border-light flex flex-col bg-background-light"),
				Div(
					Class("px-8 py-4 border-b border-border-light shrink-0 flex justify-between items-center bg-surface-light/50"),
					H2(Class("text-sm font-semibold tracking-[-0.02em] text-text-main"), g.Text("Current State")),
					Span(Class("text-xs text-text-muted"), g.Attr("id", "file-count")),
				),
				Div(
					Class("flex-1 overflow-y-auto p-4 space-y-1"),
					g.Attr("id", "raw-files-list"),
				),
			),
			// Right pane: Proposed Structure
			Section(
				Class("flex-1 flex flex-col bg-background-light"),
				Div(
					Class("px-8 py-4 border-b border-border-light shrink-0 flex justify-between items-center bg-surface-light/50"),
					H2(Class("text-sm font-semibold tracking-[-0.02em] text-text-main"), g.Text("Proposed Structure")),
					Span(Class("text-xs text-primary font-medium bg-primary/10 px-2 py-0.5 rounded-sm"), g.Text("AI Generated")),
				),
				Div(
					Class("flex-1 overflow-y-auto p-4 space-y-1"),
					g.Attr("id", "proposed-tree"),
				),
			),
		),
		CommandBar(),
		// Client-side JavaScript for fetching and rendering preview data
		indexScript(),
	)
}

// indexScript returns the <script> block for the index page client-side logic.
func indexScript() g.Node {
	return Script(g.Raw(`
	function formatBytes(bytes) {
		if (bytes === 0) return '0 Bytes';
		const k = 1024, sizes = ['Bytes', 'KB', 'MB', 'GB', 'TB'];
		const i = Math.floor(Math.log(bytes) / Math.log(k));
		return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i];
	}

	function renderFolder(name, childrenHtml, isRoot) {
		return '' +
		'<div class="' + (isRoot ? 'mt-2' : '') + '">' +
			'<div class="flex items-center gap-3 h-8 px-4 rounded-sm hover:bg-surface-light cursor-pointer group transition-colors">' +
				'<span class="material-symbols-outlined text-[18px] text-accent-dark">folder</span>' +
				'<span class="text-sm font-semibold text-text-main">' + name + '</span>' +
			'</div>' +
			'<div class="ml-9 relative">' +
				'<div class="tree-line"></div>' +
				childrenHtml +
			'</div>' +
		'</div>';
	}

	function renderFile(name, size) {
		return '' +
		'<div class="flex items-center justify-between h-8 px-4 rounded-sm hover:bg-surface-light cursor-pointer group transition-colors relative">' +
			'<div class="tree-branch"></div>' +
			'<div class="flex items-center gap-3">' +
				'<span class="material-symbols-outlined text-[18px] text-text-muted group-hover:text-text-main transition-colors">description</span>' +
				'<span class="text-sm text-text-main">' + name + '</span>' +
			'</div>' +
			'<span class="text-xs text-text-muted">' + (size || '') + '</span>' +
		'</div>';
	}

	function renderNestedTree(node, isRoot) {
		isRoot = isRoot === undefined ? true : isRoot;
		var html = '';
		for (var key in node) {
			if (node[key] && typeof node[key].from === 'string') {
				html += renderFile(key, formatBytes(node[key].size || 0));
			} else {
				var childrenHtml = renderNestedTree(node[key], false);
				html += renderFolder(key, childrenHtml, isRoot);
			}
		}
		return html;
	}

	window.addEventListener('DOMContentLoaded', async () => {
		try {
			const res = await fetch('/api/preview', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ target: '.' })
			});
			const data = await res.json();

			const pathElem = document.getElementById('header-path');
			if (pathElem) pathElem.textContent = data.targetDir;

			const fileCount = document.getElementById('file-count');
			if (fileCount && data.currentFiles) fileCount.textContent = data.currentFiles.length + ' files';

			const rawList = document.getElementById('raw-files-list');
			if (rawList) {
				rawList.innerHTML = '';
				(data.currentFiles || []).forEach(f => {
					rawList.innerHTML +=
						'<div class="flex items-center justify-between h-8 px-4 rounded-sm hover:bg-surface-light cursor-pointer group transition-colors">' +
							'<div class="flex items-center gap-3">' +
								'<span class="material-symbols-outlined text-[18px] text-text-muted group-hover:text-text-main transition-colors">description</span>' +
								'<span class="text-sm text-text-main">' + f.name + '</span>' +
							'</div>' +
							'<span class="text-xs text-text-muted">' + formatBytes(f.size) + '</span>' +
						'</div>';
				});
			}

			const moves = data.moves || [];
			const proposedTree = document.getElementById('proposed-tree');
			if (proposedTree) {
				const treeData = {};
				moves.forEach(m => {
					let relTo = m.to.replace(data.targetDir, '');
					if (relTo.startsWith('/') || relTo.startsWith('\\')) relTo = relTo.substring(1);
					relTo = relTo.replace(/\\\\/g, '/');

					let fsize = 0;
					const found = (data.currentFiles || []).find(cf => cf.name === m.originalName);
					if (found) fsize = found.size;
					m.size = fsize;

					const parts = relTo.split('/');
					let current = treeData;
					for (let i = 0; i < parts.length - 1; i++) {
						if (!current[parts[i]]) current[parts[i]] = {};
						current = current[parts[i]];
					}
					current[parts[parts.length - 1]] = m;
				});
				proposedTree.innerHTML = renderNestedTree(treeData, true);
			}

			const cmdPreview = document.getElementById('command-preview');
			if (cmdPreview) {
				let bashStr = '<span class="text-primary font-medium">mkdir</span> ';
				const dirs = new Set();
				moves.forEach(m => {
					let relTo = m.to.replace(data.targetDir, '');
					if (relTo.startsWith('/') || relTo.startsWith('\\')) relTo = relTo.substring(1);
					relTo = relTo.replace(/\\\\/g, '/');
					let dir = relTo.substring(0, relTo.lastIndexOf('/'));
					if (dir) dirs.add('"' + dir + '"');
				});

				if (dirs.size > 0) {
					bashStr += Array.from(dirs).join(' ') + ' <span class="text-primary font-medium">&amp;&amp;</span> ';
				} else {
					bashStr = '';
				}

				let mvCmds = moves.map(m => {
					let relTo = m.to.replace(data.targetDir, '');
					if (relTo.startsWith('/') || relTo.startsWith('\\')) relTo = relTo.substring(1);
					relTo = relTo.replace(/\\\\/g, '/');
					return '<span class="text-primary font-medium">mv</span> "' + m.originalName + '" "' + relTo + '"';
				});

				bashStr += mvCmds.join(' <span class="text-primary font-medium">&amp;&amp;</span> ');
				if (!moves.length) bashStr = "echo 'No moves required'";

				cmdPreview.innerHTML = bashStr;
			}
		} catch (err) {
			console.error("Failed fetching preview data", err);
		}
	});
	`))
}

// SettingsPage renders the settings drawer page.
func SettingsPage() g.Node {
	return PageLayout(
		"Settings",
		"bg-background-light dark:bg-background-dark text-text-main h-screen overflow-hidden flex font-display relative",
		// Background scrim
		A(
			Href("/"),
			g.Attr("aria-hidden", "true"),
			Class("absolute inset-0 bg-black/20 z-10 cursor-pointer"),
		),
		// Main workspace mockup behind drawer
		Div(
			Class("flex-1 p-8 opacity-50 pointer-events-none"),
			H1(Class("text-2xl font-semibold mb-4 text-text-main"), g.Text("Main Workspace")),
			Div(
				Class("border border-border-light p-4 rounded-sm bg-white"),
				P(Class("text-text-muted text-sm"), g.Text("~/Downloads/Q4_Reports")),
			),
		),
		// Settings drawer
		Aside(
			Class("w-[400px] h-full bg-white border-l border-border-light z-20 flex flex-col fixed right-0 top-0 shadow-none"),
			// Drawer header
			Header(
				Class("px-6 py-4 border-b border-border-light flex items-center justify-between shrink-0"),
				H2(Class("text-[20px] font-semibold tracking-[-0.02em] text-text-main"), g.Text("Settings")),
				A(
					Href("/"),
					g.Attr("aria-label", "Close settings"),
					Class("text-text-muted hover:text-text-main transition-colors outline-none focus:ring-1 focus:ring-primary rounded-sm p-1 flex items-center justify-center"),
					MaterialIcon("close", "text-[20px]"),
				),
			),
			// Content
			Div(
				Class("flex-1 overflow-y-auto p-6 space-y-8"),
				// API Key section
				Section(
					Class("space-y-2"),
					Label(Class("block text-sm font-medium text-text-main"), g.Attr("for", "api-key"), g.Text("OpenAI API Key")),
					Div(
						Class("relative"),
						Input(
							Class("w-full h-[36px] px-3 py-2 bg-white border border-border-light rounded-sm text-sm text-text-main placeholder:text-text-muted focus:outline-none focus:border-primary focus:ring-0 hover:border-text-muted transition-colors font-mono"),
							ID("api-key"),
							g.Attr("placeholder", "sk-..."),
							Type("password"),
						),
					),
					P(Class("text-xs text-text-muted mt-1"), g.Text("Required for AI metadata fetching and intelligent sorting.")),
				),
				// Conflict Strategy section
				Section(
					Class("space-y-3"),
					H3(Class("text-sm font-medium text-text-main"), g.Text("File Conflict Behavior")),
					Div(
						Class("space-y-2"),
						radioOption("Skip", "skip", true),
						radioOption("Overwrite", "overwrite", false),
						radioOption("Rename", "rename", false),
					),
				),
				// About section
				Section(
					Class("pt-6 border-t border-border-light space-y-2"),
					H3(Class("text-sm font-medium text-text-main mb-3"), g.Text("About")),
					Div(
						Class("flex flex-col gap-2"),
						aboutLink("public", "Personal Portfolio", "#"),
						aboutLink("code", "GitHub Repository", "#"),
					),
				),
			),
			// Sticky footer
			Div(
				Class("p-6 border-t border-border-light bg-white shrink-0"),
				Button(
					Class("w-full h-[40px] bg-primary text-white text-sm font-medium rounded-sm hover:bg-primary/90 transition-colors focus:outline-none focus:ring-2 focus:ring-primary focus:ring-offset-2"),
					g.Text("Save Changes"),
				),
			),
		),
	)
}

func radioOption(label, value string, checked bool) g.Node {
	attrs := []g.Node{
		Class("w-4 h-4 border border-text-muted bg-white text-primary focus:ring-0 focus:ring-offset-0 focus:outline-none checked:border-primary bg-no-repeat bg-center appearance-none rounded-full cursor-pointer"),
		Name("conflict-strategy"),
		Type("radio"),
		g.Attr("value", value),
	}
	if checked {
		attrs = append(attrs, g.Attr("checked", ""))
	}
	return Label(
		Class("flex items-center gap-3 p-3 border border-border-light rounded-sm cursor-pointer hover:bg-background-light transition-colors group"),
		Input(attrs...),
		Span(Class("text-sm text-text-main group-hover:text-text-main"), g.Text(label)),
	)
}

func aboutLink(icon, text, href string) g.Node {
	return A(
		Class("text-[13px] text-text-muted hover:text-text-main hover:underline transition-colors w-fit flex items-center gap-1.5 focus:outline-none focus:ring-1 focus:ring-primary rounded-sm"),
		Href(href),
		MaterialIcon(icon, "text-[16px]"),
		g.Text(text),
	)
}

// ActiveProcessingPage renders the processing-in-progress page.
func ActiveProcessingPage() g.Node {
	return PageLayout(
		"Processing Media Files - File Sorter",
		"bg-background-light dark:bg-background-dark text-text-main antialiased min-h-screen flex items-center justify-center",
		Main(
			Class("flex flex-col items-center justify-center w-full max-w-2xl px-6 py-12 text-center"),
			Div(
				Class("block w-full flex flex-col items-center"),
				H1(Class("text-accent-dark text-[24px] font-semibold tracking-[-0.02em] mb-4"), g.Text("Processing Media Files...")),
				P(
					Class("font-mono text-[13px] text-text-muted mb-8"),
					g.Text("Fetching metadata for "),
					Span(Class("text-accent-dark"), g.Attr("id", "processing-filename"), g.Text("...")),
				),
				// Progress bar
				Div(
					Class("w-full max-w-[400px] h-1 bg-border-light rounded-sm overflow-hidden mb-6 relative"),
					Div(
						Class("h-full bg-accent-dark rounded-sm transition-all duration-300 ease-out"),
						g.Attr("id", "progress-bar"),
						g.Attr("style", "width: 0%"),
					),
				),
			),
			A(
				Class("text-[13px] text-text-muted hover:text-accent-dark hover:underline transition-colors focus:outline-none focus:ring-2 focus:ring-primary focus:ring-offset-2 focus:ring-offset-background-light rounded-sm px-2 py-1"),
				Href("/"),
				g.Text("Cancel operation"),
			),
		),
	)
}

// CompletionPage renders the sort completion page.
func CompletionPage() g.Node {
	return PageLayout(
		"Completion State - File Sorter",
		"bg-background-light",
		A(
			g.Attr("aria-label", "Click anywhere to return to workspace"),
			Class("fixed inset-0 flex flex-col items-center justify-center w-full h-full text-center focus:outline-none focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2 rounded-sm"),
			Href("/"),
			Div(
				Class("flex flex-col items-center max-w-md px-6"),
				// Success icon
				Div(
					Class("mb-6 flex items-center justify-center w-12 h-12 rounded-full bg-surface-light border border-border-light"),
					Span(
						g.Attr("aria-hidden", "true"),
						Class("material-symbols-outlined text-accent-dark text-2xl"),
						g.Text("check"),
					),
				),
				// Heading
				H1(
					Class("text-[24px] font-semibold tracking-[-0.02em] text-accent-dark mb-2"),
					g.Text("Directory sorted successfully."),
				),
				// Stats
				P(
					Class("text-[14px] text-text-muted mb-8 tracking-[-0.01em]"),
					g.Attr("id", "completion-stats"),
				),
				// TTL indicator
				P(
					Class("text-[13px] text-text-muted tracking-[-0.01em] animate-pulse"),
					g.Attr("aria-live", "polite"),
					g.Attr("id", "completion-ttl"),
					g.Text("Returning to workspace in 5..."),
				),
			),
		),
		completionScript(),
	)
}

func completionScript() g.Node {
	return Script(g.Raw(`
	(function() {
		let seconds = 5;
		const ttl = document.getElementById('completion-ttl');
		const timer = setInterval(() => {
			seconds--;
			if (ttl) ttl.textContent = 'Returning to workspace in ' + seconds + '...';
			if (seconds <= 0) {
				clearInterval(timer);
				window.location.href = '/';
			}
		}, 1000);
	})();
	`))
}
