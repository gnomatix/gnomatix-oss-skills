// Package audio implements non-exclusive shared-microphone 16 kHz mono PCM capture
// with energy-based utterance segmentation, on-demand flush, Antigravity media_cas
// passive correlation, voiceprint gating, and local Metal whisper-cli dispatch.
// Author: Brett Whitty / GNOMATIX.
package audio

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"gnomatix.com/stellar-fart/internal/asr"
	"gnomatix.com/stellar-fart/internal/diff"
	"gnomatix.com/stellar-fart/internal/voiceprint"
)

// MicDevice describes a selectable host audio input device.
type MicDevice struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Manager coordinates local audio capture, utterance caching, and transcription.
type Manager struct {
	mu             sync.Mutex
	dataDir        string
	mirrorAudioDir string
	asrCfg         asr.Config
	profile        voiceprint.Profile
	utterances     []diff.Utterance
	maxKeep        int
	micActive      bool
	micDevice      string
	micCancel      context.CancelFunc
	micLastErr     string
	activePCM      []int16
	inSpeech       bool
	lastVoiceAt    time.Time
	casSeen        map[string]bool
	casStop        context.CancelFunc
	inFlightWG     sync.WaitGroup
}

// NewManager initializes an utterance/audio manager. Mic capture starts paused by default.
func NewManager(dataDir string, profile voiceprint.Profile, asrCfg asr.Config) *Manager {
	m := &Manager{
		dataDir:    dataDir,
		asrCfg:     asrCfg,
		profile:    profile,
		maxKeep:    64,
		micDevice:  defaultMicDevice(),
		casSeen:    map[string]bool{},
		utterances: []diff.Utterance{},
	}
	m.loadRecentUtterances()
	return m
}

func defaultMicDevice() string {
	switch runtime.GOOS {
	case "darwin":
		return ":1" // MacBook Pro Microphone (or user-selected AVFoundation index)
	case "linux":
		return "default"
	default:
		return "default"
	}
}

// SetProfile updates the active voiceprint & lexicon profile safely.
func (m *Manager) SetProfile(p voiceprint.Profile) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.profile = p
	if p.WhisperModel != "" {
		remote := m.asrCfg.RemoteSSHHost
		m.asrCfg = asr.ResolveDefaults(p.WhisperModel)
		m.asrCfg.RemoteSSHHost = remote
	}
}

// SetMirrorAudioDir configures an additional local archive directory (e.g. ~/.cache/gemini-self-indictment)
// where every verified raw 16 kHz mono WAV take and SHA-256 sidecar are mirrored with 0600 permissions.
func (m *Manager) SetMirrorAudioDir(dir string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.mirrorAudioDir = strings.TrimSpace(dir)
}

// GetProfile returns a copy of the active profile.
func (m *Manager) GetProfile() voiceprint.Profile {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.profile
}

// ASRConfig returns the resolved local whisper-cli configuration.
func (m *Manager) ASRConfig() asr.Config {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.asrCfg
}

// Status reports live capture and cache telemetry.
type Status struct {
	MicActive        bool   `json:"mic_active"`
	MicDevice        string `json:"mic_device"`
	MicLastError     string `json:"mic_last_error,omitempty"`
	CachedUtterances int    `json:"cached_utterances"`
	ASRBin           string `json:"asr_bin"`
	ASRModel         string `json:"asr_model"`
	VADModel         string `json:"vad_model"`
	RemoteASRHost    string `json:"remote_asr_host,omitempty"`
	MirrorAudioDir   string `json:"mirror_audio_dir,omitempty"`
}

func (m *Manager) Status() Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	return Status{
		MicActive:        m.micActive,
		MicDevice:        m.micDevice,
		MicLastError:     m.micLastErr,
		CachedUtterances: len(m.utterances),
		ASRBin:           m.asrCfg.WhisperBin,
		ASRModel:         m.asrCfg.ModelPath,
		VADModel:         m.asrCfg.VADModelPath,
		RemoteASRHost:    m.asrCfg.RemoteSSHHost,
		MirrorAudioDir:   m.mirrorAudioDir,
	}
}

// ListDevices enumerates host audio input devices via ffmpeg.
func ListDevices() []MicDevice {
	var out []MicDevice
	if runtime.GOOS == "darwin" {
		cmd := exec.Command("ffmpeg", "-hide_banner", "-f", "avfoundation", "-list_devices", "true", "-i", "")
		b, _ := cmd.CombinedOutput()
		inAudio := false
		for _, line := range strings.Split(string(b), "\n") {
			if strings.Contains(line, "AVFoundation audio devices:") {
				inAudio = true
				continue
			}
			if !inAudio {
				continue
			}
			// Parse lines like: [AVFoundation indev @ ...] [1] MacBook Pro Microphone
			idx := strings.LastIndex(line, "] [")
			if idx == -1 {
				continue
			}
			rest := line[idx+3:]
			closeB := strings.IndexByte(rest, ']')
			if closeB == -1 {
				continue
			}
			devIdx := strings.TrimSpace(rest[:closeB])
			name := strings.TrimSpace(rest[closeB+1:])
			if devIdx != "" && name != "" {
				out = append(out, MicDevice{ID: ":" + devIdx, Name: name})
			}
		}
	}
	if len(out) == 0 {
		out = append(out, MicDevice{ID: defaultMicDevice(), Name: "System Default Microphone"})
	}
	return out
}

// StartMediaCASWatcher passively watches ~/.gemini/antigravity/media_cas/cas for audio artifacts.
func (m *Manager) StartMediaCASWatcher() {
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	casDir := filepath.Join(home, ".gemini/antigravity/media_cas/cas")
	ctx, cancel := context.WithCancel(context.Background())
	m.mu.Lock()
	m.casStop = cancel
	m.mu.Unlock()

	go func() {
		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				entries, err := os.ReadDir(casDir)
				if err != nil {
					continue
				}
				for _, e := range entries {
					if e.IsDir() {
						continue
					}
					full := filepath.Join(casDir, e.Name())
					m.mu.Lock()
					seen := m.casSeen[full]
					if !seen {
						m.casSeen[full] = true
					}
					m.mu.Unlock()
					if seen {
						continue
					}
					if isAudioHeader(full) {
						_, _ = m.IngestAudioFile(ctx, full, "media_cas")
					}
				}
			}
		}
	}()
}

// StopAll shuts down active capture loops cleanly.
func (m *Manager) StopAll() {
	m.StopMic()
	m.mu.Lock()
	if m.casStop != nil {
		m.casStop()
		m.casStop = nil
	}
	m.mu.Unlock()
	m.inFlightWG.Wait()
}

// StartMic starts non-exclusive shared-microphone PCM capture via ffmpeg.
func (m *Manager) StartMic(device string) error {
	m.mu.Lock()
	if device != "" {
		m.micDevice = device
	}
	if m.micActive {
		m.mu.Unlock()
		return nil
	}
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		m.micLastErr = "ffmpeg not found on PATH"
		m.mu.Unlock()
		return errors.New(m.micLastErr)
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.micCancel = cancel
	m.micActive = true
	m.micLastErr = ""
	dev := m.micDevice
	m.mu.Unlock()

	go m.runMicLoop(ctx, dev)
	return nil
}

// StopMic stops background microphone capture.
func (m *Manager) StopMic() {
	m.mu.Lock()
	if m.micCancel != nil {
		m.micCancel()
		m.micCancel = nil
	}
	m.micActive = false
	m.mu.Unlock()
}

func (m *Manager) runMicLoop(ctx context.Context, dev string) {
	defer func() {
		m.mu.Lock()
		m.micActive = false
		m.mu.Unlock()
	}()

	var args []string
	switch runtime.GOOS {
	case "darwin":
		args = []string{"-hide_banner", "-loglevel", "error", "-f", "avfoundation", "-i", dev, "-ac", "1", "-ar", "16000", "-f", "s16le", "-"}
	case "linux":
		args = []string{"-hide_banner", "-loglevel", "error", "-f", "pulse", "-i", dev, "-ac", "1", "-ar", "16000", "-f", "s16le", "-"}
	default:
		args = []string{"-hide_banner", "-loglevel", "error", "-f", "dshow", "-i", "audio=" + dev, "-ac", "1", "-ar", "16000", "-f", "s16le", "-"}
	}

	cmd := exec.CommandContext(ctx, "ffmpeg", args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		m.setMicErr(err.Error())
		return
	}
	var errBuf strings.Builder
	cmd.Stderr = &errBuf
	if err := cmd.Start(); err != nil {
		m.setMicErr(err.Error())
		return
	}

	// Read 100 ms chunks (1600 samples * 2 bytes = 3200 bytes)
	chunk := make([]byte, 3200)
	const energyThresh = 0.012
	const silenceFlush = 1400 * time.Millisecond
	const maxUtteranceSamples = 16000 * 120 // 120s safety cap per take

	for {
		_, err := io.ReadFull(stdout, chunk)
		if err != nil {
			if ctx.Err() == nil && errBuf.Len() > 0 {
				m.setMicErr(strings.TrimSpace(errBuf.String()))
			}
			break
		}
		samples := make([]int16, len(chunk)/2)
		var sumSq float64
		for i := range samples {
			s := int16(binary.LittleEndian.Uint16(chunk[i*2 : i*2+2]))
			samples[i] = s
			f := float64(s) / 32768.0
			sumSq += f * f
		}
		rms := math.Sqrt(sumSq / float64(len(samples)))
		now := time.Now()

		var toFinalize []int16
		m.mu.Lock()
		if rms >= energyThresh {
			m.inSpeech = true
			m.lastVoiceAt = now
			m.activePCM = append(m.activePCM, samples...)
		} else if m.inSpeech {
			m.activePCM = append(m.activePCM, samples...)
			if now.Sub(m.lastVoiceAt) >= silenceFlush || len(m.activePCM) >= maxUtteranceSamples {
				if len(m.activePCM) >= 16000/2 { // >= 0.5s
					toFinalize = append([]int16(nil), m.activePCM...)
				}
				m.activePCM = nil
				m.inSpeech = false
			}
		}
		m.mu.Unlock()

		if len(toFinalize) > 0 {
			m.dispatchPCM(toFinalize, "mic")
		}
	}
	_ = cmd.Wait()
}

func (m *Manager) setMicErr(msg string) {
	m.mu.Lock()
	m.micLastErr = msg
	m.mu.Unlock()
}

// FlushActive forces any in-progress spoken buffer to finalize & transcribe synchronously
// before a hook adjudication runs so there is zero trailing-silence lag on Send.
func (m *Manager) FlushActive(ctx context.Context) {
	m.mu.Lock()
	var pcm []int16
	if m.inSpeech && len(m.activePCM) >= 16000/3 {
		pcm = append([]int16(nil), m.activePCM...)
		m.activePCM = nil
		m.inSpeech = false
	}
	m.mu.Unlock()

	if len(pcm) > 0 {
		_, _ = m.finalizePCM(ctx, pcm, "mic_flush")
	}
	done := make(chan struct{})
	go func() {
		m.inFlightWG.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-ctx.Done():
	case <-time.After(4 * time.Second):
	}
}

func (m *Manager) dispatchPCM(pcm []int16, source string) {
	m.inFlightWG.Add(1)
	go func() {
		defer m.inFlightWG.Done()
		ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
		defer cancel()
		_, _ = m.finalizePCM(ctx, pcm, source)
	}()
}

func (m *Manager) finalizePCM(ctx context.Context, pcm []int16, source string) (diff.Utterance, error) {
	now := time.Now().UTC()
	dayDir := filepath.Join(m.dataDir, "audio-cache", now.Format("2006-01-02"))
	takeID := fmt.Sprintf("take_%s_%s", now.Format("150405"), shortRand())
	wavPath := filepath.Join(dayDir, takeID+".wav")
	if err := voiceprint.WriteWAVPCM16(wavPath, pcm, voiceprint.TargetSampleRate); err != nil {
		return diff.Utterance{}, err
	}
	return m.IngestWAV(ctx, wavPath, takeID, source, false)
}

// IngestAudioFile converts an arbitrary audio file (webm/m4a/wav) to canonical 16 kHz mono WAV
// in the local audio cache and transcribes it through the voiceprint + Metal ASR pipeline.
func (m *Manager) IngestAudioFile(ctx context.Context, srcPath string, source string) (diff.Utterance, error) {
	now := time.Now().UTC()
	dayDir := filepath.Join(m.dataDir, "audio-cache", now.Format("2006-01-02"))
	if err := os.MkdirAll(dayDir, 0o700); err != nil {
		return diff.Utterance{}, err
	}
	takeID := fmt.Sprintf("take_%s_%s", now.Format("150405"), shortRand())
	wavPath := filepath.Join(dayDir, takeID+".wav")

	if strings.HasSuffix(strings.ToLower(srcPath), ".wav") {
		if _, sr, err := voiceprint.ReadWAVPCM16(srcPath); err == nil && sr == voiceprint.TargetSampleRate {
			raw, rerr := os.ReadFile(srcPath)
			if rerr == nil {
				if werr := os.WriteFile(wavPath, raw, 0o600); werr == nil {
					return m.IngestWAV(ctx, wavPath, takeID, source, true)
				}
			}
		}
	}
	cmd := exec.CommandContext(ctx, "ffmpeg", "-hide_banner", "-loglevel", "error", "-y",
		"-i", srcPath, "-ac", "1", "-ar", "16000", "-c:a", "pcm_s16le", wavPath)
	if out, err := cmd.CombinedOutput(); err != nil {
		return diff.Utterance{}, fmt.Errorf("ffmpeg normalize %s: %w (%s)", srcPath, err, strings.TrimSpace(string(out)))
	}
	_ = os.Chmod(wavPath, 0o600)
	return m.IngestWAV(ctx, wavPath, takeID, source, true)
}

// IngestWAV runs voiceprint verification + local Metal whisper-cli on an existing 16 kHz WAV.
func (m *Manager) IngestWAV(ctx context.Context, wavPath, takeID, source string, bypassVoiceprintGate bool) (diff.Utterance, error) {
	profile := m.GetProfile()
	cos, ok, err := voiceprint.Verify(wavPath, profile)
	if err != nil {
		return diff.Utterance{}, err
	}
	if !ok && !bypassVoiceprintGate {
		// Non-author room audio / media playback: drop temp WAV and do not pollute cache.
		_ = os.Remove(wavPath)
		return diff.Utterance{}, fmt.Errorf("rejected by voiceprint gate (cos=%.4f < %.4f)", cos, profile.SimilarityThreshold)
	}
	sha, err := voiceprint.SHA256File(wavPath)
	if err != nil {
		return diff.Utterance{}, err
	}
	samples, sr, err := voiceprint.ReadWAVPCM16(wavPath)
	if err != nil {
		return diff.Utterance{}, err
	}
	dur := float64(len(samples)) / float64(sr)

	res, err := asr.Transcribe(ctx, m.ASRConfig(), wavPath, profile.ProtectedTerms)
	if err != nil {
		return diff.Utterance{}, err
	}
	if strings.TrimSpace(res.Text) == "" {
		return diff.Utterance{}, errors.New("empty ASR transcript")
	}

	u := diff.Utterance{
		TakeID:      takeID,
		WAVPath:     wavPath,
		SHA256:      sha,
		DurationSec: math.Round(dur*1000) / 1000,
		SpeakerCos:  cos,
		ASRModel:    res.Model,
		ASRBackend:  res.Backend,
		Text:        res.Text,
		TimestampMS: time.Now().UTC().UnixMilli(),
	}
	m.mirrorTake(wavPath, takeID, sha, res.Text)
	m.RecordUtterance(u)
	return u, nil
}

func (m *Manager) mirrorTake(wavPath, takeID, sha, text string) {
	m.mu.Lock()
	dir := m.mirrorAudioDir
	m.mu.Unlock()
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return
	}
	raw, err := os.ReadFile(wavPath)
	if err != nil {
		return
	}
	dst := filepath.Join(dir, takeID+".wav")
	_ = os.WriteFile(dst, raw, 0o600)
	meta := fmt.Sprintf("take_id: %s\nsha256: %s\ntranscript: %s\n", takeID, sha, text)
	_ = os.WriteFile(filepath.Join(dir, takeID+".txt"), []byte(meta), 0o600)
}

// RecordUtterance appends a verified utterance to the in-memory ring and persists metadata.
func (m *Manager) RecordUtterance(u diff.Utterance) {
	m.mu.Lock()
	m.utterances = append(m.utterances, u)
	if len(m.utterances) > m.maxKeep {
		m.utterances = m.utterances[len(m.utterances)-m.maxKeep:]
	}
	snapshot := append([]diff.Utterance(nil), m.utterances...)
	m.mu.Unlock()
	m.saveRecentUtterances(snapshot)
}

// RecentUtterances returns unconsumed utterances within lookbackSec sorted oldest-first.
func (m *Manager) RecentUtterances(lookbackSec int) []diff.Utterance {
	m.mu.Lock()
	defer m.mu.Unlock()
	cutoff := time.Now().UTC().Add(-time.Duration(lookbackSec) * time.Second).UnixMilli()
	var out []diff.Utterance
	for _, u := range m.utterances {
		if u.Consumed {
			continue
		}
		if lookbackSec <= 0 || u.TimestampMS >= cutoff {
			out = append(out, u)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].TimestampMS < out[j].TimestampMS })
	return out
}

// MarkConsumed marks matched take IDs as consumed so subsequent turns do not re-stitch them.
func (m *Manager) MarkConsumed(takeIDs []string) {
	if len(takeIDs) == 0 {
		return
	}
	idSet := make(map[string]bool, len(takeIDs))
	for _, id := range takeIDs {
		idSet[id] = true
	}
	m.mu.Lock()
	changed := false
	for i := range m.utterances {
		if idSet[m.utterances[i].TakeID] && !m.utterances[i].Consumed {
			m.utterances[i].Consumed = true
			changed = true
		}
	}
	var snapshot []diff.Utterance
	if changed {
		snapshot = append([]diff.Utterance(nil), m.utterances...)
	}
	m.mu.Unlock()
	if changed {
		m.saveRecentUtterances(snapshot)
	}
}

func (m *Manager) cacheIndexPath() string {
	return filepath.Join(m.dataDir, "audio-cache", "recent_utterances.json")
}

func (m *Manager) saveRecentUtterances(list []diff.Utterance) {
	p := m.cacheIndexPath()
	_ = os.MkdirAll(filepath.Dir(p), 0o700)
	b, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(p+".tmp", b, 0o600)
	_ = os.Rename(p+".tmp", p)
}

func (m *Manager) loadRecentUtterances() {
	b, err := os.ReadFile(m.cacheIndexPath())
	if err != nil {
		return
	}
	var list []diff.Utterance
	if json.Unmarshal(b, &list) == nil {
		m.utterances = list
	}
}

func isAudioHeader(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	buf := make([]byte, 12)
	n, err := f.Read(buf)
	if err != nil || n < 4 {
		return false
	}
	// RIFF/WAVE, WebM/EBML (0x1A45DFA3), OggS, fLaC
	if string(buf[0:4]) == "RIFF" && n >= 12 && string(buf[8:12]) == "WAVE" {
		return true
	}
	if buf[0] == 0x1A && buf[1] == 0x45 && buf[2] == 0xDF && buf[3] == 0xA3 {
		return true
	}
	if string(buf[0:4]) == "OggS" || string(buf[0:4]) == "fLaC" {
		return true
	}
	return false
}

func shortRand() string {
	var b [3]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}
