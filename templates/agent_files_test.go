package templates

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestArquivosDoAgenteExistemNosDoisFrameworks(t *testing.T) {
	for _, framework := range []string{"openai-agents", "langgraph"} {
		var semFrontend map[string]string
		for _, frontend := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/frontend=%t", framework, frontend), func(t *testing.T) {
				dest := t.TempDir()
				if err := RenderProject(dest, NewData("meu-projeto", frontend, framework)); err != nil {
					t.Fatal(err)
				}
				arquivos := map[string]string{}
				for _, path := range []string{
					"app/ia/agents/assistente.py",
					"app/ia/agents/tools/hora.py",
					"app/ia/prompts/assistente.md",
					"app/ia/services/atendimento.py",
				} {
					caminho := filepath.Join(dest, filepath.FromSlash(path))
					info, err := os.Stat(caminho)
					if err != nil {
						t.Errorf("arquivo %s: %v", path, err)
						continue
					}
					if !info.Mode().IsRegular() {
						t.Errorf("%s não é um arquivo regular", path)
						continue
					}
					conteudo, err := os.ReadFile(caminho)
					if err != nil {
						t.Fatal(err)
					}
					arquivos[path] = string(conteudo)
					if frontend && semFrontend != nil && arquivos[path] != semFrontend[path] {
						t.Errorf("%s mudou com frontend", path)
					}
				}
				if !frontend {
					semFrontend = arquivos
				}
				for _, variante := range []struct {
					framework string
					sufixo    string
				}{
					{"openai-agents", "openai_agents"},
					{"langgraph", "langgraph"},
				} {
					for _, prefixo := range []string{"test_atendimento_", "test_trace_"} {
						path := filepath.Join(dest, "tests/unit/ia", prefixo+variante.sufixo+".py")
						info, err := os.Stat(path)
						if variante.framework == framework {
							if err != nil {
								t.Errorf("teste %s não foi renderizado: %v", path, err)
							} else if !info.Mode().IsRegular() {
								t.Errorf("%s não é um arquivo regular", path)
							}
						} else if !os.IsNotExist(err) {
							t.Errorf("%s deve estar ausente para %s; erro = %v", path, framework, err)
						}
					}
				}
			})
		}
	}
}
