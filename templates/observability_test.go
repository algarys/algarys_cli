package templates

import (
	"fmt"
	"path/filepath"
	"regexp"
	"testing"
)

func TestObservabilidadeRenderizadaPorFrameworkComESemFrontend(t *testing.T) {
	for _, framework := range []string{"openai-agents", "langgraph"} {
		for _, frontend := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/frontend=%t", framework, frontend), func(t *testing.T) {
				dest := t.TempDir()
				if err := RenderProject(dest, NewData("meu-projeto", frontend, framework)); err != nil {
					t.Fatal(err)
				}
				content := readFile(t, filepath.Join(dest, "app/core/observability.py"))
				for _, name := range []string{"setup_observability", "shutdown_observability", "observability_enabled"} {
					if !regexp.MustCompile(`(?m)^def ` + name + `\(`).MatchString(content) {
						t.Errorf("observability.py não define %s", name)
					}
				}
				hasCallbacks := regexp.MustCompile(`(?m)^def callbacks\(`).MatchString(content)
				if hasCallbacks != (framework == "langgraph") {
					t.Errorf("callbacks presente = %v para %s", hasCallbacks, framework)
				}
			})
		}
	}
}
