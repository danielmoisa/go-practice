package main

import (
	"bufio"
	"fmt"
	"io"
	"os"

	"github.com/danielmoisa/go-practice/text-editor/linux"
	"github.com/danielmoisa/go-practice/text-editor/utils"
)

type RawMode interface {
	EnableRawMode() (func(), error)
}

type EditorConfig struct {
	restore func()
}

var editorState EditorConfig = EditorConfig{}

func init() {
	var err error
	u := linux.NewUnixRawMode()
	editorState.restore, err = u.EnableRawMode()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\r\n", err)
		os.Exit(1)
	}
}

func main() {
	defer editorState.restore()
	defer utils.SafeExit(editorState.restore, nil)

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
