package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/apizeno/Canvloom/internal/subject"
	"github.com/gin-gonic/gin"
)

// --- Subjects (Character / Product / Style Consistency Library) ---

func (h *Handlers) ListSubjects(c *gin.Context) {
	items, err := h.subjects.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"subjects": items})
}

func (h *Handlers) CreateSubject(c *gin.Context) {
	var in subject.Input
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	item, err := h.subjects.Create(c.Request.Context(), in)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *Handlers) UpdateSubject(c *gin.Context) {
	var in subject.Input
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	item, err := h.subjects.Update(c.Request.Context(), c.Param("id"), in)
	if errors.Is(err, subject.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "subject not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handlers) DeleteSubject(c *gin.Context) {
	err := h.subjects.Delete(c.Request.Context(), c.Param("id"))
	if errors.Is(err, subject.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "subject not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

// --- Storyboard Timeline Video Composer (Local FFmpeg) ---

func (h *Handlers) ComposeCapabilities(c *gin.Context) {
	_, err := exec.LookPath("ffmpeg")
	c.JSON(http.StatusOK, gin.H{
		"ffmpegAvailable": err == nil,
	})
}

type composeClipInput struct {
	AssetID     string `json:"assetId"`
	DurationSec int    `json:"durationSec"`
}

// ComposeStoryboardVideo stitches image/video clips and an optional audio track into a single local MP4 asset via ffmpeg.
func (h *Handlers) ComposeStoryboardVideo(c *gin.Context) {
	ffmpegPath, err := exec.LookPath("ffmpeg")
	if err != nil {
		c.JSON(http.StatusNotImplemented, gin.H{
			"error":         "ffmpeg is not installed on this machine",
			"ffmpegMissing": true,
		})
		return
	}

	var body struct {
		Clips        []composeClipInput `json:"clips"`
		AudioAssetID string             `json:"audioAssetId"`
		Width        int                `json:"width"`
		Height       int                `json:"height"`
		FPS          int                `json:"fps"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	if len(body.Clips) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "at least one clip is required"})
		return
	}
	if len(body.Clips) > 20 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "maximum 20 clips per export"})
		return
	}

	width := body.Width
	height := body.Height
	if width <= 0 || width > 1920 {
		width = 1280
	}
	if height <= 0 || height > 1920 {
		height = 720
	}
	fps := body.FPS
	if fps <= 0 || fps > 60 {
		fps = 24
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Minute)
	defer cancel()

	args := make([]string, 0, len(body.Clips)*6+16)
	filterParts := make([]string, 0, len(body.Clips)+2)
	concatInputs := make([]string, 0, len(body.Clips))

	for i, clip := range body.Clips {
		a, err := h.assets.Get(ctx, strings.TrimSpace(clip.AssetID))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("clip %d asset error: %v", i+1, err)})
			return
		}
		path, err := h.assets.FilePath(a)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("clip %d path error: %v", i+1, err)})
			return
		}
		mimeLower := strings.ToLower(a.MimeType)
		if strings.HasPrefix(mimeLower, "image/") {
			dur := clip.DurationSec
			if dur <= 0 || dur > 30 {
				dur = 4
			}
			args = append(args, "-loop", "1", "-t", fmt.Sprintf("%d", dur), "-i", path)
		} else if strings.HasPrefix(mimeLower, "video/") {
			args = append(args, "-i", path)
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("clip %d is neither image nor video (%s)", i+1, a.MimeType)})
			return
		}

		label := fmt.Sprintf("[v%d]", i)
		filterParts = append(filterParts, fmt.Sprintf(
			"[%d:v]scale=%d:%d:force_original_aspect_ratio=decrease,pad=%d:%d:(ow-iw)/2:(oh-ih)/2,setsar=1,fps=%d,format=yuv420p%s",
			i, width, height, width, height, fps, label,
		))
		concatInputs = append(concatInputs, label)
	}

	hasAudio := false
	audioInputIdx := len(body.Clips)
	if aid := strings.TrimSpace(body.AudioAssetID); aid != "" {
		a, err := h.assets.Get(ctx, aid)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "audio asset error: " + err.Error()})
			return
		}
		path, err := h.assets.FilePath(a)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "audio asset path error: " + err.Error()})
			return
		}
		args = append(args, "-i", path)
		hasAudio = true
	}

	tmpDir, err := os.MkdirTemp("", "canvloom-compose-*")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "create temp dir: " + err.Error()})
		return
	}
	defer os.RemoveAll(tmpDir)
	outPath := filepath.Join(tmpDir, "storyboard.mp4")

	filterParts = append(filterParts, fmt.Sprintf("%sconcat=n=%d:v=1:a=0[vout]", strings.Join(concatInputs, ""), len(body.Clips)))
	args = append(args,
		"-y",
		"-filter_complex", strings.Join(filterParts, ";"),
		"-map", "[vout]",
	)
	if hasAudio {
		args = append(args, "-map", fmt.Sprintf("%d:a:0", audioInputIdx), "-c:a", "aac", "-shortest")
	}
	args = append(args, "-c:v", "libx264", "-pix_fmt", "yuv420p", "-movflags", "+faststart", outPath)

	cmd := exec.CommandContext(ctx, ffmpegPath, args...)
	if output, runErr := cmd.CombinedOutput(); runErr != nil {
		msg := strings.TrimSpace(string(output))
		if len(msg) > 400 {
			msg = msg[len(msg)-400:]
		}
		c.JSON(http.StatusBadGateway, gin.H{"error": "ffmpeg compose failed: " + msg})
		return
	}

	f, err := os.Open(outPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "open composed video: " + err.Error()})
		return
	}
	defer f.Close()

	saved, err := h.assets.SaveFromReader(ctx, f, "storyboard.mp4", "video/mp4", "composed")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "save composed video: " + err.Error()})
		return
	}
	c.JSON(http.StatusCreated, saved)
}
