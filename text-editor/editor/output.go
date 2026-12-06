package editor

import (
	"fmt"
	"os"

	"github.com/danielmoisa/go-practice/text-editor/appendbuffer"
	"github.com/danielmoisa/go-practice/text-editor/utils"
)

func (e *EditorConfig) editorRefreshScreen() {
	abuf := appendbuffer.New()

	fmt.Fprintf(abuf, "%c[?25l", utils.ESC)
	fmt.Fprintf(abuf, "%c[H", utils.ESC)

	e.editorDrawRows(abuf)

	fmt.Fprintf(abuf, "%c[H", utils.ESC)

	fmt.Fprintf(os.Stdout, "%s", abuf.Bytes())
}

func (e *EditorConfig) editorDrawRows(abuf *appendbuffer.AppendBuffer) {
	for y := range e.rows {
		if y == e.rows/3 {
			welcomeMessage := fmt.Sprintf("Editor -- version %s", utils.EDITOR_VERSION)
			welcomeLen := len(welcomeMessage)
			if welcomeLen > e.cols {
				welcomeLen = e.cols
			}

			padding := (e.cols - welcomeLen) / 2
			if padding > 0 {
				fmt.Fprintf(abuf, "~")
				padding--
			}

			for range padding {
				fmt.Fprintf(abuf, " ")
			}

			fmt.Fprintf(abuf, "%s", welcomeMessage)
		}

		fmt.Fprintf(abuf, "~")

		fmt.Fprintf(abuf, "%c[K", utils.ESC)
		if y < e.rows-1 {
			fmt.Fprintf(abuf, "\r\n")
		}
	}
}
