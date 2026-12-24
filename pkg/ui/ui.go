package ui

import (
	"encoding/json"
	"fmt"
	"github.com/vulncheck-oss/cli/pkg/utils"
	"os"
	"os/exec"
	"runtime"

	"github.com/charmbracelet/lipgloss"
)

var format = "%s %s\n"
var statFormat = "%s %s: %s\n"

var Pantone = lipgloss.NewStyle().Foreground(lipgloss.Color("#6667ab"))
var White = lipgloss.NewStyle().Foreground(lipgloss.Color("#ffffff"))
var Gray = lipgloss.NewStyle().Foreground(lipgloss.Color("#cccccc"))
var Emerald = lipgloss.NewStyle().Foreground(lipgloss.Color("#34d399"))
var Red = lipgloss.NewStyle().Foreground(lipgloss.Color("#ff0000"))

// ClearScreen clears the terminal. A failure to do so is cosmetic and is
// ignored: it used to panic, which took down the command over an unset TERM.
func ClearScreen() {
	if runtime.GOOS == "windows" {
		cmd := exec.Command("cmd", "/c", "cls")
		cmd.Stdout = os.Stdout
		_ = cmd.Run()
		return
	}
	// Written directly instead of running whichever `clear` is first on PATH:
	// cursor home, erase the display, erase the scrollback.
	_, _ = os.Stdout.WriteString("\x1b[H\x1b[2J\x1b[3J")
}

func Success(str string) {
	fmt.Printf(
		format,
		Emerald.Render("✓"),
		White.Render(str),
	)
}

func Info(str string) {
	fmt.Printf(
		format,
		Pantone.Render("i"),
		White.Render(str),
	)
}

func Stat(label string, value string) {
	fmt.Printf(
		statFormat,
		Pantone.Render("i"),
		Gray.Render(label),
		White.Render(value),
	)
}

func Danger(str string) error {
	return fmt.Errorf(
		format,
		Red.Render("✗"),
		White.Render(str),
	)
}

func Json(data interface{}) {
	marshaled, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		panic(err)
	}
	fmt.Println(string(marshaled))
}

func JsonFile(data interface{}, filename string) error {
	marshaled, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}

	err = utils.WriteFileNoFollow(filename, marshaled, 0644)
	if err != nil {
		return err
	}

	return nil
}

type FlagError struct {
	// Note: not struct{error}: only *FlagError should satisfy error.
	err error
}

func (fe *FlagError) Error() string {
	return fe.err.Error()
}

func (fe *FlagError) Unwrap() error {
	return fe.err
}

func Error(args ...interface{}) error {
	if len(args) == 0 {
		return FlagErrorWrap(fmt.Errorf("error"))
	}
	if len(args) == 1 {
		switch v := args[0].(type) {
		case string:
			return FlagErrorWrap(fmt.Errorf("%s", v))
		case error:
			return FlagErrorWrap(v)
		default:
			return FlagErrorWrap(fmt.Errorf("%v", v))
		}
	}
	// Multiple args - treat first as format string
	format, ok := args[0].(string)
	if !ok {
		return FlagErrorWrap(fmt.Errorf("invalid format string"))
	}
	return FlagErrorWrap(fmt.Errorf(format, args[1:]...))
}

// FlagErrorWrap FlagError returns a new FlagError that wraps the specified error.
func FlagErrorWrap(err error) error { return &FlagError{err} }
