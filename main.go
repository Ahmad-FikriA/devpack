package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/huh"
)

var reader = bufio.NewReader(os.Stdin)

func main() {
	configPath := ""
	args := os.Args[1:]

	// Support optional leading --config <file> before any subcommand.
	if len(args) >= 2 && args[0] == "--config" {
		configPath = args[1]
		args = args[2:]
	} else if len(args) >= 1 && strings.HasPrefix(args[0], "--config=") {
		configPath = strings.TrimPrefix(args[0], "--config=")
		args = args[1:]
	}

	if err := loadPacks(configPath); err != nil {
		fmt.Println(errTextStyle.Render(fmt.Sprintf("Error loading packs: %v", err)))
		os.Exit(1)
	}

	if len(args) > 0 {
		runCommand(args[0], args[1:])
		return
	}

	fmt.Println(renderHeader())

	for {
		var action string
		form := huh.NewForm(
			huh.NewGroup(
				huh.NewSelect[string]().
					Title("What would you like to do?").
					Description("Arrow keys to move · Enter to select · Esc to quit").
					Options(
						huh.NewOption("Check System  (OS, Homebrew & versions)", "check"),
						huh.NewOption("Show All Packs", "list"),
						huh.NewOption("Setup / Install a Pack", "install"),
						huh.NewOption("Quit", "quit"),
					).
					Value(&action),
			),
		).WithTheme(devpackTheme())

		if err := form.Run(); err != nil {
			if errors.Is(err, huh.ErrUserAborted) {
				fmt.Println(dimTextStyle.Render("Bye!"))
				return
			}
			fmt.Println(errTextStyle.Render(fmt.Sprintf("Menu error: %v", err)))
			return
		}

		switch action {
		case "check":
			checkSystem()
		case "list":
			showPacks()
		case "install":
			installPack()
		case "quit":
			fmt.Println(dimTextStyle.Render("Bye!"))
			return
		}
		fmt.Println()
	}
}

func prompt(label string) string {
	fmt.Print(label)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}

func runCommand(cmd string, args []string) {
	switch cmd {
	case "check":
		checkSystem()
	case "list":
		showPacks()
	case "install":
		fs := flag.NewFlagSet("install", flag.ExitOnError)
		dryRun := fs.Bool("dry-run", false, "preview installs without running brew")
		autoYes := fs.Bool("yes", false, "skip confirmation prompt")
		_ = fs.Parse(args)

		if fs.NArg() == 0 {
			fmt.Println("Usage: devpack install [--dry-run] [--yes] <pack>")
			os.Exit(1)
		}
		query := strings.Join(fs.Args(), " ")
		pack, ok := findPack(query)
		if !ok {
			fmt.Println(errTextStyle.Render(fmt.Sprintf("Pack %q not found. Run 'devpack list' to see available packs.", query)))
			os.Exit(1)
		}
		installSelectedPack(pack, *dryRun, *autoYes)
	case "help", "-h", "--help":
		fmt.Println("Usage:")
		fmt.Println("  devpack [--config file.json]                  Launch interactive menu")
		fmt.Println("  devpack [--config file.json] check            Check OS, Homebrew, and installed tools")
		fmt.Println("  devpack [--config file.json] list             Show all packs and tool status")
		fmt.Println("  devpack [--config file.json] install [--dry-run] [--yes] <pack>")
	default:
		fmt.Println(errTextStyle.Render(fmt.Sprintf("Unknown command: %s", cmd)))
		fmt.Println("Use: check | list | install | help")
		os.Exit(1)
	}
}
