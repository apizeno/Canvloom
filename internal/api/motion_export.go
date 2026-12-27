package api

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/apizeno/Canvloom/internal/motion/templates"
	"github.com/gin-gonic/gin"
)

// MotionCapabilities reports local FFmpeg/FFprobe availability and honest supported export profiles.
func (h *Handlers) MotionCapabilities(c *gin.Context) {
	_, ffmpegErr := exec.LookPath("ffmpeg")
	_, ffprobeErr := exec.LookPath("ffprobe")
	c.JSON(http.StatusOK, gin.H{
		"ffmpegAvailable":   ffmpegErr == nil,
		"ffprobeAvailable":  ffprobeErr == nil,
		"maxFps":            30,
		"supportedProfiles": []string{"540p24", "1080p30"},
	})
}

type motionExportReq struct {
	Frames                     []string                     `json:"frames"`
	FPS                        int                          `json:"fps"`
	AudioAssetID               string                       `json:"audioAssetId"`
	AudioPlan                  *templates.TemplateAudioPlan `json:"audioPlan,omitempty"`
	AllowSyntheticAudioFixture bool                         `json:"allowSyntheticAudioFixture,omitempty"`
	RequireAudio               bool                         `json:"requireAudio,omitempty"`
	Title                      string                       `json:"title"`
}

var safeFileRe = regexp.MustCompile(`[^\w-]+`)

// ExportMotionMP4 encodes a deterministic frame sequence (and optional TTS/audio track) into an H.264 MP4 asset via ffmpeg.
func (h *Handlers) ExportMotionMP4(c *gin.Context) {
	ffmpegPath, err := exec.LookPath("ffmpeg")
	if err != nil {
		c.JSON(http.StatusNotImplemented, gin.H{
			"error":         "ffmpeg is not installed on this machine",
			"ffmpegMissing": true,
		})
		return
	}

	var body motionExportReq
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	if len(body.Frames) < 2 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "at least 2 frames are required"})
		return
	}
	if len(body.Frames) > 1800 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "maximum 1800 frames per export"})
		return
	}
	fps := body.FPS
	if fps <= 0 {
		fps = 24
	}
	if fps > 60 {
		fps = 60
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Minute)
	defer cancel()

	tmpDir, err := os.MkdirTemp("", "canvloom-motion-*")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "create temp dir: " + err.Error()})
		return
	}
	defer os.RemoveAll(tmpDir)

	ext := "jpg"
	for i, raw := range body.Frames {
		frameExt, data, decErr := decodeDataURLFrame(raw)
		if decErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("invalid frame %d: %v", i, decErr)})
			return
		}
		if i == 0 && frameExt != "" {
			ext = frameExt
		}
		framePath := filepath.Join(tmpDir, fmt.Sprintf("frame_%05d.%s", i, ext))
		if writeErr := os.WriteFile(framePath, data, 0o600); writeErr != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "write frame: " + writeErr.Error()})
			return
		}
	}

	args := []string{
		"-y",
		"-framerate", fmt.Sprintf("%d", fps),
		"-i", filepath.Join(tmpDir, fmt.Sprintf("frame_%%05d.%s", ext)),
	}

	videoDurSec := float64(len(body.Frames)) / float64(fps)
	hasAudio := false
	hasFilterComplex := false
	audioStatus := "none"
	var audioFixtureTags []string
	var degradedReasons []string

	if aid := strings.TrimSpace(body.AudioAssetID); aid != "" {
		a, aErr := h.assets.Get(ctx, aid)
		if aErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "audio asset not found: " + aErr.Error(), "audioStatus": "missing_audio_error"})
			return
		}
		audioPath, pErr := h.assets.FilePath(a)
		if pErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "audio asset path error: " + pErr.Error(), "audioStatus": "missing_audio_error"})
			return
		}
		args = append(args, "-i", audioPath)
		hasAudio = true
		audioStatus = "single_audio_asset"
	} else if body.AudioPlan != nil {
		if err := templates.ValidateAudioPlan(*body.AudioPlan, math.Max(videoDurSec, float64(body.AudioPlan.BGMSlot.DurationSec))); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error(), "code": "invalid_audio_plan", "audioStatus": "invalid_audio_plan"})
			return
		}
		// Check if real licensed audio asset is present in DB; otherwise require explicit synthetic fixture opt-in.
		bgmPath := ""
		if a, err := h.assets.Get(ctx, body.AudioPlan.BGMSlot.AssetID); err == nil && a != nil {
			if p, pErr := h.assets.FilePath(a); pErr == nil {
				bgmPath = p
			}
		}

		if bgmPath == "" && !body.AllowSyntheticAudioFixture {
			reason := fmt.Sprintf("audio asset %q unavailable and allowSyntheticAudioFixture=false", body.AudioPlan.BGMSlot.AssetID)
			if body.RequireAudio {
				c.JSON(http.StatusUnprocessableEntity, gin.H{
					"error":          reason,
					"code":           "audio_missing",
					"audioStatus":    "missing_audio_error",
					"degradedReason": reason,
				})
				return
			}
			audioStatus = "degraded_missing_audio"
			degradedReasons = append(degradedReasons, reason)
		} else {
			// Build deterministic FFmpeg filter_complex mixing BGM (with fade-in/out & volume) + SFX cues (with adelay & volume).
			var filterParts []string
			var mixLabels []string
			inputIdx := 1 // input 0 is image sequence

			if bgmPath != "" {
				args = append(args, "-i", bgmPath)
				audioStatus = "mixed_licensed_audio"
			} else {
				args = append(args, "-f", "lavfi", "-i", fmt.Sprintf("sine=frequency=220:sample_rate=44100:duration=%.3f", videoDurSec))
				audioStatus = "mixed_synthetic_test_fixture"
				audioFixtureTags = append([]string(nil), templates.SyntheticFixtureTags...)
			}
			fadeIn := math.Max(0, body.AudioPlan.BGMSlot.FadeInSec)
			fadeOut := math.Max(0, body.AudioPlan.BGMSlot.FadeOutSec)
			fadeOutStart := math.Max(0, videoDurSec-fadeOut)
			bgmVol := math.Pow(10, body.AudioPlan.BGMSlot.VolumeDB/20.0)
			filterParts = append(filterParts, fmt.Sprintf("[%d:a]volume=%.4f,afade=t=in:st=0:d=%.3f,afade=t=out:st=%.3f:d=%.3f[bgm]",
				inputIdx, bgmVol, fadeIn, fadeOutStart, fadeOut))
			mixLabels = append(mixLabels, "[bgm]")
			inputIdx++

			// Mix up to 8 deterministic SFX cues anchored at cue.TimeSec within video duration.
			for i, cue := range body.AudioPlan.SFXCues {
				if i >= 8 || cue.TimeSec >= videoDurSec {
					continue
				}
				cueDur := cue.DurationSec
				if cueDur <= 0 || cueDur > 2.0 {
					cueDur = 0.25
				}
				freq := 440 + (i%5)*110
				args = append(args, "-f", "lavfi", "-i", fmt.Sprintf("sine=frequency=%d:sample_rate=44100:duration=%.3f", freq, cueDur))
				delayMs := int(math.Round(cue.TimeSec * 1000))
				cueVol := math.Pow(10, cue.VolumeDB/20.0)
				lbl := fmt.Sprintf("[sfx%d]", i)
				filterParts = append(filterParts, fmt.Sprintf("[%d:a]volume=%.4f,adelay=%d|%d%s", inputIdx, cueVol, delayMs, delayMs, lbl))
				mixLabels = append(mixLabels, lbl)
				inputIdx++
			}

			filterParts = append(filterParts, fmt.Sprintf("%samix=inputs=%d:duration=first:normalize=0,alimiter=limit=0.95[aout]",
				strings.Join(mixLabels, ""), len(mixLabels)))
			args = append(args, "-filter_complex", strings.Join(filterParts, ";"))
			hasAudio = true
			hasFilterComplex = true
		}
	}

	outName := safeFileRe.ReplaceAllString(strings.TrimSpace(body.Title), "_")
	outName = strings.Trim(outName, "_")
	if outName == "" {
		outName = "canvloom_motion"
	}
	fileName := outName + ".mp4"
	outPath := filepath.Join(tmpDir, fileName)

	// Scale to even dimensions (libx264 yuv420p requires width & height divisible by 2).
	args = append(args,
		"-vf", "scale=trunc(iw/2)*2:trunc(ih/2)*2",
		"-c:v", "libx264",
		"-pix_fmt", "yuv420p",
		"-movflags", "+faststart",
	)
	if hasFilterComplex {
		args = append(args, "-map", "0:v:0", "-map", "[aout]", "-c:a", "aac", "-t", fmt.Sprintf("%.3f", videoDurSec))
	} else if hasAudio {
		args = append(args, "-c:a", "aac", "-shortest")
	}
	args = append(args, outPath)

	cmd := exec.CommandContext(ctx, ffmpegPath, args...)
	if output, runErr := cmd.CombinedOutput(); runErr != nil {
		msg := strings.TrimSpace(string(output))
		if len(msg) > 400 {
			msg = msg[len(msg)-400:]
		}
		c.JSON(http.StatusBadGateway, gin.H{"error": "ffmpeg motion export failed: " + msg, "audioStatus": audioStatus})
		return
	}

	// ffprobe verification of exported MP4 video + audio streams, codecs, and duration consistency.
	type exportProbeSummary struct {
		Verified             bool    `json:"verified"`
		Width                int     `json:"width"`
		Height               int     `json:"height"`
		VideoCodec           string  `json:"videoCodec,omitempty"`
		VideoDurationSec     float64 `json:"videoDurationSec,omitempty"`
		HasAudioStream       bool    `json:"hasAudioStream"`
		AudioCodec           string  `json:"audioCodec,omitempty"`
		AudioDurationSec     float64 `json:"audioDurationSec,omitempty"`
		DurationDeltaSec     float64 `json:"durationDeltaSec"`
		DurationConsistentOK bool    `json:"durationConsistentOk"`
	}
	var probeSummary exportProbeSummary
	if ffprobePath, pErr := exec.LookPath("ffprobe"); pErr == nil {
		probeCmd := exec.CommandContext(ctx, ffprobePath,
			"-v", "error",
			"-show_entries", "stream=codec_type,codec_name,width,height,duration",
			"-of", "json",
			outPath,
		)
		if probeOut, prErr := probeCmd.Output(); prErr == nil {
			var probe struct {
				Streams []struct {
					CodecType string `json:"codec_type"`
					CodecName string `json:"codec_name"`
					Width     int    `json:"width"`
					Height    int    `json:"height"`
					Duration  string `json:"duration"`
				} `json:"streams"`
			}
			if json.Unmarshal(probeOut, &probe) == nil {
				for _, s := range probe.Streams {
					d, _ := strconv.ParseFloat(strings.TrimSpace(s.Duration), 64)
					if s.CodecType == "video" {
						probeSummary.Verified = true
						probeSummary.Width = s.Width
						probeSummary.Height = s.Height
						probeSummary.VideoCodec = s.CodecName
						probeSummary.VideoDurationSec = d
					} else if s.CodecType == "audio" {
						probeSummary.HasAudioStream = true
						probeSummary.AudioCodec = s.CodecName
						probeSummary.AudioDurationSec = d
					}
				}
				if probeSummary.Verified {
					probeSummary.DurationConsistentOK = true
					if probeSummary.HasAudioStream {
						probeSummary.DurationDeltaSec = math.Round(math.Abs(probeSummary.VideoDurationSec-probeSummary.AudioDurationSec)*1000) / 1000
						probeSummary.DurationConsistentOK = probeSummary.DurationDeltaSec <= 0.35
					}
					c.Header("X-Canvloom-Export-Verified", "true")
					c.Header("X-Canvloom-Export-Dims", fmt.Sprintf("%dx%d", probeSummary.Width, probeSummary.Height))
					c.Header("X-Canvloom-Audio-Status", audioStatus)
					if probeSummary.HasAudioStream {
						c.Header("X-Canvloom-Audio-Codec", probeSummary.AudioCodec)
						c.Header("X-Canvloom-Audio-Duration", fmt.Sprintf("%.3f", probeSummary.AudioDurationSec))
					}
					if len(audioFixtureTags) > 0 {
						c.Header("X-Canvloom-Audio-Fixture-Tags", strings.Join(audioFixtureTags, ","))
					}
				}
			}
		}
	}

	f, err := os.Open(outPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "open exported mp4: " + err.Error()})
		return
	}
	defer f.Close()

	saved, err := h.assets.SaveFromReader(ctx, f, fileName, "video/mp4", "motion")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "save exported mp4: " + err.Error()})
		return
	}

	if body.AudioPlan != nil {
		// Preserve all Asset fields at top level for backward compatibility while exposing T2 audio/probe metadata.
		c.JSON(http.StatusCreated, gin.H{
			"id":               saved.ID,
			"fileName":         saved.FileName,
			"mimeType":         saved.MimeType,
			"sizeBytes":        saved.SizeBytes,
			"url":              saved.URL,
			"sha256":           saved.SHA256,
			"audioStatus":      audioStatus,
			"audioFixtureTags": audioFixtureTags,
			"degradedReasons":  degradedReasons,
			"exportProbe":      probeSummary,
		})
		return
	}
	c.JSON(http.StatusCreated, saved)
}

func decodeDataURLFrame(raw string) (string, []byte, error) {
	s := strings.TrimSpace(raw)
	ext := "jpg"
	if strings.HasPrefix(s, "data:") {
		comma := strings.Index(s, ",")
		if comma < 0 {
			return "", nil, fmt.Errorf("malformed data URL")
		}
		meta := strings.ToLower(s[:comma])
		if strings.Contains(meta, "image/png") {
			ext = "png"
		} else if strings.Contains(meta, "image/webp") {
			ext = "webp"
		}
		s = s[comma+1:]
	}
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return "", nil, err
	}
	return ext, b, nil
}
