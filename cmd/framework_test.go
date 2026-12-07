package cmd

import "testing"

func TestInitOfereceFrameworksNaOrdemComOpenAIAgentsInicial(t *testing.T) {
	opcoes := frameworkOptions()
	if len(opcoes) != 2 {
		t.Fatalf("frameworks = %v, quer exatamente duas opções", opcoes)
	}
	for i, want := range []struct{ key, value string }{
		{"OpenAI Agents SDK", "openai-agents"},
		{"LangGraph", "langgraph"},
	} {
		if opcoes[i].Key != want.key || opcoes[i].Value != want.value {
			t.Errorf("opção %d = %v, quer %q com valor %q", i, opcoes[i], want.key, want.value)
		}
	}
	if config := initialProjectConfig(); config.Framework != "openai-agents" {
		t.Errorf("framework inicial = %q, quer openai-agents", config.Framework)
	}
}

func TestInitOfereceSomentePython312E311(t *testing.T) {
	opcoes := pythonVersionOptions()
	if len(opcoes) != 2 {
		t.Fatalf("versões = %v, quer exatamente duas opções", opcoes)
	}
	for i, want := range []string{"3.12", "3.11"} {
		if opcoes[i].Value != want {
			t.Errorf("versão na posição %d = %q, quer %q", i, opcoes[i].Value, want)
		}
	}
}
