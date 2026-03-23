package main

import (
	"file-sorter/internal/config"
	"file-sorter/internal/sorter"
	"file-sorter/server"
	"fmt"
	"os"
	"sort"
	"strings"

	flag "github.com/spf13/pflag"
)

// Console colors
const (
	colorReset  = "\033[0m"
	colorCyan   = "\033[36m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorGray   = "\033[90m"
	colorBold   = "\033[1m"
	colorRed    = "\033[31m"
)

// Config holds our parsed flags
type CLIOptions struct {
	Target   string
	Config   string
	DryRun   bool
	Override bool
	Init     bool
	Undo     string
	Help     bool
	List     bool
	UI       bool
	Media    bool
}

func printHelp() {
	title := colorBold + colorCyan + "File Sorter" + colorReset
	description := colorGray + "Organize your files automatically using configurable rules." + colorReset

	fmt.Printf("\n%s\n%s\n\n", title, description)
	fmt.Printf("%sUsage%s\n  file-sorter [options]\n\n", colorBold, colorReset)

	fmt.Printf("%sOptions%s\n", colorBold, colorReset)
	fmt.Printf("  %s-t, --target <dir>%s     Target directory to sort %s(default: .)%s\n", colorYellow, colorReset, colorGray, colorReset)
	fmt.Printf("  %s-c, --config <file>%s    Path to custom configuration file\n", colorYellow, colorReset)
	fmt.Printf("  %s-d, --dry-run%s          Preview changes without moving files\n", colorYellow, colorReset)
	fmt.Printf("  %s-o, --override%s         Override default config with custom config\n", colorYellow, colorReset)
	fmt.Printf("  %s-u, --undo [id]%s        Undo last transaction or specific ID\n", colorYellow, colorReset)
	fmt.Printf("  %s-l, --list%s             List all transactions\n", colorYellow, colorReset)
	fmt.Printf("  %s-i, --init%s             Generate a default configuration [JSON] in current directory\n", colorYellow, colorReset)
	fmt.Printf("  %s-U, --ui%s               Start the Web UI server\n", colorYellow, colorReset)
	fmt.Printf("  %s-h, --help%s             Show this help message\n", colorYellow, colorReset)

	fmt.Printf("\n%sExamples%s\n", colorBold, colorReset)
	fmt.Printf("  %sfile-sorter%s\n      Sort files in the current directory\n", colorGreen, colorReset)
	fmt.Printf("  %sfile-sorter -t ~/Downloads%s\n      Sort files inside Downloads folder\n", colorGreen, colorReset)
	fmt.Printf("  %sfile-sorter -u%s\n      Undo the last transaction\n", colorGreen, colorReset)
	fmt.Printf("  %sfile-sorter -u <id>%s\n      Undo a specific transaction by ID\n", colorGreen, colorReset)
	fmt.Printf("  %sfile-sorter --dry-run%s\n      Preview changes without moving files\n", colorGreen, colorReset)
	fmt.Printf("  %sfile-sorter -i%s\n      Generate a default configuration in current directory\n", colorGreen, colorReset)
}

func main() {

	opts := CLIOptions{}

	flag.StringVarP(&opts.Target, "target", "t", ".", "Target directory to sort")
	flag.StringVarP(&opts.Config, "config", "c", "", "Path to custom configuration file")
	flag.BoolVarP(&opts.DryRun, "dry-run", "d", false, "Preview changes without moving files")
	flag.BoolVarP(&opts.Override, "override", "o", false, "Override default config with custom config")
	flag.StringVarP(&opts.Undo, "undo", "u", "", "Undo last transaction or specific ID")
	flag.Lookup("undo").NoOptDefVal = "true"
	flag.BoolVarP(&opts.Init, "init", "i", false, "Generate a default configuration [JSON] in current directory")
	flag.BoolVarP(&opts.Help, "help", "h", false, "Show this help message")
	flag.BoolVarP(&opts.List, "list", "l", false, "List all transactions")
	flag.BoolVarP(&opts.UI, "ui", "U", false, "Start the Web UI server")
	flag.BoolVarP(&opts.Media, "media", "m", false, "Sort media files")

	flag.Usage = func() {
		printHelp()
	}

	flag.Parse()

	if opts.Media {

		fmt.Println("Sorting Media files")

		if err := sorter.SortMediaFiles(opts.Target, opts.DryRun); err != nil {
			fmt.Printf("%sError sorting media files: %v%s\n", colorRed, err, colorReset)
			os.Exit(1)
		}
		return
	}

	if opts.UI {
		if err := server.Start(8080, opts.Target); err != nil {
			fmt.Printf("%sError starting server: %v%s\n", colorRed, err, colorReset)
			os.Exit(1)
		}
		return
	}

	if opts.Init {
		err := config.GenerateDefaultConfig(opts.Target)
		if err != nil {
			fmt.Printf("%sError generating default config: %v%s\n", colorRed, err, colorReset)
			return
		}
		fmt.Printf("%sDefault config generated successfully at %s/config.json%s\n", colorGreen, opts.Target, colorReset)
		return
	}

	if opts.Help {
		printHelp()
		return
	}

	if opts.List {
		txs, err := sorter.ListAllTransactions(opts.Target)
		if err != nil {
			fmt.Printf("%sError listing transactions: %v%s\n", colorRed, err, colorReset)
			os.Exit(1)
		}

		if len(txs) == 0 {
			fmt.Printf("%sNo transactions found in %s%s\n", colorYellow, opts.Target, colorReset)
			return
		}

		// Sort by ID (chronological)
		sort.Slice(txs, func(i, j int) bool {
			return txs[i].ID < txs[j].ID
		})

		fmt.Printf("\n%s%-30s | %-25s | %-5s%s\n", colorBold, "TRANSACTION ID", "CREATED AT", "FILES", colorReset)
		fmt.Printf("%s%s%s\n", colorGray, strings.Repeat("-", 70), colorReset)
		for _, tx := range txs {
			fmt.Printf("%-30s | %-25s | %-5d\n", tx.ID, tx.CreatedAt, len(tx.Moves))
		}
		fmt.Println()
		return
	}

	// Helper to check if a flag was passed
	isFlagPassed := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "undo" {
			isFlagPassed = true
		}
	})

	if isFlagPassed {
		if err := sorter.Undo(opts.Target, opts.Undo, opts.DryRun); err != nil {
			fmt.Printf("%sError undoing transaction: %v%s\n", colorRed, err, colorReset)
			os.Exit(1)
		}
		return
	}

	// Load Configuration (Default or Custom)
	cfg := &config.DefaultConfig
	if opts.Config != "" {
		loadedCfg, err := config.LoadConfig(opts.Config)
		if err != nil {
			fmt.Printf("%sFailed to load custom config: %v%s\n", colorRed, err, colorReset)
			os.Exit(1)
		}
		if opts.Override {
			// Simply use the loaded config if requested to override
			cfg = loadedCfg
		} else {
			// Alternatively, merge it (similar to TS logic),
			// for now let's use the explicit custom config solely
			cfg = loadedCfg
		}
	}

	if err := sorter.SortFiles(cfg, opts.Target, opts.DryRun); err != nil {
		fmt.Printf("%sError sorting files: %v%s\n", colorRed, err, colorReset)
		os.Exit(1)
	}
}
