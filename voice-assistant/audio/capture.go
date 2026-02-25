package audio

import (
	"encoding/binary"
	"math"
	"os"

	"github.com/gordonklaus/portaudio"
)

const (
	sampleRate = 16000
	channels   = 1
	frameSize  = 1024
)

var (
	stream  *portaudio.Stream
	samples []int16
)

// StartCapture opens the default mic and begins recording.
func StartCapture() error {
	if err := portaudio.Initialize(); err != nil {
		return err
	}
	samples = []int16{}

	buf := make([]int16, frameSize)
	var err error
	stream, err = portaudio.OpenDefaultStream(channels, 0, float64(sampleRate), frameSize, func(in []int16) {
		samples = append(samples, in...)
	})
	_ = buf
	if err != nil {
		portaudio.Terminate()
		return err
	}
	return stream.Start()
}

// StopCapture stops recording, writes a WAV file to /tmp, and returns its path.
func StopCapture() (string, error) {
	stream.Stop()
	stream.Close()
	portaudio.Terminate()

	path := "/tmp/voice_input.wav"
	return path, writeWAV(path, samples)
}

func writeWAV(path string, samples []int16) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	numSamples := len(samples)
	dataSize := numSamples * 2

	f.WriteString("RIFF")
	binary.Write(f, binary.LittleEndian, uint32(36+dataSize))
	f.WriteString("WAVEfmt ")
	binary.Write(f, binary.LittleEndian, uint32(16))
	binary.Write(f, binary.LittleEndian, uint16(1)) // PCM
	binary.Write(f, binary.LittleEndian, uint16(channels))
	binary.Write(f, binary.LittleEndian, uint32(sampleRate))
	binary.Write(f, binary.LittleEndian, uint32(sampleRate*channels*2))
	binary.Write(f, binary.LittleEndian, uint16(channels*2))
	binary.Write(f, binary.LittleEndian, uint16(16))
	f.WriteString("data")
	binary.Write(f, binary.LittleEndian, uint32(dataSize))
	binary.Write(f, binary.LittleEndian, samples)

	return nil
}

// RMSLevel returns a 0.0–1.0 value representing current mic amplitude (for waveform UI).
func RMSLevel(s []int16) float64 {
	if len(s) == 0 {
		return 0
	}
	var sum float64
	for _, v := range s {
		sum += float64(v) * float64(v)
	}
	return math.Sqrt(sum/float64(len(s))) / 32768.0
}