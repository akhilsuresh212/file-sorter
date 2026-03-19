package config

var DefaultConfig = Config{
	SortOptions: []SortOption{
		{
			Directory: "Images",
			Include: &FilterOpts{
				Extensions: []string{".jpg", ".jpeg", ".png", ".gif", ".webp", ".svg", ".bmp", ".tiff"},
				Filename:   []string{"image", "photo", "screenshot"},
			},
		},
		{
			Directory: "Documents",
			Include: &FilterOpts{
				Extensions: []string{".pdf", ".doc", ".docx", ".txt", ".rtf", ".odt", ".xls", ".xlsx", ".ppt", ".pptx", ".csv", ".md"},
				Filename:   []string{"document", "report", "notes"},
			},
		},
		{
			Directory: "Videos",
			Include: &FilterOpts{
				Extensions: []string{".mp4", ".avi", ".mkv", ".mov", ".wmv", ".flv", ".webm", ".m4v"},
				Filename:   []string{"video", "movie", "recording", "2160p", "1080p", "720p", "4K", "BRRip", "DVDRip", "YTS"},
			},
		},
		{
			Directory: "Music",
			Include: &FilterOpts{
				Extensions: []string{".mp3", ".wav", ".flac", ".aac", ".ogg", ".m4a"},
				Filename:   []string{"song", "music", "track"},
			},
		},
		{
			Directory: "Archives",
			Include: &FilterOpts{
				Extensions: []string{".zip", ".rar", ".7z", ".tar", ".gz", ".bz2"},
				Filename:   []string{"archive", "backup"},
			},
		},
		{
			Directory: "Applications",
			Include: &FilterOpts{
				Extensions: []string{".exe", ".msi", ".crx", ".app", ".dmg"},
				Filename:   []string{"Setup", "Installer", "win64", "x64", "windows", "win", "linux", "macos", "DaVinci", "Windsurf", "Postman", "Todoist", "VSCode", "dbeaver", "postgresql", "EpicInstaller", "Firefox", "GenshinImpact", "Microsoft Copilot Installer", "bruno", "audacity", "vlc"},
			},
		},
		{
			Directory: "Fonts",
			Include: &FilterOpts{
				Extensions: []string{".ttf", ".otf", ".woff", ".woff2"},
			},
		},
		{
			Directory: "Design",
			Include: &FilterOpts{
				Extensions: []string{".psd", ".ai", ".sketch", ".fig"},
				Filename:   []string{"poster", "design"},
			},
		},
		{
			Directory: "System",
			Include: &FilterOpts{
				Extensions: []string{".reg", ".ini", ".json", ".bat", ".cmd"},
				Filename:   []string{"settings", "config"},
			},
		},
		{
			Directory: "Scripts",
			Include: &FilterOpts{
				Extensions: []string{".py", ".sh", ".js", ".ts"},
			},
		},
	},
	Global: &GlobalOpts{
		Exclude: &FilterOpts{
			Extensions: []string{".gitignore"},
			Filename:   []string{".gitignore", "node_modules", ".git", "dist"},
		},
	},
}
