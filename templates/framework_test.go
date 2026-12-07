package templates

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// dependencyArray lê as strings de um array na tabela indicada, sem confundir
// nomes de pacotes que sejam prefixos de outros nomes.
func dependencyArray(t *testing.T, content, table, key string) []string {
	t.Helper()
	section := regexp.MustCompile(`(?m)^\[` + regexp.QuoteMeta(table) + `\]\s*$`).FindStringIndex(content)
	if section == nil {
		t.Fatalf("tabela %s ausente", table)
	}
	body := content[section[1]:]
	if next := regexp.MustCompile(`(?m)^\[`).FindStringIndex(body); next != nil {
		body = body[:next[0]]
	}
	var values []string
	// Extras entre colchetes dentro de uma string não encerram o array TOML.
	full := regexp.MustCompile(`(?ms)^` + regexp.QuoteMeta(key) + `\s*=\s*\[((?:"[^"\n]*"|'[^'\n]*'|[^\]"'])*)\]`).FindStringSubmatch(body)
	if full == nil {
		t.Fatalf("array %s.%s inválido", table, key)
	}
	for _, match := range regexp.MustCompile(`"([^"\n]*)"|'([^'\n]*)'`).FindAllStringSubmatch(full[1], -1) {
		values = append(values, match[1]+match[2])
	}
	return values
}

func TestProjetoDeclaraLangfuseESomenteDependenciasDoFramework(t *testing.T) {
	for _, framework := range []string{"openai-agents", "langgraph"} {
		t.Run(framework, func(t *testing.T) {
			dest := t.TempDir()
			data := NewData("meu-projeto", false, framework)
			if data.Framework != framework {
				t.Fatalf("NewData perdeu o framework: %q", data.Framework)
			}
			if err := RenderProject(dest, data); err != nil {
				t.Fatal(err)
			}
			content := readFile(t, filepath.Join(dest, "pyproject.toml"))
			deps := dependencyArray(t, content, "project", "dependencies")
			names := map[string]bool{}
			for _, dep := range deps {
				name := regexp.MustCompile(`^[A-Za-z0-9_.-]+`).FindString(dep)
				names[strings.ToLower(strings.ReplaceAll(name, "_", "-"))] = true
			}
			found := false
			for _, dep := range deps {
				if dep == "langfuse>=5" {
					found = true
				}
			}
			if !found {
				t.Error("dependencies não contém langfuse>=5")
			}
			for _, name := range []string{"openai-agents", "openinference-instrumentation-openai-agents", "langgraph", "langchain-openai"} {
				want := (framework == "openai-agents") == (name == "openai-agents" || name == "openinference-instrumentation-openai-agents")
				if names[name] != want {
					t.Errorf("dependencies contém %s = %v, quer %v", name, names[name], want)
				}
			}
			forbidden := []string{"openai", "anthropic", "langchain", "langsmith"}
			if framework == "openai-agents" {
				forbidden = append(forbidden, "langgraph", "langchain-openai")
			} else {
				forbidden = append(forbidden, "openai-agents", "openinference-instrumentation-openai-agents")
			}
			for _, name := range forbidden {
				pattern := `(?i)["']` + regexp.QuoteMeta(name) + `(?:[\[<>=!~;"']|\s)`
				if regexp.MustCompile(pattern).MatchString(content) {
					t.Errorf("pyproject.toml ainda declara o pacote %s", name)
				}
			}
			if regexp.MustCompile(`(?m)^ai\s*=`).MatchString(content) {
				t.Error("extra ai ainda existe")
			}
			for _, extra := range []string{"temporal", "dev"} {
				if len(dependencyArray(t, content, "project.optional-dependencies", extra)) == 0 {
					t.Errorf("extra %s está vazio", extra)
				}
			}
			all := dependencyArray(t, content, "project.optional-dependencies", "all")
			if len(all) != 1 {
				t.Fatalf("all = %v, quer referência ao projeto com temporal e dev", all)
			}
			match := regexp.MustCompile(`^meu-projeto\[([^]]+)\]$`).FindStringSubmatch(all[0])
			if match == nil {
				t.Fatalf("all = %v, referência inválida", all)
			}
			extras := strings.Split(strings.ReplaceAll(match[1], " ", ""), ",")
			sort.Strings(extras)
			if !reflect.DeepEqual(extras, []string{"dev", "temporal"}) {
				t.Errorf("extras de all = %v, quer dev e temporal", extras)
			}
		})
	}
}

func TestFrameworkDesconhecidoInterrompeAntesDeEscrever(t *testing.T) {
	dest := t.TempDir()
	err := RenderProject(dest, NewData("meu-projeto", false, "crewai"))
	if err == nil || !strings.Contains(err.Error(), "crewai") {
		t.Errorf("erro = %v, quer erro que cite crewai", err)
	}
	entries, readErr := os.ReadDir(dest)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if len(entries) != 0 {
		t.Errorf("geração inválida escreveu arquivos: %v", entries)
	}
}
