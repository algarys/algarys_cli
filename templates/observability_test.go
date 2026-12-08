package templates

import (
	"fmt"
	"os"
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
				for _, testFramework := range []string{"openai-agents", "langgraph"} {
					filename := "test_observability_langgraph.py"
					if testFramework == "openai-agents" {
						filename = "test_observability_openai_agents.py"
					}
					path := filepath.Join(dest, "tests/unit/core", filename)
					info, err := os.Stat(path)
					if testFramework == framework {
						if err != nil {
							t.Errorf("teste de %s não foi renderizado: %v", framework, err)
						} else if !info.Mode().IsRegular() {
							t.Errorf("%s não é um arquivo regular", path)
						}
					} else if !os.IsNotExist(err) {
						t.Errorf("teste de %s deve estar ausente para %s; erro = %v", testFramework, framework, err)
					}
				}
			})
		}
	}
}
