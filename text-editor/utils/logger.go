package utils

import (
	"fmt"
	"os"
	"path"
	"time"
)

func CreateLoggerFile(userTempDir string) (*os.File, error) {
	now := time.Now()
	date := fmt.Sprintf("%s.log", now.Format("2006-01-02"))

	if err := os.MkdirAll(path.Join(userTempDir, "text-editor"), 0o755); err != nil {
		return nil, err
	}

	fmt.Println(userTempDir)

	fileFullPath := path.Join(userTempDir, "text-editor", date)
	file, err := os.OpenFile(fileFullPath, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0o666)
	if err != nil {
		return nil, err
	}

	return file, nil
}
