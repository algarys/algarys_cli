package templates

import (
	"embed"
	"fmt"
)

//go:embed all:project
var projectFS embed.FS

func RenderProject(dest string, data Data) error {
	if !frameworks[data.Framework] {
		return fmt.Errorf("framework de agentes desconhecido: %q", data.Framework)
	}
	return render(projectFS, dest, data)
}
