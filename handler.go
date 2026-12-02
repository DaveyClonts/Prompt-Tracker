package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const DIR_PATH = `C:/projects/Prompt-Tracker`

//when code is called:
//creates dir for data if none exists
//	(snapshots and vault will go there)
//check if list of files is up to date
//	if not update them
//creates ledger files (one to one map with files in targeted project)
//if both snapshots are available create modification file

//modification file has prompt + answer + diff(wait on diff)
//modification file has link to file modified then diff, repeated for its blast radius (Maybe wait on diff)

// takes event and records them
func hookEventHandler(event HookEvent) error {

	//check if directory exists, if not create it
	_, err := os.Stat(filepath.Join(DIR_PATH, "tracker"))
	if os.IsNotExist(err) {
		err := os.Mkdir("tracker", 0755)
		if err != nil {
			return err
		}
	} else if err != nil {
		return err
	}

	//checks and updates ledger files
	//(optimize later to only run when needed)
	if err := updateLedgerFiles(); err != nil {
		return err
	}

	switch event.HookEventName {
	case "UserPromptSubmit":
		beforeSnapshot, err := takeSnapshot(DIR_PATH)
		if err != nil {
			return err
		}

		err = os.WriteFile("tracker/pre-snapshot"+event.sessionID, []byte(beforeSnapshot), 0644)
		if err != nil {
			return err
		}
	case "Stop":
		afterSnapshot, err := takeSnapshot(DIR_PATH)
		if err != nil {
			return err
		}

		err = os.WriteFile("tracker/post-snapshot"+event.sessionID, []byte(afterSnapshot), 0644)
		if err != nil {
			return err
		}
	default:
		return fmt.Errorf("unsupported hook event: %q\nfor session: %q", event.HookEventName, event.sessionID)
	}

	//TODO: make this only run when you have both snapshots
	if err := createModificationRecord(event); err != nil {
		return err
	}

	//Formula for getting contents of a mod file:
	//create a snapshot (tree ID) of project before AI changes
	//AI modifies
	//take second snapshot
	//run a diff against second snapshot to original snapshot
	//store diff in modification file
	//link in ledger to modificaiton file
	//assess the situation

	

	//TEMP FOR HOOK TEST
	// file, error := os.OpenFile(
	// 	"C:/projects/Prompt-Tracker/TestFile.md",
	// 	os.O_CREATE|os.O_APPEND|os.O_WRONLY,
	// 	0640,
	// )
	// if error != nil {
	// 	fmt.Fprintln(os.Stderr, error)
	// 	os.Exit(1)
	// }
	// defer file.Close()

	// _, error = fmt.Fprintf(file,
	// 	"\n%s\n%s\n\n",
	// 	time.Now(),
	// 	event.Prompt,
	// )
	// if error != nil {
	// 	fmt.Fprintln(os.Stderr, error)
	// 	os.Exit(1)
	// }
	//TEMP END

	_, err = fmt.Println("{}") //tells the hook its done?
	return err
}
