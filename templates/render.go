package templates

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

const (
	templateRoot   = "project"
	templateSuffix = ".tmpl"
)

// Delimitadores fora do padrão para não colidir com ${{ }} do GitHub Actions
// e [[ ]] do bash.
const leftDelim, rightDelim = "<%", "%>"

// LangfuseBaseURL é a instância compartilhada de desenvolvimento e homolog.
const LangfuseBaseURL = "https://langfuse.algarys.com.br"

type Data struct {
	Projeto         string
	Repositorio     string
	Registro        string
	Description     string
	PythonVersion   string
	TemFrontend     bool
	LangfuseBaseURL string
	Framework       string
}

// frameworks são os valores aceitos em Data.Framework.
var frameworks = map[string]bool{"openai-agents": true, "langgraph": true}

func temFrontend(d Data) bool { return d.TemFrontend }

func usaOpenAIAgents(d Data) bool { return d.Framework == "openai-agents" }

func usaLangGraph(d Data) bool { return d.Framework == "langgraph" }

// conditionalPaths lista diretórios e arquivos (sem .tmpl) gerados só quando a condição vale.
var conditionalPaths = map[string]func(Data) bool{
	"frontend": temFrontend,
	"docs/adr/0002-duas-imagens-uma-unidade-de-deploy.md": temFrontend,
	"tests/unit/core/test_observability_openai_agents.py": usaOpenAIAgents,
	"tests/unit/core/test_observability_langgraph.py":     usaLangGraph,
	"tests/unit/ia/test_atendimento_openai_agents.py":     usaOpenAIAgents,
	"tests/unit/ia/test_atendimento_langgraph.py":         usaLangGraph,
	"tests/unit/ia/test_trace_openai_agents.py":           usaOpenAIAgents,
	"tests/unit/ia/test_trace_langgraph.py":               usaLangGraph,
}

func NewData(projeto string, temFrontend bool, framework string) Data {
	repositorio := "algarys_" + projeto
	return Data{
		Projeto:         projeto,
		Repositorio:     repositorio,
		Registro:        "ghcr.io/algarys/" + repositorio,
		PythonVersion:   "3.12",
		TemFrontend:     temFrontend,
		LangfuseBaseURL: LangfuseBaseURL,
		Framework:       framework,
	}
}

func render(fsys fs.FS, dest string, data Data) error {
	return fs.WalkDir(fsys, templateRoot, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative := strings.TrimSuffix(strings.TrimPrefix(path, templateRoot+"/"), templateSuffix)
		if include, conditional := conditionalPaths[relative]; conditional && !include(data) {
			if entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if entry.IsDir() {
			return nil
		}
		return renderFile(fsys, path, filepath.Join(dest, filepath.FromSlash(relative)), data)
	})
}

func renderFile(fsys fs.FS, source, target string, data Data) error {
	raw, err := fs.ReadFile(fsys, source)
	if err != nil {
		return fmt.Errorf("ler template %s: %w", source, err)
	}
	tmpl, err := template.New(source).Delims(leftDelim, rightDelim).Option("missingkey=error").Parse(string(raw))
	if err != nil {
		return fmt.Errorf("template %s: %w", source, err)
	}
	var out bytes.Buffer
	if err := tmpl.Execute(&out, data); err != nil {
		return fmt.Errorf("renderizar %s: %w", source, err)
	}
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		return fmt.Errorf("criar diretório de %s: %w", target, err)
	}
	if err := os.WriteFile(target, out.Bytes(), 0644); err != nil {
		return fmt.Errorf("escrever %s: %w", target, err)
	}
	return nil
}
