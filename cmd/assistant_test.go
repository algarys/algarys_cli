package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func generateAssistantProject(t *testing.T, framework string) string {
	t.Helper()
	dir := t.TempDir()
	replaceCommandRunner(t, func(dir, stdin, name string, args ...string) (string, error) {
		return "", nil
	})
	config := ProjectConfig{Name: dir, PythonVersion: "3.12", Framework: framework}
	for _, step := range projectSteps(config, "exemplo") {
		if err := step.action(); err != nil {
			t.Fatalf("%s: %v", step.message, err)
		}
	}
	return dir
}

func TestProjetoGeradoNaoTrazClassesBaseAntigas(t *testing.T) {
	for _, framework := range []string{"openai-agents", "langgraph"} {
		t.Run(framework, func(t *testing.T) {
			dir := generateAssistantProject(t, framework)
			for _, path := range []string{"app/ia/agents/base.py", "app/ia/agents/tools/_shared/base.py"} {
				if _, err := os.Stat(filepath.Join(dir, path)); !os.IsNotExist(err) {
					t.Errorf("%s deveria estar ausente; stat: %v", path, err)
				}
			}
		})
	}
}

func TestReadmeDocumentaFrameworkEscolhido(t *testing.T) {
	for _, tc := range []struct{ framework, nome, outro string }{
		{"openai-agents", "OpenAI Agents SDK", "LangGraph"},
		{"langgraph", "LangGraph", "OpenAI Agents SDK"},
	} {
		t.Run(tc.framework, func(t *testing.T) {
			dir := generateAssistantProject(t, tc.framework)
			raw, err := os.ReadFile(filepath.Join(dir, "README.md"))
			if err != nil {
				t.Fatal(err)
			}
			_, section, found := strings.Cut(string(raw), "\n## Agentes\n")
			if !found {
				t.Fatal("README sem seção Agentes")
			}
			section, _, _ = strings.Cut(section, "\n## ")
			if strings.Contains(section, tc.outro) {
				t.Errorf("seção Agentes contém o outro framework %q", tc.outro)
			}
			for _, want := range []string{tc.nome, "app/ia/agents/assistente.py", "app/ia/agents/tools/", "app/ia/prompts/"} {
				if !strings.Contains(section, want) {
					t.Errorf("seção Agentes não contém %q", want)
				}
			}
		})
	}
}
