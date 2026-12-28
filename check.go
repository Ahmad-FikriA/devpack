package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

func checkSystem() {
	var lines []string
	lines = append(lines, sectionTitleStyle.Render("SYSTEM CHECK"))
	lines = append(lines, fmt.Sprintf("%s  %s/%s",
		dimTextStyle.Render("OS / Arch:"),
		runtime.GOOS,
		runtime.GOARCH,
	))

	if brewPath, err := exec.LookPath("brew"); err != nil {
		lines = append(lines, fmt.Sprintf("%s  %s %s",
			dimTextStyle.Render("Homebrew :"),
			missBadgeStyle.Render("MISSING"),
			dimTextStyle.Render("install from https://brew.sh"),
		))
	} else {
		brewVersion := getToolVersion(brewPath, []string{"--version"})
		meta := brewPath
		if brewVersion != "" {
			meta = fmt.Sprintf("%s · %s", brewVersion, brewPath)
		}
		lines = append(lines, fmt.Sprintf("%s  %s %s",
			dimTextStyle.Render("Homebrew :"),
			okBadgeStyle.Render("OK"),
			dimTextStyle.Render(meta),
		))
	}

	lines = append(lines, "")
	seen := make(map[string]bool)
	installedCount := 0
	totalCount := 0
	for _, pack := range packs {
		for _, tool := range pack.Tools {
			if seen[tool.Binary] {
				continue
			}
			seen[tool.Binary] = true
			totalCount++
			row, ok := formatToolRow(tool)
			if ok {
				installedCount++
			}
			lines = append(lines, row)
		}
	}

	lines = append(lines, "")
	summary := fmt.Sprintf("%d of %d tools ready", installedCount, totalCount)
	if installedCount == totalCount {
		lines = append(lines, okTextStyle.Render(summary))
	} else {
		lines = append(lines, warnTextStyle.Render(summary))
	}

	fmt.Println(cardStyle.Render(strings.Join(lines, "\n")))
}

func showPacks() {
	fmt.Println("\n" + sectionTitleStyle.Render("AVAILABLE PACKS"))
	for i, pack := range packs {
		installed := 0
		var rows []string
		for _, tool := range pack.Tools {
			row, ok := formatToolRow(tool)
			if ok {
				installed++
			}
			rows = append(rows, row)
		}

		statusText := fmt.Sprintf("%d/%d ready", installed, len(pack.Tools))
		statusStyled := warnTextStyle.Render(statusText)
		if installed == len(pack.Tools) {
			statusStyled = okTextStyle.Render(statusText)
		}

		header := fmt.Sprintf("%s  %s", packTitleStyle.Render(fmt.Sprintf("%d. %s", i+1, pack.Name)), statusStyled)
		body := append([]string{header, ""}, rows...)
		fmt.Println(cardStyle.Render(strings.Join(body, "\n")))
	}
}

func isToolInstalled(tool Tool) bool {
	if _, err := exec.LookPath(tool.Binary); err == nil {
		return true
	}
	if tool.AppPath != "" {
		if _, err := os.Stat(tool.AppPath); err == nil {
			return true
		}
	}
	return false
}

func getToolVersion(binary string, args []string) string {
	if len(args) == 0 {
		return ""
	}
	out, err := exec.Command(binary, args...).Output()
	if err != nil {
		return ""
	}
	firstLine, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
	if len(firstLine) > 38 {
		firstLine = firstLine[:35] + "..."
	}
	return firstLine
}

func formatToolRow(tool Tool) (string, bool) {
	path, err := exec.LookPath(tool.Binary)
	if err == nil {
		detail := path
		if version := getToolVersion(path, tool.VersionArgs); version != "" {
			detail = version
		}
		return fmt.Sprintf("%s %s %s",
			okBadgeStyle.Render("OK"),
			toolNameStyle.Render(tool.Name),
			dimTextStyle.Render(detail),
		), true
	}

	if tool.AppPath != "" {
		if _, statErr := os.Stat(tool.AppPath); statErr == nil {
			return fmt.Sprintf("%s %s %s",
				okBadgeStyle.Render("OK"),
				toolNameStyle.Render(tool.Name),
				dimTextStyle.Render(tool.AppPath),
			), true
		}
	}

	return fmt.Sprintf("%s %s",
		missBadgeStyle.Render("MISSING"),
		toolNameStyle.Render(tool.Name),
	), false
}
