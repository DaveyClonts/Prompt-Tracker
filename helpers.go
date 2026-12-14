package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const LANG = ".go" //the file type being used by your project, used to enforce ledger files

// Im going to make this specific for my use. I can rewrite these to make them more flexible if wanted
// Checks if ledger files are up to date, and if not updates them
func updateLedgerFiles() error {
	vaultDir := filepath.Join(DIR_PATH, "tracker", VAULT_NAME)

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

func checkForLedgerRenames() error {
	//implement later...
	//Runs at end of process with previous post-snap and current pre-snap
	//this way it checks for renames?
	return nil
}

// creates a mod file
func createModificationRecord(event HookEvent, diff string) (string, error) {

	modName := "Mod " + time.Now().Format("2006-01-02 15-04-05.000000000")
	modFile, err := os.OpenFile(
		filepath.Join(DIR_PATH, "tracker", VAULT_NAME, modName+".md"),
		os.O_CREATE|os.O_APPEND|os.O_WRONLY,
		0640,
	)
	if err != nil {
		return "", err
	}
	defer modFile.Close()

	_, err = fmt.Fprintf(
		modFile,
		"%s\nPrompt: %s\n------------------\n```diff\n%s\n```\n",
		time.Now(),
		event.Prompt,
		diff,
	)

	if err != nil {
		return "", err
	}

	//TODO: figure out specifics on which indvidual files were modified so that diff can be stored
	if err := modFile.Close(); err != nil {
		return "", err
	}
	return modName, nil
}

func linkLedgerToModFile(fileName string, modName string) error {
	ledgerPath := filepath.Join(DIR_PATH, "tracker", VAULT_NAME, fileName+".md")
	if err := os.MkdirAll(filepath.Dir(ledgerPath), 0755); err != nil {
		return err
	}
	ledgerFile, err := os.OpenFile(ledgerPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer ledgerFile.Close()

	if _, err := fmt.Fprintf(ledgerFile, "%s\n[[%s]]\n\n", time.Now().Format(time.RFC3339), modName); err != nil {
		return err
	}
	return ledgerFile.Close()
}

func isReadyForDiff(event HookEvent) bool {
	_, preErr := os.Stat(filepath.Join(DIR_PATH, "tracker", event.SessionID, event.TurnID, "pre-snapshot"))
	_, postErr := os.Stat(filepath.Join(DIR_PATH, "tracker", event.SessionID, event.TurnID, "post-snapshot"))

	if preErr == nil && postErr == nil {
		return true
	} else {
		return false
	}
}

// Loads the tree ID saved in either "pre-snapshot" or "post-snapshot".
func getSnapshotIDForSessionAndTurnID(sessionID string, turnID string, snapshotName string) (string, error) {
	if snapshotName != "pre-snapshot" && snapshotName != "post-snapshot" {
		return "", fmt.Errorf("unsupported snapshot name: %q", snapshotName)
	}

	snapshotPath := filepath.Join(DIR_PATH, "tracker", sessionID, turnID, snapshotName)
	contents, err := os.ReadFile(snapshotPath)
	if err != nil {
		return "", fmt.Errorf("read snapshot %q: %w", snapshotPath, err)
	}

	treeID := strings.TrimSpace(string(contents))
	if treeID == "" {
		return "", fmt.Errorf("snapshot %q is empty", snapshotPath)
	}
	return treeID, nil
}
