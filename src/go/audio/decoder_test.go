package audio

import (
	"bytes"
	"encoding/binary"
	"testing"
	"time"
)

func makeTestWav(samples []int16, rate int) []byte {
	var buf bytes.Buffer
	// RIFF header
	buf.WriteString("RIFF")
	dataSize := uint32(len(samples) * 2)
	totalSize := 36 + dataSize
	binary.Write(&buf, binary.LittleEndian, totalSize)
	buf.WriteString("WAVE")

	// fmt chunk
	buf.WriteString("fmt ")
	binary.Write(&buf, binary.LittleEndian, uint32(16)) // chunk size
	binary.Write(&buf, binary.LittleEndian, uint16(1))  // PCM
	binary.Write(&buf, binary.LittleEndian, uint16(1))  // 1 channel (mono)
	binary.Write(&buf, binary.LittleEndian, uint32(rate))
	binary.Write(&buf, binary.LittleEndian, uint32(rate*2)) // byte rate
	binary.Write(&buf, binary.LittleEndian, uint16(2))      // block align
	binary.Write(&buf, binary.LittleEndian, uint16(16))     // bits per sample

	// data chunk
	buf.WriteString("data")
	binary.Write(&buf, binary.LittleEndian, dataSize)
	for _, s := range samples {
		binary.Write(&buf, binary.LittleEndian, s)
	}

	return buf.Bytes()
}

func TestDecodeWavAndSlice(t *testing.T) {
	// 44100Hz mono tone for 100ms = 4410 samples
	samples := make([]int16, 4410)
	for i := range samples {
		samples[i] = int16(i % 1000)
	}

	wavBytes := makeTestWav(samples, 44100)
	sound, err := decodeWav(bytes.NewReader(wavBytes))
	if err != nil {
		t.Fatalf("decodeWav error: %v", err)
	}

	if sound.SampleRate != TargetSampleRate || sound.Channels != TargetChannels {
		t.Errorf("unexpected sound spec: %d Hz, %d ch", sound.SampleRate, sound.Channels)
	}

	// 100ms in stereo 16-bit 44.1kHz = 4410 frames * 4 bytes = 17640 bytes
	if len(sound.PCM) != 17640 {
		t.Errorf("got PCM length %d, want 17640", len(sound.PCM))
	}

	// Slice from 10ms to 60ms (50ms duration) = 50 * 176.4 = 8820 bytes
	slice := SlicePCM(sound.PCM, 10, 50)
	if len(slice) != 8820 {
		t.Errorf("slice length = %d, want 8820", len(slice))
	}

	// Apply volume
	volumed := ApplyVolume(slice, 0.5)
	if len(volumed) != len(slice) {
		t.Errorf("volumed length mismatch")
	}
}

func TestDefaultBufferSize(t *testing.T) {
	buf := defaultBufferSize()
	if buf < 10*time.Millisecond || buf > 30*time.Millisecond {
		t.Fatalf("expected low-latency buffer size in [10ms, 30ms], got %v", buf)
	}
}
