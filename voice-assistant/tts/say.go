package tts

import "os/exec"

// Speak uses the macOS `say` command to read text aloud.
func Speak(text string) error {
	cmd := exec.Command("say", "-v", "Daniel", "-r", "185", text)
	return cmd.Run()
}
