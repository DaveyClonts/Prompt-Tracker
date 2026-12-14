package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const DIR_PATH = `C:/projects/Prompt-Tracker`
const VAULT_NAME = `Test`

//when code is called:
//creates dir for data if none exists
//	(snapshots and vault will go there)
//check if list of files is up to date
//	if not update them
//creates ledger files (one to one map with files in targeted project)
//if both snapshots are available create modification file

//modification file has prompt + answer + diff(wait on diff)
//modification file has link to file modified then diff, repeated for its blast radius (Maybe wait on diff)

// hookEventHandler records snapshots and links file changes to the tracker vault.
func hookEventHandler(event HookEvent) error {

	//TODO: make sure that only relevent files are tracked and not .exe
	//TODO: organize mod files into a folder?
	//TODO: implement renames

	// Create the tracker, session, and turn directories as needed.
	turnDir := filepath.Join(DIR_PATH, "tracker", event.SessionID, event.TurnID)
	if err := os.MkdirAll(turnDir, 0755); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(DIR_PATH, "tracker", VAULT_NAME), 0755); err != nil {
		return err
	}

	//checks and updates ledger files
	if err := updateLedgerFiles(); err != nil {
		return err
	}

	switch event.HookEventName {
	case "UserPromptSubmit":
		beforeSnapshot, err := takeSnapshot(DIR_PATH)
		if err != nil {
			return err
		}

		err = os.WriteFile(filepath.Join(turnDir, "pre-snapshot"), []byte(beforeSnapshot), 0644)
		if err != nil {
			return err
		}
	case "Stop":
		afterSnapshot, err := takeSnapshot(DIR_PATH)
		if err != nil {
			return err
		}

		err = os.WriteFile(filepath.Join(turnDir, "post-snapshot"), []byte(afterSnapshot), 0644)
		if err != nil {
			return err
		}
	default:
		return fmt.Errorf("unsupported hook event: %q\nfor session: %q", event.HookEventName, event.SessionID)
	}

	if isReadyForDiff(event) {
		preSnapshot, err := getSnapshotIDForSessionAndTurnID(event.SessionID, event.TurnID, "pre-snapshot")
		if err != nil {
			return err
		}
		postSnapshot, err := getSnapshotIDForSessionAndTurnID(event.SessionID, event.TurnID, "post-snapshot")
		if err != nil {
			return err
		}

		filesWithDiffsMap, err := getDiffForModifiedFiles(DIR_PATH, preSnapshot, postSnapshot)
		if err != nil {
			return err
		}

		for fileName, diff := range filesWithDiffsMap {
			modName, err := createModificationRecord(event, diff)
			if err != nil {
				return err
			}

			if err := linkLedgerToModFile(fileName, modName); err != nil {
				return err
			}
		}
	}

	//Formula for getting contents of a mod file:
	//create a snapshot (tree ID) of project before AI changes
	//AI modifies
	//take second snapshot
	//run a diff against second snapshot to original snapshot
	//store diff in modification file
	//link in ledger to modificaiton file
	//assess the situation

	_, err := fmt.Println("{}") //tells the hook its done?
	return err
}
