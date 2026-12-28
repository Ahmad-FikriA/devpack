package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/charmbracelet/huh"
)

type brewInstall struct {
	pkg  string
	cask bool
}

func missingTools(pack Pack) []Tool {
	var missing []Tool
	for _, tool := range pack.Tools {
		if !isToolInstalled(tool) {
			missing = append(missing, tool)
		}
	}
	return missing
}

func installPack() {
	options := make([]huh.Option[int], 0, len(packs)+1)
	for i, pack := range packs {
		missing := missingTools(pack)
		label := fmt.Sprintf("%s  (%d missing)", pack.Name, len(missing))
		if len(missing) == 0 {
			label = fmt.Sprintf("%s  (all installed)", pack.Name)
		}
		options = append(options, huh.NewOption(label, i))
	}
	options = append(options, huh.NewOption("Back", -1))

	var packIndex int
	packForm := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[int]().
				Title("Choose a pack to set up").
				Options(options...).
				Value(&packIndex),
		),
	).WithTheme(devpackTheme())

	if err := packForm.Run(); err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return
		}
		fmt.Println(errTextStyle.Render(fmt.Sprintf("Selection error: %v", err)))
		return
	}
	if packIndex == -1 {
		return
	}

	selected := packs[packIndex]
	missing := missingTools(selected)
	if len(missing) == 0 {
		fmt.Println(okTextStyle.Render(fmt.Sprintf("\nEverything in %s is already installed.", selected.Name)))
		return
	}

	toolOptions := make([]huh.Option[int], 0, len(missing))
	for i, tool := range missing {
		label := fmt.Sprintf("%s  [brew install %s]", tool.Name, tool.BrewPackage)
		if tool.Cask {
			label = fmt.Sprintf("%s  [brew install --cask %s]", tool.Name, tool.BrewPackage)
		}
		toolOptions = append(toolOptions, huh.NewOption(label, i).Selected(true))
	}

	var chosenIndexes []int
	toolForm := huh.NewForm(
		huh.NewGroup(
			huh.NewMultiSelect[int]().
				Title(fmt.Sprintf("Select tools to install from %s", selected.Name)).
				Description("Space to toggle · Enter to confirm").
				Options(toolOptions...).
				Value(&chosenIndexes),
		),
	).WithTheme(devpackTheme())

	if err := toolForm.Run(); err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			fmt.Println(dimTextStyle.Render("Cancelled."))
			return
		}
		fmt.Println(errTextStyle.Render(fmt.Sprintf("Selection error: %v", err)))
		return
	}
	if len(chosenIndexes) == 0 {
		fmt.Println(dimTextStyle.Render("No tools selected."))
		return
	}

	chosen := make([]Tool, 0, len(chosenIndexes))
	for _, idx := range chosenIndexes {
		chosen = append(chosen, missing[idx])
	}

	installTools(selected.Name, chosen, false, false, true)
}

func installSelectedPack(selected Pack, dryRun bool, autoYes bool) {
	fmt.Println("\n" + dimTextStyle.Render(fmt.Sprintf("Checking %s...", selected.Name)))
	missing := missingTools(selected)
	if len(missing) == 0 {
		fmt.Println(okTextStyle.Render(fmt.Sprintf("Everything in %s is already installed.", selected.Name)))
		return
	}
	installTools(selected.Name, missing, dryRun, autoYes, false)
}

func installTools(packName string, tools []Tool, dryRun bool, autoYes bool, useTUI bool) {
	// Deduplicate packages (e.g., node and npm share BrewPackage "node").
	seen := make(map[brewInstall]bool)
	var queue []brewInstall
	var planLines []string
	planLines = append(planLines, sectionTitleStyle.Render(fmt.Sprintf("INSTALL PLAN · %s", packName)))
	planLines = append(planLines, "")

	for _, tool := range tools {
		item := brewInstall{pkg: tool.BrewPackage, cask: tool.Cask}
		if seen[item] {
			continue
		}
		seen[item] = true
		queue = append(queue, item)

		if item.cask {
			planLines = append(planLines, fmt.Sprintf("  %s", dimTextStyle.Render(fmt.Sprintf("brew install --cask %s", item.pkg))))
		} else {
			planLines = append(planLines, fmt.Sprintf("  %s", dimTextStyle.Render(fmt.Sprintf("brew install %s", item.pkg))))
		}
	}

	fmt.Println(cardStyle.Render(strings.Join(planLines, "\n")))

	if dryRun {
		fmt.Println(warnTextStyle.Render("\n[Dry run] No packages were installed."))
		return
	}

	if runtime.GOOS != "darwin" {
		fmt.Println(warnTextStyle.Render("\nAutomatic install currently uses Homebrew on macOS."))
		return
	}
	if _, err := exec.LookPath("brew"); err != nil {
		fmt.Println(errTextStyle.Render("\nHomebrew is not installed. Install it first from https://brew.sh"))
		return
	}

	if !autoYes {
		if useTUI {
			var confirmed bool
			confirmForm := huh.NewForm(
				huh.NewGroup(
					huh.NewConfirm().
						Title(fmt.Sprintf("Run %d Homebrew install(s) now?", len(queue))).
						Affirmative("Install").
						Negative("Cancel").
						Value(&confirmed),
				),
			).WithTheme(devpackTheme())

			if err := confirmForm.Run(); err != nil || !confirmed {
				fmt.Println(dimTextStyle.Render("Cancelled."))
				return
			}
		} else {
			confirm := strings.ToLower(prompt("\nRun these installs now? [y/N]: "))
			if confirm != "y" && confirm != "yes" {
				fmt.Println(dimTextStyle.Render("Cancelled."))
				return
			}
		}
	}

	var installed []string
	var failed []string
	installedCask := false

	for _, item := range queue {
		args := []string{"install"}
		if item.cask {
			args = append(args, "--cask")
		}
		args = append(args, item.pkg)

		fmt.Printf("\n%s\n", sectionTitleStyle.Render(fmt.Sprintf("Running: brew %s", strings.Join(args, " "))))
		cmd := exec.Command("brew", args...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Stdin = os.Stdin
		if err := cmd.Run(); err != nil {
			fmt.Println(errTextStyle.Render(fmt.Sprintf("Failed to install %s: %v", item.pkg, err)))
			failed = append(failed, item.pkg)
		} else {
			fmt.Println(okTextStyle.Render(fmt.Sprintf("Installed %s", item.pkg)))
			installed = append(installed, item.pkg)
			if item.cask {
				installedCask = true
			}
		}
	}

	printInstallSummary(packName, installed, failed, installedCask)
}

func printInstallSummary(packName string, installed []string, failed []string, installedCask bool) {
	var lines []string
	lines = append(lines, sectionTitleStyle.Render("INSTALL SUMMARY"))
	lines = append(lines, "")

	for _, pkg := range installed {
		lines = append(lines, fmt.Sprintf("%s %s", okBadgeStyle.Render("OK"), pkg))
	}
	for _, pkg := range failed {
		lines = append(lines, fmt.Sprintf("%s %s", missBadgeStyle.Render("FAILED"), pkg))
	}

	lines = append(lines, "")
	result := fmt.Sprintf("%d installed · %d failed", len(installed), len(failed))
	if len(failed) == 0 {
		lines = append(lines, okTextStyle.Render(result))
	} else {
		lines = append(lines, warnTextStyle.Render(result))
		lines = append(lines, dimTextStyle.Render(fmt.Sprintf("Retry: devpack install %q", packName)))
	}
	if installedCask {
		lines = append(lines, dimTextStyle.Render("Open newly installed GUI apps once (or restart terminal) for PATH updates."))
	}

	box := summaryBoxOkStyle
	if len(failed) > 0 {
		box = summaryBoxWarnStyle
	}
	fmt.Println(box.Render(strings.Join(lines, "\n")))
}
