package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type HookEvent struct {
	HookEventName string `json:"hook_event_name"`
	Prompt        string `json:"prompt"`
	Answer        string `json:"last_assistant_message"`
	SessionID	  string `json:"session_id"`
	TurnID		  string `json:"turn_id"`
}

func main() {

	//Fill event with data from JSON
	var event HookEvent
	error := json.NewDecoder(os.Stdin).Decode(&event)
	if error != nil {
		fmt.Fprintln(os.Stderr, error)
		os.Exit(1)
	}

	if event.HookEventName == "UserPromptSubmit" {
		if err := logPrompt(event.Prompt); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}

	if err := hookEventHandler(event); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
