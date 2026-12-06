package editor

import "github.com/danielmoisa/go-practice/text-editor/utils"

func (e *EditorConfig) editorProcessKeypress() {
	b, err := e.editorReadKey()
	if err != nil {
		utils.SafeExit(e.restoreFunc, err)
	}

	switch b {
	case utils.CtrlKey('q'):
		utils.SafeExit(e.restoreFunc, nil)
	}
}
