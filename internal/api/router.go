package api

import (
	"database/sql"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/apizeno/Canvloom/internal/asset"
	"github.com/apizeno/Canvloom/internal/config"
	"github.com/apizeno/Canvloom/internal/credential"
	"github.com/apizeno/Canvloom/internal/model"
	motionblender "github.com/apizeno/Canvloom/internal/motion/blender"
	"github.com/apizeno/Canvloom/internal/motion/knowledge"
	"github.com/apizeno/Canvloom/internal/project"
	"github.com/apizeno/Canvloom/internal/provider"
	"github.com/apizeno/Canvloom/internal/router"
	"github.com/apizeno/Canvloom/internal/scheduler"
	"github.com/apizeno/Canvloom/internal/subject"
	"github.com/apizeno/Canvloom/internal/usage"
	"github.com/apizeno/Canvloom/internal/version"
	"github.com/gin-gonic/gin"
)

// Version exposes the canonical application version from root VERSION for backward compatibility.
var Version = version.DefaultVersion()

// NewRouter constructs the HTTP router for Canvloom API and optional static frontend.
func NewRouter(
	cfg config.Config,
	db *sql.DB,
	creds *credential.Store,
	sched *scheduler.Scheduler,
) *gin.Engine {
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	r.Use(corsMiddleware(cfg))

	projectSvc := project.NewService(db)
	providerSvc := provider.NewService(db, creds)
	modelSvc := model.NewService(db)
	routingEng := router.NewEngine(modelSvc, providerSvc)
	usageSvc := usage.NewService(db, modelSvc)
	assetSvc := asset.NewService(db, cfg.AssetsDir)
	subjectSvc := subject.NewService(db)
	if sched == nil {
		sched = scheduler.New(db, providerSvc, assetSvc, nil)
	}
	h := NewHandlers(db, projectSvc, providerSvc, modelSvc, routingEng, usageSvc, assetSvc, subjectSvc, sched, knowledge.NewStore(db))
	h.blenderWorker = motionblender.NewWorker(cfg.DataDir)

	v1 := r.Group("/api/v1")
	{
		v1.GET("/health", func(c *gin.Context) {
			vinfo := version.Current()
			if err := db.PingContext(c.Request.Context()); err != nil {
				c.JSON(http.StatusServiceUnavailable, gin.H{
					"status":       "degraded",
					"db":           "error",
					"version":      vinfo.Version,
					"fullVersion":  vinfo.FullVersion,
					"commit":       vinfo.GitCommit,
					"commitTime":   vinfo.CommitTime,
					"buildDate":    vinfo.BuildDate,
					"buildChannel": vinfo.BuildChannel,
					"isRelease":    vinfo.IsRelease,
					"dirty":        vinfo.Dirty,
					"time":         time.Now().UTC().Format(time.RFC3339),
				})
				return
			}

			c.JSON(http.StatusOK, gin.H{
				"status":       "ok",
				"service":      "canvloom",
				"db":           "ok",
				"version":      vinfo.Version,
				"fullVersion":  vinfo.FullVersion,
				"commit":       vinfo.GitCommit,
				"commitTime":   vinfo.CommitTime,
				"buildDate":    vinfo.BuildDate,
				"buildChannel": vinfo.BuildChannel,
				"isRelease":    vinfo.IsRelease,
				"dirty":        vinfo.Dirty,
				"time":         time.Now().UTC().Format(time.RFC3339),
			})
		})

		// Projects & Canvas
		v1.GET("/projects", h.ListProjects)
		v1.POST("/projects", h.CreateProject)
		v1.POST("/projects/import", h.ImportProject)
		v1.GET("/projects/:id", h.GetProject)
		v1.GET("/projects/:id/export", h.ExportProject)
		v1.PUT("/projects/:id", h.UpdateProject)
		v1.PUT("/projects/:id/canvas", h.SaveCanvas)
		v1.DELETE("/projects/:id", h.DeleteProject)

		// Node Runs & Multimodal Execution
		v1.POST("/projects/:id/nodes/:nodeId/stream", h.StreamTextNode)
		v1.POST("/projects/:id/nodes/:nodeId/image", h.RunImageNode)
		v1.POST("/projects/:id/nodes/:nodeId/audio", h.RunAudioNode)
		v1.POST("/projects/:id/nodes/:nodeId/video", h.SubmitVideoNode)
		v1.GET("/projects/:id/nodes/:nodeId/runs", h.ListNodeRuns)

		// Persistent Tasks & SSE Event Stream
		v1.GET("/tasks", h.ListTasks)
		v1.GET("/tasks/:id", h.GetTask)
		v1.POST("/tasks/:id/cancel", h.CancelTask)
		v1.POST("/tasks/:id/retry", h.RetryTask)
		v1.GET("/events", h.StreamEvents)

		// Local Assets
		v1.GET("/assets", h.ListAssets)
		v1.POST("/assets", h.UploadAsset)
		v1.POST("/assets/glb", h.UploadGLBAsset)
		v1.POST("/assets/import", h.ImportAsset)
		v1.GET("/assets/:id/content", h.GetAssetContent)
		v1.DELETE("/assets/:id", h.DeleteAsset)

		// Optional External Extensions (M4.5-C2 / M5 Blender Worker & Managed Extension Contract)
		v1.GET("/extensions/blender", h.GetBlenderExtension)
		v1.POST("/extensions/blender/detect", h.DetectBlenderExtension)
		v1.PUT("/extensions/blender/config", h.ConfigureBlenderExtension)
		v1.POST("/extensions/blender/install", h.StartBlenderInstall)
		v1.POST("/extensions/blender/install/cancel", h.CancelBlenderInstall)
		v1.DELETE("/extensions/blender/install", h.UninstallManagedBlender)
		v1.POST("/extensions/blender/export-assembly", h.ExportBlenderAssemblyGLB)

		// Providers & Channels
		v1.GET("/providers", h.ListProviders)
		v1.POST("/providers", h.CreateProvider)
		v1.PUT("/providers/:id", h.UpdateProvider)
		v1.DELETE("/providers/:id", h.DeleteProvider)
		v1.GET("/providers/:id/models", h.ListProviderModels)
		v1.POST("/providers/:id/channels/:channelId/test", h.TestProviderChannel)

		// Model Registry & Usage
		v1.GET("/models", h.ListModels)
		v1.POST("/models", h.CreateModel)
		v1.PUT("/models/:id", h.UpdateModel)
		v1.DELETE("/models/:id", h.DeleteModel)
		v1.GET("/usage", h.GetUsage)

		// AI Director & Prompt-to-Canvas Agent
		v1.POST("/director/clarify", h.DirectorClarify)
		v1.POST("/director/refine", h.DirectorRefine)
		v1.POST("/agent/plan", h.AgentPlanWorkflow)

		// Subject / Character Consistency Library
		v1.GET("/subjects", h.ListSubjects)
		v1.POST("/subjects", h.CreateSubject)
		v1.PUT("/subjects/:id", h.UpdateSubject)
		v1.DELETE("/subjects/:id", h.DeleteSubject)

		// Storyboard Timeline Video Composer
		v1.GET("/compose/capabilities", h.ComposeCapabilities)
		v1.POST("/compose/video", h.ComposeStoryboardVideo)

		// Canvloom Motion (AI Programmatic Motion Graphics)
		v1.GET("/motion/capabilities", h.MotionCapabilities)
		v1.GET("/motion/templates", h.ListMotionTemplates)
		v1.POST("/motion/templates/select", h.SelectMotionTemplate)
		v1.POST("/motion/templates/parameterize", h.ParameterizeMotionTemplate)
		v1.POST("/motion/templates/instantiate", h.InstantiateMotionTemplate)
		v1.GET("/motion/skills", h.ListMotionSkills)
		v1.GET("/motion/resources", h.ListMotionResources)
		v1.GET("/motion/knowledge/candidates", h.ListMotionKnowledgeCandidates)
		v1.POST("/motion/knowledge/candidates", h.CreateMotionKnowledgeCandidate)
		v1.PATCH("/motion/knowledge/candidates/:id", h.UpdateMotionKnowledgeCandidateMetadata)
		v1.PUT("/motion/knowledge/candidates/:id/status", h.SetMotionKnowledgeCandidateStatus)
		v1.POST("/motion/knowledge/candidates/:id/rollback", h.RollbackMotionKnowledgeCandidate)
		v1.POST("/motion/generate", h.GenerateMotion)
		v1.POST("/motion/styleframes/upload", h.UploadMotionStyleframe)
		v1.POST("/motion/refine", h.RefineMotion)
		v1.POST("/motion/critique", h.CritiqueMotion)
		v1.POST("/motion/integrity-check", h.CheckMotionIntegrity)
		v1.POST("/motion/runs/audit", h.CreateManualAuditRun)
		v1.POST("/motion/runs/design", h.CreateMotionDesignRun)
		v1.POST("/motion/runs/:runId/select-concept", h.SelectMotionConcept)
		v1.POST("/motion/runs/:runId/styleframes/:sfId/render", h.SubmitStyleframeRender)
		v1.POST("/motion/runs/:runId/implement", h.ImplementMotionRun)
		v1.POST("/motion/runs/:runId/critique", h.CritiqueMotionRun)
		v1.POST("/motion/runs/:runId/repair", h.RepairMotionRun)
		v1.POST("/motion/runs/:runId/patch", h.PatchMotionRun)
		v1.POST("/motion/runs/:runId/patch/verify", h.VerifyMotionPatchRun)
		v1.POST("/motion/runs/:runId/rollback", h.RollbackMotionRun)
		v1.POST("/motion/runs/:runId/finalize", h.FinalizeMotionRun)
		v1.POST("/motion/export-mp4", h.ExportMotionMP4)
	}

	if cfg.StaticDir != "" {
		mountSPA(r, cfg.StaticDir)
	}

	return r
}

func corsMiddleware(cfg config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" && (cfg.Env != "production" || origin == cfg.AllowedOrigin) {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func mountSPA(r *gin.Engine, staticDir string) {
	indexPath := filepath.Join(staticDir, "index.html")
	r.NoRoute(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			c.JSON(http.StatusNotFound, gin.H{"error": "endpoint not found"})
			return
		}

		cleanPath := filepath.Clean(strings.TrimPrefix(c.Request.URL.Path, "/"))
		candidate := filepath.Join(staticDir, cleanPath)
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			c.File(candidate)
			return
		}
		c.File(indexPath)
	})
}
