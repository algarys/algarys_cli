package templates

import (
	"os"
	"path/filepath"
	"testing"
)

func TestArquivosDoAgenteExistemNosDoisFrameworks(t *testing.T) {
	for _, framework := range []string{"openai-agents", "langgraph"} {
		t.Run(framework, func(t *testing.T) {
			dest := t.TempDir()
			if err := RenderProject(dest, NewData("meu-projeto", false, framework)); err != nil {
				t.Fatal(err)
			}
			for _, path := range []string{
				"app/ia/agents/assistente.py",
				"app/ia/agents/tools/hora.py",
				"app/ia/prompts/assistente.md",
				"app/ia/services/atendimento.py",
			} {
				info, err := os.Stat(filepath.Join(dest, filepath.FromSlash(path)))
				if err != nil {
					t.Errorf("arquivo %s: %v", path, err)
				} else if !info.Mode().IsRegular() {
					t.Errorf("%s não é um arquivo regular", path)
				}
			}
		})
	}
}
