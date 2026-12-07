package cmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestProjetoGeradoPassaNosPortoes(t *testing.T) {
	if os.Getenv("ALGARYS_E2E") != "1" {
		t.Skip("defina ALGARYS_E2E=1 para instalar dependências e verificar o projeto gerado")
	}
	for _, tool := range []string{"uv", "git"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Fatalf("%s não está disponível: %v", tool, err)
		}
	}

	for _, framework := range []string{"openai-agents", "langgraph"} {
		tc := struct {
			name   string
			config ProjectConfig
		}{
			name: framework,
			config: ProjectConfig{
				Name:          "meu-projeto",
				Description:   "Projeto de teste",
				PythonVersion: "3.12",
				TemFrontend:   false,
				Framework:     framework,
			},
		}
		t.Run(tc.name, func(t *testing.T) {
			for _, key := range []string{
				"OPENAI_API_KEY", "ANTHROPIC_API_KEY",
				"LANGFUSE_PUBLIC_KEY", "LANGFUSE_SECRET_KEY",
			} {
				t.Setenv(key, "")
				if err := os.Unsetenv(key); err != nil {
					t.Fatal(err)
				}
			}
			for key, value := range map[string]string{
				"GIT_AUTHOR_NAME":     "Teste",
				"GIT_AUTHOR_EMAIL":    "teste@example.com",
				"GIT_COMMITTER_NAME":  "Teste",
				"GIT_COMMITTER_EMAIL": "teste@example.com",
				"GIT_CONFIG_COUNT":    "1",
				"GIT_CONFIG_KEY_0":    "commit.gpgsign",
				"GIT_CONFIG_VALUE_0":  "false",
			} {
				t.Setenv(key, value)
			}

			previousDir, err := os.Getwd()
			if err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			if err := os.Chdir(root); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := os.Chdir(previousDir); err != nil {
					t.Errorf("restaurar diretório: %v", err)
				}
			})

			replaceCommandRunner(t, executeCommand)
			for _, step := range projectSteps(tc.config, "meu_projeto") {
				if err := step.action(); err != nil {
					t.Fatalf("%s: %v", step.message, err)
				}
			}

			for _, args := range [][]string{
				{"sync", "--all-extras"},
				{"run", "ruff", "check", "."},
				{"run", "ruff", "format", "--check", "."},
				{"run", "mypy", "app/"},
				{"run", "pytest", "tests", "--cov"},
			} {
				command := exec.Command("uv", args...)
				command.Dir = filepath.Join(root, tc.config.Name)
				output, err := command.CombinedOutput()
				if err != nil {
					t.Fatalf("uv %s: %v\n%s", strings.Join(args, " "), err, output)
				}
			}
		})
	}
}
