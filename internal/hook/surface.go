package hook

import "strings"

const (
	SurfaceCLI = "cli"
	SurfaceIDE = "ide"
	SurfaceApp = "app"
	SurfaceAny = "agy"
)

// DetectSurface determines which Antigravity product fired the hook based on
// the product-specific transcriptPath or artifactDirectoryPath fields.
func DetectSurface(transcriptPath, artifactDir string) (surface, label string) {
	combined := strings.ToLower(strings.ReplaceAll(transcriptPath+"|"+artifactDir, "\\", "/"))
	switch {
	case strings.Contains(combined, "/antigravity-cli/") || strings.HasSuffix(combined, "/antigravity-cli"):
		return SurfaceCLI, "CLI"
	case strings.Contains(combined, "/antigravity-ide/") || strings.HasSuffix(combined, "/antigravity-ide"):
		return SurfaceIDE, "IDE"
	case strings.Contains(combined, "/antigravity/") || strings.HasSuffix(combined, "/antigravity"):
		return SurfaceApp, "App"
	default:
		return SurfaceAny, "Antigravity"
	}
}
