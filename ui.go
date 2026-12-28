package main

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
)

// Cohesive slate + teal + sage + amber palette for terminal UI.
var (
	uiTeal   = lipgloss.Color("#5FB4C8")
	uiSage   = lipgloss.Color("#73C28E")
	uiCoral  = lipgloss.Color("#E06C65")
	uiAmber  = lipgloss.Color("#E5B567")
	uiText   = lipgloss.Color("#EDEAE2")
	uiMuted  = lipgloss.Color("#8F949A")
	uiBorder = lipgloss.Color("#3D434A")

	bannerStyle = lipgloss.NewStyle().
			Foreground(uiTeal).
			Bold(true)

	subtitleStyle = lipgloss.NewStyle().
			Foreground(uiMuted)

	chipStyle = lipgloss.NewStyle().
			Foreground(uiText).
			Background(lipgloss.Color("#252A30")).
			Padding(0, 1)

	chipOkStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#141916")).
			Background(uiSage).
			Bold(true).
			Padding(0, 1)

	chipMissingStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#1B1414")).
				Background(uiCoral).
				Bold(true).
				Padding(0, 1)

	headerBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(uiTeal).
			Padding(1, 3).
			MarginTop(1).
			MarginBottom(1)

	cardStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(uiBorder).
			Padding(0, 2).
			MarginTop(1).
			Width(76)

	sectionTitleStyle = lipgloss.NewStyle().
				Foreground(uiTeal).
				Bold(true)

	packTitleStyle = lipgloss.NewStyle().
			Foreground(uiText).
			Bold(true)

	okBadgeStyle = lipgloss.NewStyle().
			Foreground(uiSage).
			Bold(true).
			Width(9)

	missBadgeStyle = lipgloss.NewStyle().
			Foreground(uiCoral).
			Bold(true).
			Width(9)

	warnTextStyle = lipgloss.NewStyle().
			Foreground(uiAmber)

	errTextStyle = lipgloss.NewStyle().
			Foreground(uiCoral)

	okTextStyle = lipgloss.NewStyle().
			Foreground(uiSage)

	dimTextStyle = lipgloss.NewStyle().
			Foreground(uiMuted)

	toolNameStyle = lipgloss.NewStyle().
			Foreground(uiText).
			Width(18)

	summaryBoxOkStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(uiSage).
				Padding(1, 2).
				MarginTop(1).
				Width(76)

	summaryBoxWarnStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(uiAmber).
				Padding(1, 2).
				MarginTop(1).
				Width(76)
)

const asciiLogo = ` ____  _______     ______   _    ____ _  __
|  _ \| ____\ \   / /  _ \ / \  / ___| |/ /
| | | |  _|  \ \ / /| |_) / _ \| |   | ' /
| |_| | |___  \ V / |  __/ ___ \ |___| . \
|____/|_____|  \_/  |_| /_/   \_\____|_|\_\`

func renderHeader() string {
	osChip := chipStyle.Render(fmt.Sprintf("%s/%s", runtime.GOOS, runtime.GOARCH))
	brewChip := chipMissingStyle.Render("brew missing")
	if _, err := exec.LookPath("brew"); err == nil {
		brewChip = chipOkStyle.Render("brew ready")
	}
	packsChip := chipStyle.Render(fmt.Sprintf("%d packs", len(packs)))

	metaRow := lipgloss.JoinHorizontal(
		lipgloss.Center,
		subtitleStyle.Render("Fresh Machine Setup CLI"),
		"   ",
		osChip,
		" ",
		brewChip,
		" ",
		packsChip,
	)

	content := strings.Join([]string{
		bannerStyle.Render(asciiLogo),
		"",
		metaRow,
	}, "\n")

	return headerBoxStyle.Render(content)
}

func devpackTheme() *huh.Theme {
	t := huh.ThemeBase()

	t.Focused.Base = t.Focused.Base.
		BorderForeground(uiTeal).
		PaddingLeft(1)
	t.Focused.Title = t.Focused.Title.Foreground(uiText).Bold(true)
	t.Focused.Description = t.Focused.Description.Foreground(uiMuted)
	t.Focused.SelectSelector = t.Focused.SelectSelector.SetString("▸ ").Foreground(uiTeal)
	t.Focused.SelectedOption = t.Focused.SelectedOption.Foreground(uiTeal).Bold(true)
	t.Focused.UnselectedOption = t.Focused.UnselectedOption.Foreground(uiText)
	t.Focused.MultiSelectSelector = t.Focused.MultiSelectSelector.SetString("▸ ").Foreground(uiTeal)
	t.Focused.SelectedPrefix = t.Focused.SelectedPrefix.SetString("✓ ").Foreground(uiSage)
	t.Focused.UnselectedPrefix = t.Focused.UnselectedPrefix.SetString("· ").Foreground(uiMuted)
	t.Focused.FocusedButton = t.Focused.FocusedButton.
		Foreground(lipgloss.Color("#14181A")).
		Background(uiTeal).
		Bold(true)
	t.Focused.BlurredButton = t.Focused.BlurredButton.
		Foreground(uiMuted).
		Background(lipgloss.Color("#252A30"))

	t.Blurred = t.Focused
	t.Blurred.Base = t.Blurred.Base.BorderForeground(uiBorder)

	t.Help.ShortKey = lipgloss.NewStyle().Foreground(uiTeal)
	t.Help.ShortDesc = lipgloss.NewStyle().Foreground(uiMuted)
	t.Help.ShortSeparator = lipgloss.NewStyle().Foreground(uiBorder)

	return t
}
