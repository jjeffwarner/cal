package stt

import (
	"os/exec"
	"strings"
)

const (
	// WhisperPath points to the compiled whisper-cli binary.
	WhisperPath = "/Users/jeff/whisper.cpp/build/bin/whisper-cli"
	// ModelPath points to the downloaded GGML model.
	ModelPath = "/Users/jeff/whisper.cpp/models/ggml-base.en.bin"
)

// Transcribe runs whisper-cli on a WAV file and returns the transcript.
func Transcribe(wavPath string) (string, error) {
	cmd := exec.Command(
		WhisperPath,
		"-m", ModelPath,
		"-f", wavPath,
		"--no-timestamps",
		"-l", "en",
		// --print-special defaults to false; don't pass it as a value arg
	)

	out, err := cmd.Output()
	if err != nil {
		return "", err
	}

	// Strip special tokens whisper may emit (e.g. when --print-special is on)
	transcript := strings.TrimSpace(string(out))
	transcript = strings.ReplaceAll(transcript, "<|endoftext|>", "")
	transcript = strings.TrimSpace(transcript)

	if transcript == "" || transcript == "[BLANK_AUDIO]" {
		return "", nil
	}

	return transcript, nil
}