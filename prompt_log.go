package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func logPrompt(prompt string) error {
	file, err := os.OpenFile(filepath.Join(DIR_PATH, "TestFile.md"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0640)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = fmt.Fprintf(file, "\n%s\n%s\n\n", time.Now(), prompt)
	return err
}
