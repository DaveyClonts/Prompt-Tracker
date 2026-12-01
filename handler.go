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
func hookEventHandler(event HookEvent) {

	//check if directory exists
	_, err := os.Stat(filepath.Join(DIR_PATH, "tracker"))
	if os.IsNotExist(err) {
		//if not create it
		err := os.Mkdir("tracker", 0755)
		if err != nil {
			fmt.Println(os.Stderr, err)
			os.Exit(1)
		}
	} else if err != nil {
		fmt.Println("Error: ", err)
		os.Exit(1)
	}

	//checks and updates ledger files
	updateLedgerFiles()

	if event.HookEventName == "UserPromptSubmit" {

	} else if event.HookEventName == "Stop" {

	} else {
		fmt.Println(os.Stderr, "Something is very wrong")
		os.Exit(1)
	}

	//Formula for getting contents of a mod file:
	//create a snapshot (tree ID) of project before AI changes
	//AI modifies
	//take second snapshot
	//run a diff against second snapshot to original snapshot
	//store diff in modification file
	//link in ledger to modificaiton file
	//assess the situation

	//TODO: make this only run when you have both snapshots
	createModificationRecord(event)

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

	fmt.Println("{}") //tells the hook its done?
}
