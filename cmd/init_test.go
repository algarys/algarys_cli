package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/algarys/algarys_cli/templates"
)

func TestProjectStepsSyncUVAfterFilesAndBeforeInitialCommit(t *testing.T) {
	projectDir := filepath.Join(t.TempDir(), "meu-projeto")
	if err := os.MkdirAll(projectDir, 0755); err != nil {
		t.Fatal(err)
	}

	var calls []string
	replaceCommandRunner(t, func(dir, stdin, name string, args ...string) (string, error) {
		if name == "uv" {
			for _, generated := range []string{
				"pyproject.toml",
				filepath.Join(".github", "workflows", "enforce-dev-source-to-main.yml"),
				filepath.Join(".github", "pull_request_template.md"),
				filepath.Join("scripts", "gerar_contrato.py"),
			} {
				if _, err := os.Stat(filepath.Join(dir, generated)); err != nil {
					t.Errorf("%s deveria existir antes do uv sync: %v", generated, err)
				}
			}
		}
		calls = append(calls, strings.Join(append([]string{name}, args...), " "))
		return "", nil
	})

	config := ProjectConfig{Framework: "openai-agents", Name: projectDir, PythonVersion: "3.12"}
	for _, step := range projectSteps(config, "meu_projeto") {
		if err := step.action(); err != nil {
			t.Fatalf("%s: %v", step.message, err)
		}
	}

	want := []string{
		"uv sync",
		"uv run python scripts/gerar_contrato.py",
		"git init -q -b main",
		"git add .",
		"git commit -q -m Initial commit - Algarys project structure",
		"git branch dev",
	}
	if strings.Join(calls, "\n") != strings.Join(want, "\n") {
		t.Errorf("comandos = %q, want %q", calls, want)
	}
}

func generatedConfigFile(t *testing.T, name string) string {
	t.Helper()
	projectDir := filepath.Join(t.TempDir(), "project")
	if err := os.MkdirAll(projectDir, 0755); err != nil {
		t.Fatal(err)
	}
	if name == "pyproject.toml" {
		if err := templates.RenderProject(projectDir, templates.NewData("meu-projeto", false, "openai-agents")); err != nil {
			t.Fatal(err)
		}
	} else {
		createConfigFiles(projectDir, "meu_projeto", "Descrição", "3.12", "openai-agents")
	}
	content, err := os.ReadFile(filepath.Join(projectDir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func TestGeneratedProjectDependsOnPostgresAndAlembic(t *testing.T) {
	pyproject := generatedConfigFile(t, "pyproject.toml")
	for _, dep := range []string{`"sqlalchemy[asyncio]>=`, `"asyncpg>=`, `"alembic>=`} {
		if !strings.Contains(pyproject, dep) {
			t.Errorf("pyproject.toml não declara %s", dep)
		}
	}

	envExample := generatedConfigFile(t, ".env.example")
	if !strings.Contains(envExample, "DATABASE_URL=postgresql+asyncpg://") {
		t.Errorf(".env.example deveria usar o driver asyncpg:\n%s", envExample)
	}
}

func TestEnvExampleDatabaseURLMatchesLocalCompose(t *testing.T) {
	projectDir := filepath.Join(t.TempDir(), "meu-projeto")
	if err := os.MkdirAll(projectDir, 0755); err != nil {
		t.Fatal(err)
	}
	replaceCommandRunner(t, func(dir, stdin, name string, args ...string) (string, error) {
		return "", nil
	})
	for _, step := range projectSteps(ProjectConfig{Framework: "openai-agents", Name: projectDir, PythonVersion: "3.12"}, "meu_projeto") {
		if err := step.action(); err != nil {
			t.Fatalf("%s: %v", step.message, err)
		}
	}

	envExample, err := os.ReadFile(filepath.Join(projectDir, ".env.example"))
	if err != nil {
		t.Fatal(err)
	}
	match := regexp.MustCompile(`DATABASE_URL=postgresql\+asyncpg://([^:]+):([^@]+)@localhost:(\d+)/(\S+)`).FindStringSubmatch(string(envExample))
	if match == nil {
		t.Fatalf(".env.example sem DATABASE_URL local:\n%s", envExample)
	}
	compose, err := os.ReadFile(filepath.Join(projectDir, "docker-compose.yml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{
		"POSTGRES_USER: " + match[1],
		"POSTGRES_PASSWORD: " + match[2],
		fmt.Sprintf(`- "127.0.0.1:%s:5432"`, match[3]),
		"POSTGRES_DB: " + match[4],
	} {
		if !strings.Contains(string(compose), expected) {
			t.Errorf("docker-compose.yml não bate com o DATABASE_URL do .env.example: falta %q", expected)
		}
	}
}

func TestGeneratedReadmeExplainsLocalAndProductionCompose(t *testing.T) {
	readme := generatedConfigFile(t, "README.md")
	for _, expected := range []string{
		"cp .env.example .env\ndocker compose up -d --wait",
		"- [Docker](https://docs.docker.com/get-docker/)",
		"`docker-compose.yml`",
		"`docker-compose.prod.yml`",
		"Portainer",
	} {
		if !strings.Contains(readme, expected) {
			t.Errorf("README.md não contém %q", expected)
		}
	}
}

func TestGeneratedProjectRequiresFullCoverage(t *testing.T) {
	pyproject := generatedConfigFile(t, "pyproject.toml")
	for _, expected := range []string{
		"[tool.coverage.report]\nfail_under = 100",
		`source = ["app", "scripts"]`,
		`"scripts/verificar_stack.py"`,
		`"app/__main__.py"`,
		`"app/ia/*"`,
		`"app/shared/contracts/base.py"`,
		`"app/api/application/interfaces/repository.py"`,
		`"app/api/domain/entities/base.py"`,
	} {
		if !strings.Contains(pyproject, expected) {
			t.Errorf("pyproject.toml não contém %q", expected)
		}
	}
}

func TestProjectStepsPreserveDescriptionAndPythonVersionInPyproject(t *testing.T) {
	projectDir := filepath.Join(t.TempDir(), "meu-projeto")
	replaceCommandRunner(t, func(dir, stdin, name string, args ...string) (string, error) {
		return "", nil
	})
	config := ProjectConfig{
		Framework:     "openai-agents",
		Name:          projectDir,
		Description:   "Projeto de teste com descrição personalizada",
		PythonVersion: "3.11",
	}
	for _, step := range projectSteps(config, "meu_projeto") {
		if err := step.action(); err != nil {
			t.Fatalf("%s: %v", step.message, err)
		}
	}

	content, err := os.ReadFile(filepath.Join(projectDir, "pyproject.toml"))
	if err != nil {
		t.Fatal(err)
	}
	pyproject := string(content)
	for _, expected := range []string{
		`description = "` + config.Description + `"`,
		`requires-python = ">=3.11"`,
	} {
		if !strings.Contains(pyproject, expected) {
			t.Errorf("pyproject.toml não contém %q", expected)
		}
	}
	mypySection := regexp.MustCompile(`(?m)^\[tool\.mypy\]\s*\n([^\[]*)`).FindStringSubmatch(pyproject)
	if mypySection == nil {
		t.Fatal("pyproject.toml não contém a seção [tool.mypy]")
	}
	if !strings.Contains(mypySection[1], `python_version = "3.11"`) {
		t.Errorf("[tool.mypy] não usa a versão do Python escolhida:\n%s", mypySection[1])
	}
}

func TestProjectStepsBuildImageWithChosenPythonVersion(t *testing.T) {
	projectDir := filepath.Join(t.TempDir(), "meu-projeto")
	if err := os.MkdirAll(projectDir, 0755); err != nil {
		t.Fatal(err)
	}
	replaceCommandRunner(t, func(dir, stdin, name string, args ...string) (string, error) {
		return "", nil
	})

	config := ProjectConfig{Framework: "openai-agents", Name: projectDir, PythonVersion: "3.11"}
	for _, step := range projectSteps(config, "meu_projeto") {
		if err := step.action(); err != nil {
			t.Fatalf("%s: %v", step.message, err)
		}
	}

	dockerfile, err := os.ReadFile(filepath.Join(projectDir, "Dockerfile"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(dockerfile), "FROM python:3.11-slim\n") {
		t.Errorf("Dockerfile deveria usar o Python escolhido:\n%s", dockerfile)
	}
}

func TestGeneratedGitignoreKeepsOpenAPIContract(t *testing.T) {
	gitignore := generatedConfigFile(t, ".gitignore")
	if !strings.Contains(gitignore, "\n!/openapi.json\n") {
		t.Errorf(".gitignore ignora o openapi.json da raiz:\n%s", gitignore)
	}
}

func TestGeneratedReadmeDocumentsPipeline(t *testing.T) {
	readme := generatedConfigFile(t, "README.md")
	for _, expected := range []string{
		"## Pipeline",
		"[`docs/adr/`](docs/adr/)",
		"| Merge na `dev` |",
		"| Merge na `main` vindo da `dev` |",
		"| Merge na `main` vindo de `hotfix/*` |",
		"`PORTAINER_URL`, `PORTAINER_STACK_ID`, `PORTAINER_ENDPOINT_ID`, `APP_URL`",
		"`PORTAINER_ACCESS_TOKEN`",
		"### Hotfix",
		"### Rollback",
		"Actions → Rollback → Run workflow",
		"`homolog` roda da `dev`",
		"`producao` roda da `main`",
	} {
		if !strings.Contains(readme, expected) {
			t.Errorf("README.md não contém %q", expected)
		}
	}
	if strings.Index(readme, "## Pipeline") > strings.Index(readme, "## Estrutura do Projeto") {
		t.Error("Pipeline deveria vir logo depois da governança de branches")
	}
}

func TestProjectStepsWithFrontendGenerateLockAndTypesBeforeInitialCommit(t *testing.T) {
	projectDir := filepath.Join(t.TempDir(), "meu-projeto")
	if err := os.MkdirAll(projectDir, 0755); err != nil {
		t.Fatal(err)
	}

	var calls []string
	replaceCommandRunner(t, func(dir, stdin, name string, args ...string) (string, error) {
		if name == "npm" {
			if dir != filepath.Join(projectDir, "frontend") {
				t.Errorf("npm rodou em %s, deveria rodar em frontend/", dir)
			}
			if _, err := os.Stat(filepath.Join(dir, "package.json")); err != nil {
				t.Errorf("package.json deveria existir antes do npm: %v", err)
			}
		}
		calls = append(calls, strings.Join(append([]string{name}, args...), " "))
		return "", nil
	})

	config := ProjectConfig{Framework: "openai-agents", Name: projectDir, PythonVersion: "3.12", TemFrontend: true}
	for _, step := range projectSteps(config, "meu_projeto") {
		if err := step.action(); err != nil {
			t.Fatalf("%s: %v", step.message, err)
		}
	}

	want := []string{
		"uv sync",
		"uv run python scripts/gerar_contrato.py",
		"npm install --no-audit --no-fund",
		"npm run types:api",
		"git init -q -b main",
	}
	if got := strings.Join(calls[:len(want)], "\n"); got != strings.Join(want, "\n") {
		t.Errorf("comandos = %q, want %q", calls, want)
	}
}

func TestRequireNodeExplainsWhatIsMissing(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	err := requireNode()
	if err == nil || !strings.Contains(err.Error(), "Node") || !strings.Contains(err.Error(), "npm") {
		t.Errorf("requireNode() sem npm no PATH = %v, quer erro citando Node e npm", err)
	}
}

func TestRunStepsStopsAtFirstFailure(t *testing.T) {
	var executados []string
	passo := func(nome string, err error) initStep {
		return initStep{message: nome, action: func() error {
			executados = append(executados, nome)
			return err
		}}
	}
	falha := errors.New("registro fora do ar")

	err := runSteps([]initStep{
		passo("uv", nil),
		passo("npm", falha),
		passo("git", nil),
	}, func(step initStep) error { return step.action() })

	if !errors.Is(err, falha) || !strings.Contains(err.Error(), "npm") {
		t.Errorf("runSteps() = %v, quer o erro do passo npm", err)
	}
	if strings.Join(executados, ",") != "uv,npm" {
		t.Errorf("executados = %v: nada roda depois da falha (o git não pode commitar um projeto incompleto)", executados)
	}
}

func TestNextStepsStartFrontendInAnotherTerminalWithEnv(t *testing.T) {
	semFront := strings.Join(nextSteps(ProjectConfig{Name: "p"}), "\n")
	if semFront != "cd p\ncp .env.example .env\ndocker compose up -d --wait\nuv sync --all-extras\nuv run python -m app" {
		t.Errorf("sem front os próximos passos mudaram:\n%s", semFront)
	}

	comFront := nextSteps(ProjectConfig{Name: "p", TemFrontend: true})
	if got := comFront[len(comFront)-1]; got != "em outro terminal: cd p/frontend && cp .env.example .env && npm run dev" {
		t.Errorf("último passo com front = %q", got)
	}
}

func TestValidateProjectNameAcceptsKebabCase(t *testing.T) {
	for _, name := range []string{"meu-projeto", "projeto2"} {
		if err := validateProjectName(name); err != nil {
			t.Errorf("%q deveria ser aceito: %v", name, err)
		}
	}
}

func TestValidateProjectNameRejectsWhatComposeAndGHCRRefuse(t *testing.T) {
	for _, name := range []string{"", "meu projeto", "meu.projeto", "Meu_Projeto", "-projeto", "projeto!", "projeto-", "meu--projeto"} {
		err := validateProjectName(name)
		if err == nil {
			t.Errorf("%q deveria ser recusado", name)
			continue
		}
		if name != "" && !strings.Contains(err.Error(), "hífen") {
			t.Errorf("%q: mensagem deveria orientar o formato, veio %q", name, err)
		}
	}
}
