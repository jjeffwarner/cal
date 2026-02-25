package main

import (
	"context"
	"voice-assistant/audio"
	"voice-assistant/claude"
	"voice-assistant/store"
	"voice-assistant/stt"
	"voice-assistant/tts"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx     context.Context
	history []claude.Message
	claude  *claude.Client
	profile *store.Profile
}

func NewApp() *App {
	profile := store.LoadProfile()
	client := claude.NewClient()
	client.Name = profile.Name

	return &App{
		claude:  client,
		profile: profile,
		history: []claude.Message{},
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// StartRecording is called from the frontend when the user starts holding the talk button.
func (a *App) StartRecording() {
	if err := audio.StartCapture(); err != nil {
		runtime.EventsEmit(a.ctx, "error", err.Error())
		return
	}
	runtime.EventsEmit(a.ctx, "status", "listening")
}

// StopRecordingAndProcess is called when the user releases the talk button.
func (a *App) StopRecordingAndProcess() {
	wavPath, err := audio.StopCapture()
	if err != nil {
		runtime.EventsEmit(a.ctx, "error", err.Error())
		return
	}

	runtime.EventsEmit(a.ctx, "status", "transcribing")

	transcript, err := stt.Transcribe(wavPath)
	if err != nil {
		runtime.EventsEmit(a.ctx, "error", err.Error())
		return
	}
	if transcript == "" {
		runtime.EventsEmit(a.ctx, "status", "ready")
		return
	}

	runtime.EventsEmit(a.ctx, "user-message", transcript)
	runtime.EventsEmit(a.ctx, "status", "thinking")

	// If we don't know the user's name yet, try to extract it from this message.
	if a.profile.Name == "" {
		if name := a.claude.ExtractName(transcript); name != "" {
			a.profile.Name = name
			a.claude.Name = name
			store.SaveProfile(a.profile)
		}
	}

	a.history = append(a.history, claude.Message{Role: "user", Content: transcript})

	fullReply := ""
	err = a.claude.StreamMessage(a.history, func(token string) {
		fullReply += token
		runtime.EventsEmit(a.ctx, "assistant-token", token)
	})
	if err != nil {
		runtime.EventsEmit(a.ctx, "error", err.Error())
		return
	}

	a.history = append(a.history, claude.Message{Role: "assistant", Content: fullReply})
	runtime.EventsEmit(a.ctx, "status", "speaking")

	if err := tts.Speak(fullReply); err != nil {
		runtime.EventsEmit(a.ctx, "error", err.Error())
	}

	runtime.EventsEmit(a.ctx, "status", "ready")
}

// ClearHistory resets the conversation context but keeps the user's name.
func (a *App) ClearHistory() {
	a.history = []claude.Message{}
}