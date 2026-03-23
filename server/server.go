package server

import (
	"fmt"
	"net/http"

	"file-sorter/server/api"
	"file-sorter/server/ui"

	"file-sorter/internal/sorter"

	g "maragu.dev/gomponents"
)

// renderPage is a helper that writes a gomponents Node as an HTTP response.
func renderPage(page g.Node) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := page.Render(w); err != nil {
			http.Error(w, "Failed to render page", http.StatusInternalServerError)
		}
	}
}

// Start launches the web UI server on the specified port.
func Start(port int, targetDir string) error {
	mux := http.NewServeMux()

	if targetDir == "" {
		// current directory
		targetDir = "."
	}

	fileInfo, err := sorter.GetFileInfo(targetDir)
	if err != nil {
		return err
	}

	// API routes
	mux.HandleFunc("/api/sort", api.HandleSort)
	mux.HandleFunc("/api/undo", api.HandleUndo)
	mux.HandleFunc("/api/transactions", api.HandleListTransactions)
	mux.HandleFunc("/api/config/init", api.HandleInitConfig)
	mux.HandleFunc("/api/preview", api.HandlePreview)

	// Page routes (server-rendered via gomponents)
	mux.HandleFunc("/", renderPage(ui.IndexPage(
		ui.IndexPageData{
			TargetDir:    targetDir,
			CurrentFiles: fileInfo,
			Moves:        []ui.MoveInstruction{},
		},
	)))
	mux.HandleFunc("/settings", renderPage(ui.SettingsPage()))
	mux.HandleFunc("/processing", renderPage(ui.ActiveProcessingPage()))
	mux.HandleFunc("/completion", renderPage(ui.CompletionPage()))

	addr := fmt.Sprintf(":%d", port)
	url := fmt.Sprintf("http://localhost:%d", port)

	fmt.Printf("\n\033[1m\033[36mFile Sorter Web UI\033[0m\n")
	fmt.Printf("  Server running at: \033[32m%s\033[0m\n", url)
	fmt.Printf("  Press Ctrl+C to stop.\n\n")

	return http.ListenAndServe(addr, mux)
}
