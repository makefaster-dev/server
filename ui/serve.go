package ui

import (
	"embed"
	"encoding/json"
	"io/fs"
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
	"github.com/gotify/server/v3/model"
)

//go:embed build/*
var box embed.FS

type uiConfig struct {
	Register         bool              `json:"register"`
	Version          model.VersionInfo `json:"version"`
	LocalAuth        bool              `json:"localAuth"`
	OIDC             bool              `json:"oidc"`
	OIDCIDPName      string            `json:"oidcIdpName"`
	OIDCAutoRedirect bool              `json:"oidcAutoRedirect"`
}

// Register registers the ui on the root path.
func Register(
	r *gin.Engine,
	version model.VersionInfo,
	register bool,
	localAuthEnabled bool,
	oidcEnabled bool,
	oidcIDPName string,
	oidcAutoRedirect bool,
) {
	uiConfigBytes, err := json.Marshal(uiConfig{
		Version:          version,
		Register:         register,
		LocalAuth:        localAuthEnabled,
		OIDC:             oidcEnabled,
		OIDCIDPName:      oidcIDPName,
		OIDCAutoRedirect: oidcAutoRedirect,
	})
	if err != nil {
		panic(err)
	}

	replaceConfig := func(content string) string {
		return strings.Replace(content, "%CONFIG%", string(uiConfigBytes), 1)
	}

	ui := r.Group("/", gzip.Gzip(gzip.DefaultCompression))
	ui.GET("/", serveFile("index.html", "text/html", replaceConfig))
	ui.GET("/index.html", serveFile("index.html", "text/html", replaceConfig))
	ui.GET("/manifest.json", serveFile("manifest.json", "application/json", noop))

	subBox, err := fs.Sub(box, "build")
	if err != nil {
		panic(err)
	}
	fileServer := http.FileServer(http.FS(subBox))
	ui.GET("/static/*any", func(ctx *gin.Context) {
		if contentHashedName.MatchString(ctx.Param("any")) {
			// Content-hashed files never change under the same name, so
			// repeat visits can skip the request entirely.
			ctx.Header("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			ctx.Header("Cache-Control", "public, max-age=3600")
		}
		fileServer.ServeHTTP(ctx.Writer, ctx.Request)
	})
}

// contentHashedName matches the build-time content hash the bundler puts
// before the file extension (e.g. index-h2u5W5Ox.js).
var contentHashedName = regexp.MustCompile(`-[A-Za-z0-9_-]{8}\.[a-z0-9]+$`)

func noop(s string) string {
	return s
}

func serveFile(name, contentType string, convert func(string) string) gin.HandlerFunc {
	content, err := box.ReadFile("build/" + name)
	if err != nil {
		panic(err)
	}
	converted := convert(string(content))
	return func(ctx *gin.Context) {
		ctx.Header("Content-Type", contentType)
		// A short freshness window lets repeat visits skip the request while
		// still picking up configuration or version changes quickly.
		ctx.Header("Cache-Control", "private, max-age=300")
		ctx.String(200, converted)
	}
}
