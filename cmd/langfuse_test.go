package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/algarys/algarys_cli/templates"
)

func generateLangfuseProject(t *testing.T, frontend bool) string {
	t.Helper()
	dest := filepath.Join(t.TempDir(), "projeto")
	replaceCommandRunner(t, func(dir, stdin, name string, args ...string) (string, error) {
		return "", nil
	})
	for _, step := range projectSteps(ProjectConfig{Name: dest, PythonVersion: "3.12", TemFrontend: frontend, Framework: "openai-agents"}, "projeto") {
		if err := step.action(); err != nil {
			t.Fatalf("%s: %v", step.message, err)
		}
	}
	return dest
}

func readLangfuseFile(t *testing.T, dest, name string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(dest, filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func TestGeneratedExamplesDeclareLangfuse(t *testing.T) {
	dest := generateLangfuseProject(t, false)
	for name, environment := range map[string]string{".env.example": "development", "stack.env.example": "homolog"} {
		t.Run(name, func(t *testing.T) {
			content := readLangfuseFile(t, dest, name)
			for key, want := range map[string]string{
				"LANGFUSE_PUBLIC_KEY": "", "LANGFUSE_SECRET_KEY": "",
				"LANGFUSE_BASE_URL":            templates.LangfuseBaseURL,
				"LANGFUSE_TRACING_ENVIRONMENT": environment,
				"IA_MODEL":                     "gpt-6.2-sol",
			} {
				matches := regexp.MustCompile(`(?m)^`+key+`=([^\r\n]*)\r?$`).FindAllStringSubmatch(content, -1)
				if len(matches) != 1 || strings.Trim(matches[0][1], `"'`) != want {
					t.Errorf("%s: esperado exatamente um %s=%s; encontrado %v", name, key, want, matches)
				}
			}
			if name == ".env.example" && !regexp.MustCompile(`(?mi)^#.*gpt-6\.2-astra.*$`).MatchString(content) {
				t.Error(".env.example deve citar gpt-6.2-astra em comentário")
			}
			if name == "stack.env.example" {
				for _, term := range []string{"cliente", "producao", "LANGFUSE_BASE_URL"} {
					if !regexp.MustCompile(`(?mi)^#.*` + term + `.*$`).MatchString(content) {
						t.Errorf("comentários da stack devem orientar produção: falta %s", term)
					}
				}
			}
		})
	}
}

func TestGeneratedProjectDocumentsLangfuseWithAndWithoutFrontend(t *testing.T) {
	for _, frontend := range []bool{false, true} {
		t.Run(fmt.Sprintf("frontend=%t", frontend), func(t *testing.T) {
			dest := generateLangfuseProject(t, frontend)
			adr := strings.ToLower(readLangfuseFile(t, dest, "docs/adr/0004-langfuse-compartilhado-fora-de-producao.md"))
			for _, term := range []string{
				"desenvolvimento e homolog usam a instância compartilhada",
				"produção usa uma instância própria do cliente",
				"repositório", "langfuse_tracing_environment", "servidor",
			} {
				if !strings.Contains(adr, term) {
					t.Errorf("ADR deve explicar a separação das instâncias: falta %q", term)
				}
			}
			readme := readLangfuseFile(t, dest, "README.md")
			section := regexp.MustCompile(`(?m)^## Observabilidade[^\n]*\n`).FindStringIndex(readme)
			if section == nil {
				t.Fatal("README.md sem seção Observabilidade")
			}
			observability := readme[section[1]:]
			if end := regexp.MustCompile(`(?m)^## `).FindStringIndex(observability); end != nil {
				observability = observability[:end[0]]
			}
			for _, term := range []string{"LANGFUSE_PUBLIC_KEY", "LANGFUSE_SECRET_KEY", "LANGFUSE_BASE_URL", "LANGFUSE_TRACING_ENVIRONMENT", ".env", "stack"} {
				if !strings.Contains(observability, term) {
					t.Errorf("seção Observabilidade sem %q", term)
				}
			}
			for _, term := range []string{"criar", "projeto", "chaves", "instância", "preench"} {
				if !strings.Contains(strings.ToLower(observability), term) {
					t.Errorf("seção Observabilidade deve orientar configuração: falta %q", term)
				}
			}
		})
	}
}
