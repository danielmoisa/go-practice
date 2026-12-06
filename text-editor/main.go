package main

import (
	"bufio"
	"fmt"
	"io"
	"log/slog"
	"os"

	"github.com/danielmoisa/go-practice/text-editor/editor"
	"github.com/danielmoisa/go-practice/text-editor/linux"
	"github.com/danielmoisa/go-practice/text-editor/utils"
)

var restoreFunc func()

func init() {
	var f *os.File
	var err error
	userTempDir, _ := os.UserConfigDir()
	if f, err = utils.CreateLoggerFile(userTempDir); err != nil {
		utils.SafeExit(nil, err)
	}

	handlerOptions := &slog.HandlerOptions{}
	handlerOptions.Level = slog.LevelDebug

	loggerHandler := slog.NewTextHandler(f, handlerOptions)
	slog.SetDefault(slog.New(loggerHandler))

	u := linux.NewUnixRawMode()
	restoreFunc, err = u.EnableRawMode()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\r\n", err)
		os.Exit(1)
	}
}

func main() {
	editor := editor.NewEditor(restoreFunc)
	editor.EditorLoop()

	// Get the standard input.
	r := bufio.NewReader(os.Stdin)

	// Read key press and return err or break.
	for {
		b, err := r.ReadByte()
		if err == io.EOF {
			break
		} else if err != nil {
			fmt.Fprintf(os.Stderr, "Error: reading key from Stdin: %s\n", err)
			os.Exit(1)
		}

		// Exit editor on key 'q'.
		if b == utils.CtrlKey('q') {
			break
		}

		// Display keypress.
		if b <= 0x1f || b == 0x7f { // This will make sure we've pressed a control-key combo
			fmt.Fprintf(os.Stdout, "%d\n", b)
		} else {
			fmt.Fprintf(os.Stdout, "%d (%c)\n", b, b)
		}
	}
}
