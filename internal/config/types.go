package config

type FilterOpts struct {
	Extensions []string `json:"extensions,omitempty"`
	Filename   []string `json:"filename,omitempty"`
}

type SortOption struct {
	Directory string      `json:"directory"`
	Include   *FilterOpts `json:"include,omitempty"`
	Exclude   *FilterOpts `json:"exclude,omitempty"`
}

type GlobalOpts struct {
	Exclude *FilterOpts `json:"exclude,omitempty"`
}

type Config struct {
	SortOptions []SortOption `json:"sortOptions"`
	Global      *GlobalOpts  `json:"global,omitempty"`
}

type WorkerData struct {
	Files     []string `json:"files"`
	Config    Config   `json:"config"`
	TargetDir string   `json:"targetDir"`
	DryRun    bool     `json:"dryRun"`
}

type WorkerResult struct {
	Moves  []FileMove `json:"moves"`
	Logs   []string   `json:"logs"`
	Errors []string   `json:"errors"`
}

type FileMove struct {
	From         string `json:"from"`
	To           string `json:"to"`
	OriginalName string `json:"originalName,omitempty"` // Helpful for logs
	Status       string `json:"status"`                 // "pending" | "done" | "failed"
	Error        string `json:"error,omitempty"`
}

type TransactionLog struct {
	ID        string     `json:"id"`
	Version   int        `json:"version"`
	Target    string     `json:"target"`
	CreatedAt string     `json:"createdAt"`
	Moves     []FileMove `json:"moves"`
}
