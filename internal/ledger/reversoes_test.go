package ledger

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// TestTabelaReversoesCobreTodoOContrato lê contratos/src/*.sol e confere que
// toda mensagem de `require(..., "...")` tem uma entrada em tabelaReversoes
// (regra do CLAUDE.md: "uma tabela única que traduz as reversões do
// contrato"). Se alguém adicionar um require novo no contrato sem atualizar
// a tabela, este teste falha.
func TestTabelaReversoesCobreTodoOContrato(t *testing.T) {
	raiz, err := raizDoRepositorio()
	if err != nil {
		t.Fatalf("raizDoRepositorio: %v", err)
	}
	srcDir := filepath.Join(raiz, "contratos", "src")

	arquivos, err := os.ReadDir(srcDir)
	if err != nil {
		t.Fatalf("ReadDir(%s): %v", srcDir, err)
	}

	expressao := regexp.MustCompile(`require\([^,]+,\s*"([^"]*)"\s*\)`)

	var faltando []string
	total := 0
	for _, arquivo := range arquivos {
		if filepath.Ext(arquivo.Name()) != ".sol" {
			continue
		}
		conteudo, err := os.ReadFile(filepath.Join(srcDir, arquivo.Name()))
		if err != nil {
			t.Fatalf("ReadFile(%s): %v", arquivo.Name(), err)
		}
		for _, achado := range expressao.FindAllStringSubmatch(string(conteudo), -1) {
			mensagem := achado[1]
			total++
			if _, ok := tabelaReversoes[mensagem]; !ok {
				faltando = append(faltando, arquivo.Name()+": "+mensagem)
			}
		}
	}

	if total == 0 {
		t.Fatal("nenhuma mensagem de require encontrada em contratos/src — o teste nao esta lendo os arquivos certos")
	}
	if len(faltando) > 0 {
		t.Fatalf("mensagens de require sem entrada em tabelaReversoes (%d/%d cobertas):\n%s",
			total-len(faltando), total, joinLinhas(faltando))
	}
}

func joinLinhas(linhas []string) string {
	saida := ""
	for _, l := range linhas {
		saida += "  " + l + "\n"
	}
	return saida
}

// raizDoRepositorio sobe diretórios a partir deste arquivo até achar go.mod.
func raizDoRepositorio() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		pai := filepath.Dir(dir)
		if pai == dir {
			return "", os.ErrNotExist
		}
		dir = pai
	}
}
