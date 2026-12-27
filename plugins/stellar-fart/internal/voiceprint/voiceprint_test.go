package voiceprint

import (
	"math"
	"math/rand"
	"path/filepath"
	"testing"
)

func synthHarmonicVoice(f0 float64, formants []float64, durSec float64, seed int64) []int16 {
	n := int(durSec * float64(TargetSampleRate))
	rng := rand.New(rand.NewSource(seed))
	pcm := make([]int16, n)
	for i := 0; i < n; i++ {
		t := float64(i) / float64(TargetSampleRate)
		var s float64
		for h := 1; h <= 16; h++ {
			freq := f0 * float64(h)
			if freq > 7200 {
				break
			}
			// Formant resonance weighting
			gain := 0.15 / float64(h)
			for _, fm := range formants {
				d := (freq - fm) / 140.0
				gain += 0.35 * math.Exp(-0.5*d*d)
			}
			s += gain * math.Sin(2*math.Pi*freq*t)
		}
		// Subtle breath noise + amplitude modulation
		env := 0.75 + 0.25*math.Sin(2*math.Pi*3.5*t)
		s = (s*0.18 + (rng.Float64()-0.5)*0.01) * env
		if s > 0.95 {
			s = 0.95
		} else if s < -0.95 {
			s = -0.95
		}
		pcm[i] = int16(s * 32767)
	}
	return pcm
}

func TestVoiceprintEnrollAndRejectImpostor(t *testing.T) {
	dir := t.TempDir()
	// Author voice: baritone ~122 Hz with specific vocal tract formants
	w1 := filepath.Join(dir, "author1.wav")
	w2 := filepath.Join(dir, "author2.wav")
	wTestSame := filepath.Join(dir, "author3.wav")
	wOther := filepath.Join(dir, "impostor.wav")
	wNoise := filepath.Join(dir, "noise.wav")

	_ = WriteWAVPCM16(w1, synthHarmonicVoice(120, []float64{520, 1420, 2550}, 1.5, 1), TargetSampleRate)
	_ = WriteWAVPCM16(w2, synthHarmonicVoice(125, []float64{540, 1460, 2600}, 1.5, 2), TargetSampleRate)
	_ = WriteWAVPCM16(wTestSame, synthHarmonicVoice(123, []float64{530, 1440, 2580}, 1.5, 3), TargetSampleRate)
	// Distinct high-pitched speaker (~275 Hz, shifted formants)
	_ = WriteWAVPCM16(wOther, synthHarmonicVoice(275, []float64{860, 2350, 3450}, 1.5, 4), TargetSampleRate)

	// Broadband white noise
	rng := rand.New(rand.NewSource(99))
	noise := make([]int16, TargetSampleRate)
	for i := range noise {
		noise[i] = int16((rng.Float64()*2 - 1) * 16000)
	}
	_ = WriteWAVPCM16(wNoise, noise, TargetSampleRate)

	p := DefaultProfile("brett", "Brett Whitty")
	p, err := Enroll(p, []string{w1, w2}, []string{"p1", "p2"})
	if err != nil {
		t.Fatalf("Enroll failed: %v", err)
	}
	p.RequireVoiceprint = true
	if p.SampleCount != 2 {
		t.Fatalf("expected 2 samples, got %d", p.SampleCount)
	}
	if p.IntraSpeakerMeanCos < 0.90 {
		t.Fatalf("expected high intra-speaker mean cos >= 0.90, got %.4f", p.IntraSpeakerMeanCos)
	}

	cosSame, okSame, err := Verify(wTestSame, p)
	if err != nil || !okSame {
		t.Fatalf("same-speaker sample rejected: cos=%.4f thresh=%.4f err=%v", cosSame, p.SimilarityThreshold, err)
	}

	cosOther, okOther, err := Verify(wOther, p)
	if err != nil {
		t.Fatalf("Verify other err: %v", err)
	}
	if okOther || cosOther >= cosSame-0.10 {
		t.Fatalf("expected impostor rejection and separation: same=%.4f other=%.4f thresh=%.4f", cosSame, cosOther, p.SimilarityThreshold)
	}

	cosNoise, okNoise, err := Verify(wNoise, p)
	if err != nil {
		t.Fatalf("Verify noise err: %v", err)
	}
	if okNoise {
		t.Fatalf("expected noise rejection, got pass with cos=%.4f", cosNoise)
	}
}
