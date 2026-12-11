package api

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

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
	Frames       []string `json:"frames"`
	FPS          int      `json:"fps"`
	AudioAssetID string   `json:"audioAssetId"`
	Title        string   `json:"title"`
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

	hasAudio := false
	if aid := strings.TrimSpace(body.AudioAssetID); aid != "" {
		a, aErr := h.assets.Get(ctx, aid)
		if aErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "audio asset not found: " + aErr.Error()})
			return
		}
		audioPath, pErr := h.assets.FilePath(a)
		if pErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "audio asset path error: " + pErr.Error()})
			return
		}
		args = append(args, "-i", audioPath)
		hasAudio = true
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
	if hasAudio {
		args = append(args, "-c:a", "aac", "-shortest")
	}
	args = append(args, outPath)

	cmd := exec.CommandContext(ctx, ffmpegPath, args...)
	if output, runErr := cmd.CombinedOutput(); runErr != nil {
		msg := strings.TrimSpace(string(output))
		if len(msg) > 400 {
			msg = msg[len(msg)-400:]
		}
		c.JSON(http.StatusBadGateway, gin.H{"error": "ffmpeg motion export failed: " + msg})
		return
	}

	// Optional ffprobe verification of exported MP4 dimensions & integrity (M6-12)
	if ffprobePath, pErr := exec.LookPath("ffprobe"); pErr == nil {
		probeCmd := exec.CommandContext(ctx, ffprobePath,
			"-v", "error",
			"-select_streams", "v:0",
			"-show_entries", "stream=width,height",
			"-of", "json",
			outPath,
		)
		if probeOut, prErr := probeCmd.Output(); prErr == nil {
			var probe struct {
				Streams []struct {
					Width  int `json:"width"`
					Height int `json:"height"`
				} `json:"streams"`
			}
			if json.Unmarshal(probeOut, &probe) == nil && len(probe.Streams) > 0 {
				c.Header("X-Canvloom-Export-Verified", "true")
				c.Header("X-Canvloom-Export-Dims", fmt.Sprintf("%dx%d", probe.Streams[0].Width, probe.Streams[0].Height))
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
