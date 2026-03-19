package main

import (
	"file-sorter/internal/config"
	"file-sorter/internal/sorter"
	"flag"
	"fmt"
	"os"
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
}

func printHelp() {
	title := colorBold + colorCyan + "File Sorter" + colorReset
	description := colorGray + "Organize your files automatically using configurable rules." + colorReset

	fmt.Printf("\n%s\n%s\n\n", title, description)
	fmt.Printf("%sUsage%s\n  file-sorter [options]\n\n", colorBold, colorReset)

	fmt.Printf("%sOptions%s\n", colorBold, colorReset)
	fmt.Printf("  %s-target <dir>%s     Target directory to sort %s(default: .)%s\n", colorYellow, colorReset, colorGray, colorReset)
	fmt.Printf("  %s-config <file>%s    Path to custom configuration file\n", colorYellow, colorReset)
	fmt.Printf("  %s-dry-run%s          Preview changes without moving files\n", colorYellow, colorReset)
	fmt.Printf("  %s-override%s         Override default config with custom config\n", colorYellow, colorReset)
	fmt.Printf("  %s-undo [id]%s            Undo last transaction or specific ID\n", colorYellow, colorReset)
	fmt.Printf("  %s-init%s             Generate a default configuration [JSON] in current directory\n", colorYellow, colorReset)
	fmt.Printf("  %s-help%s             Show this help message\n", colorYellow, colorReset)

	fmt.Printf("\n%sExamples%s\n", colorBold, colorReset)
	fmt.Printf("  %sfile-sorter%s\n      Sort files in the current directory\n", colorGreen, colorReset)
	fmt.Printf("  %sfile-sorter -t ~/Downloads%s\n      Sort files inside Downloads folder\n", colorGreen, colorReset)
	fmt.Printf("  %sfile-sorter -i%s\n      Generate a default configuration in current directory\n", colorGreen, colorReset)
}

func main() {

	opts := CLIOptions{}

	flag.StringVar(&opts.Target, "target", ".", "Target directory to sort")
	flag.StringVar(&opts.Config, "config", "", "Path to custom configuration file")
	flag.BoolVar(&opts.DryRun, "dry-run", false, "Preview changes without moving files")
	flag.BoolVar(&opts.Override, "override", false, "Override default config with custom config")
	flag.StringVar(&opts.Undo, "undo", "", "Undo last transaction or specific ID")
	flag.BoolVar(&opts.Init, "init", false, "Generate a default configuration [JSON] in current directory")
	flag.BoolVar(&opts.Help, "help", false, "Show this help message")

	flag.Usage = func() {
		printHelp()
	}

	flag.Parse()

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
