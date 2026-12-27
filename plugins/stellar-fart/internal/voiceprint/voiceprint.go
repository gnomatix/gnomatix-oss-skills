// Package voiceprint implements pure-Go 16 kHz mono WAV I/O, energy VAD,
// 64-dimensional acoustic speaker embeddings (log-Mel + MFCC + F0/spectral
// profile), author voiceprint enrollment, and cosine-similarity verification.
// Author: Brett Whitty / GNOMATIX.
package voiceprint

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/cmplx"
	"os"
	"path/filepath"
	"sort"
	"time"
)

const (
	EmbeddingDim     = 64
	TargetSampleRate = 16000
	fftSize          = 512
	frameLen         = 400 // 25 ms at 16 kHz
	frameHop         = 160 // 10 ms at 16 kHz
	numMelBands      = 40
	numMFCC          = 20
)

// EnrollmentSample records one calibration audio recording used to form the centroid.
type EnrollmentSample struct {
	WAVPath       string  `json:"wav_path"`
	SHA256        string  `json:"sha256"`
	PromptText    string  `json:"prompt_text"`
	DurationSec   float64 `json:"duration_sec"`
	CosToCentroid float64 `json:"cos_to_centroid"`
}

// ConfusionPair records an observed or expected platform rewrite against author verbatim speech.
type ConfusionPair struct {
	PlatformMutated string `json:"platform_mutated"`
	AuthorVerbatim  string `json:"author_verbatim"`
	Reason          string `json:"reason"`
	ObservedCount   int    `json:"observed_count,omitempty"`
}

// Profile matches schemas/voice-profile.schema.json.
type Profile struct {
	SchemaVersion       string             `json:"schema_version"`
	ProfileID           string             `json:"profile_id"`
	AuthorName          string             `json:"author_name"`
	Jurisdiction        string             `json:"jurisdiction,omitempty"`
	CreatedAt           string             `json:"created_at"`
	UpdatedAt           string             `json:"updated_at"`
	EmbeddingDim        int                `json:"embedding_dim"`
	Centroid            []float64          `json:"centroid"`
	IntraSpeakerMeanCos float64            `json:"intra_speaker_mean_cos"`
	IntraSpeakerMinCos  float64            `json:"intra_speaker_min_cos"`
	SimilarityThreshold float64            `json:"similarity_threshold"`
	RequireVoiceprint   bool               `json:"require_voiceprint"`
	SampleCount         int                `json:"sample_count"`
	EnrollmentSamples   []EnrollmentSample `json:"enrollment_samples,omitempty"`
	ProtectedTerms      []string           `json:"protected_terms"`
	ConfusionPairs      []ConfusionPair    `json:"confusion_pairs"`
	GemmaModel          string             `json:"gemma_model"`
	WhisperModel        string             `json:"whisper_model,omitempty"`
}

// DefaultProfile returns a ready-to-use profile before voice enrollment completes.
func DefaultProfile(profileID, authorName string) Profile {
	if profileID == "" {
		profileID = "default"
	}
	if authorName == "" {
		authorName = "Author"
	}
	now := time.Now().UTC().Format(time.RFC3339)
	zero := make([]float64, EmbeddingDim)
	return Profile{
		SchemaVersion:       "1.0.0",
		ProfileID:           profileID,
		AuthorName:          authorName,
		Jurisdiction:        "Canada",
		CreatedAt:           now,
		UpdatedAt:           now,
		EmbeddingDim:        EmbeddingDim,
		Centroid:            zero,
		SimilarityThreshold: 0.78,
		RequireVoiceprint:   false,
		SampleCount:         0,
		ProtectedTerms:      []string{},
		ConfusionPairs:      []ConfusionPair{},
		GemmaModel:          "stellar-fart-" + profileID,
	}
}

// SaveProfile persists the profile atomically with owner-only 0600 permissions.
func SaveProfile(path string, p Profile) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	p.SchemaVersion = "1.0.0"
	p.EmbeddingDim = EmbeddingDim
	if len(p.Centroid) != EmbeddingDim {
		p.Centroid = make([]float64, EmbeddingDim)
	}
	if p.ProtectedTerms == nil {
		p.ProtectedTerms = []string{}
	}
	if p.ConfusionPairs == nil {
		p.ConfusionPairs = []ConfusionPair{}
	}
	p.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	if p.CreatedAt == "" {
		p.CreatedAt = p.UpdatedAt
	}
	b, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// LoadProfile reads a saved voice profile from disk.
func LoadProfile(path string) (Profile, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Profile{}, err
	}
	var p Profile
	if err := json.Unmarshal(b, &p); err != nil {
		return Profile{}, err
	}
	if len(p.Centroid) != EmbeddingDim {
		p.Centroid = make([]float64, EmbeddingDim)
	}
	if p.SimilarityThreshold <= 0 {
		p.SimilarityThreshold = 0.78
	}
	if p.GemmaModel == "" {
		p.GemmaModel = "stellar-fart-" + p.ProfileID
	}
	return p, nil
}

// SHA256File computes the lowercase hex SHA-256 digest of a file.
func SHA256File(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// WriteWAVPCM16 writes 16-bit signed mono PCM samples into a canonical RIFF/WAVE file (0600).
func WriteWAVPCM16(path string, pcm []int16, sampleRate int) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	dataSize := uint32(len(pcm) * 2)
	riffSize := 36 + dataSize

	buf := make([]byte, 44+dataSize)
	copy(buf[0:4], "RIFF")
	binary.LittleEndian.PutUint32(buf[4:8], riffSize)
	copy(buf[8:12], "WAVE")
	copy(buf[12:16], "fmt ")
	binary.LittleEndian.PutUint32(buf[16:20], 16)
	binary.LittleEndian.PutUint16(buf[20:22], 1) // PCM
	binary.LittleEndian.PutUint16(buf[22:24], 1) // mono
	binary.LittleEndian.PutUint32(buf[24:28], uint32(sampleRate))
	binary.LittleEndian.PutUint32(buf[28:32], uint32(sampleRate*2))
	binary.LittleEndian.PutUint16(buf[32:34], 2)
	binary.LittleEndian.PutUint16(buf[34:36], 16)
	copy(buf[36:40], "data")
	binary.LittleEndian.PutUint32(buf[40:44], dataSize)
	for i, s := range pcm {
		binary.LittleEndian.PutUint16(buf[44+i*2:46+i*2], uint16(s))
	}
	return os.WriteFile(path, buf, 0o600)
}

// ReadWAVPCM16 decodes a standard PCM WAV file (16-bit LE, mono or multi-channel downmixed)
// into normalized float64 samples in [-1, 1] and returns the sample rate.
func ReadWAVPCM16(path string) ([]float64, int, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, 0, err
	}
	if len(raw) < 44 || string(raw[0:4]) != "RIFF" || string(raw[8:12]) != "WAVE" {
		return nil, 0, errors.New("not a valid RIFF/WAVE file")
	}
	var sampleRate int
	var channels int
	var bitsPerSample int
	var audioFormat uint16
	var data []byte

	pos := 12
	for pos+8 <= len(raw) {
		chunkID := string(raw[pos : pos+4])
		chunkSize := int(binary.LittleEndian.Uint32(raw[pos+4 : pos+8]))
		pos += 8
		if pos+chunkSize > len(raw) {
			chunkSize = len(raw) - pos
		}
		switch chunkID {
		case "fmt ":
			if chunkSize >= 16 {
				audioFormat = binary.LittleEndian.Uint16(raw[pos : pos+2])
				channels = int(binary.LittleEndian.Uint16(raw[pos+2 : pos+4]))
				sampleRate = int(binary.LittleEndian.Uint32(raw[pos+4 : pos+8]))
				bitsPerSample = int(binary.LittleEndian.Uint16(raw[pos+14 : pos+16]))
			}
		case "data":
			data = raw[pos : pos+chunkSize]
		}
		pos += chunkSize
		if chunkSize%2 == 1 {
			pos++
		}
	}
	if audioFormat != 1 || bitsPerSample != 16 || channels < 1 || sampleRate <= 0 || len(data) == 0 {
		return nil, 0, fmt.Errorf("unsupported WAV format: fmt=%d bits=%d ch=%d sr=%d bytes=%d",
			audioFormat, bitsPerSample, channels, sampleRate, len(data))
	}
	frameBytes := 2 * channels
	numFrames := len(data) / frameBytes
	samples := make([]float64, numFrames)
	for i := 0; i < numFrames; i++ {
		var sum float64
		base := i * frameBytes
		for ch := 0; ch < channels; ch++ {
			v := int16(binary.LittleEndian.Uint16(data[base+ch*2 : base+ch*2+2]))
			sum += float64(v) / 32768.0
		}
		samples[i] = sum / float64(channels)
	}
	return samples, sampleRate, nil
}

// ExtractEmbeddingFromWAV computes a 64-dim L2-normalized speaker embedding and duration from a WAV file.
func ExtractEmbeddingFromWAV(path string) ([]float64, float64, error) {
	samples, sr, err := ReadWAVPCM16(path)
	if err != nil {
		return nil, 0, err
	}
	if sr != TargetSampleRate {
		samples = resampleLinear(samples, sr, TargetSampleRate)
		sr = TargetSampleRate
	}
	emb, err := ExtractEmbedding(samples, sr)
	if err != nil {
		return nil, 0, err
	}
	return emb, float64(len(samples)) / float64(sr), nil
}

// ExtractEmbedding computes a 64-dim acoustic speaker embedding from 16 kHz mono samples.
func ExtractEmbedding(samples []float64, sr int) ([]float64, error) {
	if len(samples) < frameLen {
		return nil, errors.New("audio clip shorter than one 25 ms analysis frame")
	}
	if sr <= 0 {
		sr = TargetSampleRate
	}

	// Pre-emphasis
	pre := make([]float64, len(samples))
	pre[0] = samples[0]
	for i := 1; i < len(samples); i++ {
		pre[i] = samples[i] - 0.97*samples[i-1]
	}

	numFrames := (len(samples)-frameLen)/frameHop + 1
	energies := make([]float64, numFrames)
	maxEnergy := 0.0
	for f := 0; f < numFrames; f++ {
		start := f * frameHop
		var e float64
		for i := 0; i < frameLen; i++ {
			v := samples[start+i]
			e += v * v
		}
		rms := math.Sqrt(e / float64(frameLen))
		energies[f] = rms
		if rms > maxEnergy {
			maxEnergy = rms
		}
	}
	vadThresh := math.Max(0.008, maxEnergy*0.12)

	melFilters := buildMelFilterbank(numMelBands, fftSize, sr, 80.0, float64(sr)/2.0-200.0)
	hamming := make([]float64, frameLen)
	for i := 0; i < frameLen; i++ {
		hamming[i] = 0.54 - 0.46*math.Cos(2*math.Pi*float64(i)/float64(frameLen-1))
	}

	var mfccFrames [][]float64
	var melFrames [][]float64
	var f0Vals []float64
	var centroids []float64
	var zcrs []float64

	analyzeFrame := func(f int) {
		start := f * frameHop
		buf := make([]complex128, fftSize)
		var zc int
		for i := 0; i < frameLen; i++ {
			buf[i] = complex(pre[start+i]*hamming[i], 0)
			if i > 0 && ((samples[start+i] >= 0) != (samples[start+i-1] >= 0)) {
				zc++
			}
		}
		fftInPlace(buf)
		bins := fftSize/2 + 1
		power := make([]float64, bins)
		var powSum, weightedSum float64
		for k := 0; k < bins; k++ {
			mag := real(buf[k])*real(buf[k]) + imag(buf[k])*imag(buf[k])
			power[k] = mag / float64(fftSize)
			powSum += power[k]
			weightedSum += float64(k) * power[k]
		}
		if powSum > 1e-12 {
			centroids = append(centroids, (weightedSum/powSum)/float64(bins))
		}
		zcrs = append(zcrs, float64(zc)/float64(frameLen))

		logMel := make([]float64, numMelBands)
		for m := 0; m < numMelBands; m++ {
			var s float64
			for k, w := range melFilters[m] {
				if w > 0 {
					s += power[k] * w
				}
			}
			logMel[m] = math.Log(s + 1e-10)
		}
		melFrames = append(melFrames, logMel)
		mfccFrames = append(mfccFrames, dctII(logMel, numMFCC))

		if f0 := estimateFrameF0(samples[start:start+frameLen], sr); f0 > 0 {
			f0Vals = append(f0Vals, math.Log2(f0/100.0))
		}
	}

	for f := 0; f < numFrames; f++ {
		if energies[f] >= vadThresh {
			analyzeFrame(f)
		}
	}
	if len(mfccFrames) < 3 {
		for f := 0; f < numFrames; f++ {
			analyzeFrame(f)
		}
	}
	if len(mfccFrames) == 0 {
		return nil, errors.New("no analyzable frames found")
	}

	vec := make([]float64, EmbeddingDim)
	nf := float64(len(mfccFrames))

	// 0..19: MFCC means (skip C0 energy dominance by scaling C0 down)
	for c := 0; c < numMFCC; c++ {
		var sum float64
		for _, fr := range mfccFrames {
			sum += fr[c]
		}
		mean := sum / nf
		if c == 0 {
			mean *= 0.15
		}
		vec[c] = mean
	}
	// 20..39: MFCC std dev
	for c := 0; c < numMFCC; c++ {
		mean := vec[c]
		if c == 0 {
			mean /= 0.15
		}
		var varSum float64
		for _, fr := range mfccFrames {
			d := fr[c] - mean
			varSum += d * d
		}
		std := math.Sqrt(varSum / nf)
		if c == 0 {
			std *= 0.15
		}
		vec[20+c] = std
	}
	// 40..59: 20 paired log-Mel band means (normalized relative to mean energy)
	var globalMelMean float64
	melMeans := make([]float64, numMelBands)
	for m := 0; m < numMelBands; m++ {
		var sum float64
		for _, fr := range melFrames {
			sum += fr[m]
		}
		melMeans[m] = sum / nf
		globalMelMean += melMeans[m]
	}
	globalMelMean /= float64(numMelBands)
	for i := 0; i < 20; i++ {
		vec[40+i] = 0.5 * ((melMeans[2*i] - globalMelMean) + (melMeans[2*i+1] - globalMelMean)) * 0.5
	}

	// 60..63: prosodic & spectral descriptors
	if len(f0Vals) > 0 {
		sort.Float64s(f0Vals)
		med := f0Vals[len(f0Vals)/2]
		q1 := f0Vals[len(f0Vals)/4]
		q3 := f0Vals[(3*len(f0Vals))/4]
		vec[60] = med * 2.5
		vec[61] = (q3 - q1) * 2.5
	}
	if len(centroids) > 0 {
		var s float64
		for _, v := range centroids {
			s += v
		}
		vec[62] = (s / float64(len(centroids))) * 4.0
	}
	if len(zcrs) > 0 {
		var s float64
		for _, v := range zcrs {
			s += v
		}
		vec[63] = (s / float64(len(zcrs))) * 4.0
	}

	return l2Normalize(vec), nil
}

// CosineSimilarity computes dot(a, b) / (||a|| ||b||).
func CosineSimilarity(a, b []float64) float64 {
	if len(a) == 0 || len(a) != len(b) {
		return 0
	}
	var dot, na, nb float64
	for i := range a {
		dot += a[i] * b[i]
		na += a[i] * a[i]
		nb += b[i] * b[i]
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}

// Enroll updates a Profile's 64-dim centroid and intra-speaker threshold statistics from WAV files.
func Enroll(p Profile, wavPaths []string, prompts []string) (Profile, error) {
	if len(wavPaths) == 0 {
		return p, errors.New("at least one enrollment WAV sample is required")
	}
	embs := make([][]float64, 0, len(wavPaths))
	samples := make([]EnrollmentSample, 0, len(wavPaths))
	centroid := make([]float64, EmbeddingDim)

	for i, wp := range wavPaths {
		emb, dur, err := ExtractEmbeddingFromWAV(wp)
		if err != nil {
			return p, fmt.Errorf("sample %s: %w", wp, err)
		}
		h, err := SHA256File(wp)
		if err != nil {
			return p, err
		}
		embs = append(embs, emb)
		for d := 0; d < EmbeddingDim; d++ {
			centroid[d] += emb[d]
		}
		pt := ""
		if i < len(prompts) {
			pt = prompts[i]
		}
		samples = append(samples, EnrollmentSample{
			WAVPath:     wp,
			SHA256:      h,
			PromptText:  pt,
			DurationSec: math.Round(dur*1000) / 1000,
		})
	}
	centroid = l2Normalize(centroid)

	minCos := 1.0
	var sumCos float64
	for i, emb := range embs {
		c := CosineSimilarity(emb, centroid)
		samples[i].CosToCentroid = math.Round(c*10000) / 10000
		sumCos += c
		if c < minCos {
			minCos = c
		}
	}
	meanCos := sumCos / float64(len(embs))
	recommended := math.Max(0.72, math.Min(0.90, minCos-0.08))

	p.Centroid = centroid
	p.EnrollmentSamples = samples
	p.SampleCount = len(samples)
	p.IntraSpeakerMeanCos = math.Round(meanCos*10000) / 10000
	p.IntraSpeakerMinCos = math.Round(minCos*10000) / 10000
	if p.SimilarityThreshold <= 0 || p.SimilarityThreshold == 0.78 {
		p.SimilarityThreshold = math.Round(recommended*1000) / 1000
	}
	p.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	return p, nil
}

// Verify compares a WAV take against an enrolled voiceprint.
func Verify(wavPath string, p Profile) (float64, bool, error) {
	emb, _, err := ExtractEmbeddingFromWAV(wavPath)
	if err != nil {
		return 0, false, err
	}
	if p.SampleCount == 0 || !p.RequireVoiceprint {
		cos := 0.0
		if p.SampleCount > 0 {
			cos = CosineSimilarity(emb, p.Centroid)
		}
		return math.Round(cos*10000) / 10000, true, nil
	}
	cos := CosineSimilarity(emb, p.Centroid)
	thresh := p.SimilarityThreshold
	if thresh <= 0 {
		thresh = 0.78
	}
	return math.Round(cos*10000) / 10000, cos >= thresh, nil
}

func l2Normalize(v []float64) []float64 {
	var s float64
	for _, x := range v {
		s += x * x
	}
	out := make([]float64, len(v))
	if s == 0 {
		return out
	}
	inv := 1.0 / math.Sqrt(s)
	for i, x := range v {
		out[i] = x * inv
	}
	return out
}

func resampleLinear(in []float64, inSR, outSR int) []float64 {
	if inSR == outSR || len(in) == 0 {
		return in
	}
	ratio := float64(inSR) / float64(outSR)
	outLen := int(float64(len(in)) / ratio)
	if outLen < 1 {
		outLen = 1
	}
	out := make([]float64, outLen)
	for i := 0; i < outLen; i++ {
		pos := float64(i) * ratio
		idx := int(pos)
		frac := pos - float64(idx)
		if idx+1 < len(in) {
			out[i] = in[idx]*(1-frac) + in[idx+1]*frac
		} else if idx < len(in) {
			out[i] = in[idx]
		}
	}
	return out
}

func estimateFrameF0(frame []float64, sr int) float64 {
	minLag := sr / 380
	maxLag := sr / 70
	if maxLag >= len(frame) {
		maxLag = len(frame) - 1
	}
	if minLag < 1 || minLag >= maxLag {
		return 0
	}
	var energy float64
	for _, s := range frame {
		energy += s * s
	}
	if energy < 1e-6 {
		return 0
	}
	bestLag := 0
	bestCorr := 0.0
	for lag := minLag; lag <= maxLag; lag++ {
		var c float64
		for i := 0; i < len(frame)-lag; i++ {
			c += frame[i] * frame[i+lag]
		}
		norm := c / energy
		if norm > bestCorr {
			bestCorr = norm
			bestLag = lag
		}
	}
	if bestCorr < 0.35 || bestLag == 0 {
		return 0
	}
	return float64(sr) / float64(bestLag)
}

func hzToMel(hz float64) float64 {
	return 2595.0 * math.Log10(1.0+hz/700.0)
}

func melToHz(mel float64) float64 {
	return 700.0 * (math.Pow(10.0, mel/2595.0) - 1.0)
}

func buildMelFilterbank(numBands, nfft, sr int, fMin, fMax float64) [][]float64 {
	bins := nfft/2 + 1
	melMin := hzToMel(fMin)
	melMax := hzToMel(fMax)
	points := make([]int, numBands+2)
	for i := 0; i < numBands+2; i++ {
		m := melMin + (melMax-melMin)*float64(i)/float64(numBands+1)
		hz := melToHz(m)
		bin := int(math.Floor(float64(nfft+1) * hz / float64(sr)))
		if bin < 0 {
			bin = 0
		}
		if bin >= bins {
			bin = bins - 1
		}
		points[i] = bin
	}
	fb := make([][]float64, numBands)
	for m := 0; m < numBands; m++ {
		fb[m] = make([]float64, bins)
		left, center, right := points[m], points[m+1], points[m+2]
		if center == left {
			center = left + 1
		}
		if right == center {
			right = center + 1
		}
		for k := left; k < center && k < bins; k++ {
			fb[m][k] = float64(k-left) / float64(center-left)
		}
		for k := center; k <= right && k < bins; k++ {
			fb[m][k] = float64(right-k) / float64(right-center)
		}
	}
	return fb
}

func dctII(in []float64, outLen int) []float64 {
	n := len(in)
	out := make([]float64, outLen)
	scale := math.Sqrt(2.0 / float64(n))
	for k := 0; k < outLen; k++ {
		var s float64
		for i := 0; i < n; i++ {
			s += in[i] * math.Cos(math.Pi*float64(k)*(float64(i)+0.5)/float64(n))
		}
		out[k] = s * scale
	}
	return out
}

func fftInPlace(a []complex128) {
	n := len(a)
	for i, j := 1, 0; i < n; i++ {
		bit := n >> 1
		for ; j&bit != 0; bit >>= 1 {
			j ^= bit
		}
		j ^= bit
		if i < j {
			a[i], a[j] = a[j], a[i]
		}
	}
	for size := 2; size <= n; size <<= 1 {
		ang := -2 * math.Pi / float64(size)
		wLen := cmplx.Rect(1, ang)
		for i := 0; i < n; i += size {
			w := complex(1, 0)
			half := size / 2
			for j := 0; j < half; j++ {
				u := a[i+j]
				v := a[i+j+half] * w
				a[i+j] = u + v
				a[i+j+half] = u - v
				w *= wLen
			}
		}
	}
}
