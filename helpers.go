package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const LANG = ".go" //the file type being used by your project, used to enforce ledger files

// Im going to make this specific for my use. I can rewrite these to make them more flexible if wanted
// Checks if ledger files are up to date, and if not updates them
// TODO: make it rename when file name changes
func updateLedgerFiles() error {
	vaultDir := filepath.Join(DIR_PATH, VAULT_NAME)

	vaultFileList, error := os.ReadDir(vaultDir)
	if error != nil {
		return error
	}

	targetFileList, error := os.ReadDir(DIR_PATH)
	if error != nil {
		return error
	}

	fileExists := make([]bool, len(targetFileList))
	for i := 0; i < len(targetFileList); i++ {
		if targetFileList[i].IsDir() || filepath.Ext(targetFileList[i].Name()) != LANG {
			continue
		}
		for j := 0; j < len(vaultFileList); j++ {
			if targetFileList[i].Name()+".md" == vaultFileList[j].Name() {
				fileExists[i] = true
			}
		}

		//if not found make record in vault
		if fileExists[i] == false {
			file, err := os.OpenFile(filepath.Join(vaultDir, targetFileList[i].Name()+".md"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
			if os.IsExist(err) {
				continue
			}
			if err != nil {
				return err
			}
			if err := file.Close(); err != nil {
				return err
			}
		}
	}
	return nil
}

func createModificationRecord(event HookEvent) error {
	//ledger file gets a link to a modificaiton
	//a modification gets the info

	//create a modification file
	//timestamp and prompt in that modfication file

	modName := "Mod: " + time.Now().Format("2004-04-30 15:04:05")
	modFile, err := os.OpenFile(
		filepath.Join(DIR_PATH, "tracker", VAULT_NAME, modName),
		os.O_CREATE|os.O_APPEND|os.O_WRONLY,
		0640,
	)
	if err != nil {
		return err
	}
	defer modFile.Close()

	_, err = fmt.Fprintf(
		modFile,
		`%s\nPrompt: %s\n------------------\n`,
		time.Now(),
		event.Prompt,
	)

	//TODO: DIFF LOGIC
	if err != nil {
		return err
	}

	//TODO: figure out specifics on which indvidual files were modified so that diff can be stored
	return modFile.Close()
}

func generateID() (string, error) {
    b := make([]byte, 32)

    if _, err := rand.Read(b); err != nil {
        return "", err
    }

    return hex.EncodeToString(b), nil
}

func isReadyForDiff(event HookEvent) bool {
	_, preErr  := os.Stat(filepath.Join(DIR_PATH, "tracker", "pre-snapshot"+event.sessionID))
	_, postErr := os.Stat(filepath.Join(DIR_PATH, "tracker", "post-snapshot"+event.sessionID))

	if preErr == nil && postErr == nil {
		return true
	} else {
		return false
	}
}
