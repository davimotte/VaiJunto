package carteira

import (
	"math/big"
	"path/filepath"
	"testing"

	"github.com/ethereum/go-ethereum/crypto"
)

func TestCriarAbrirRedondo(t *testing.T) {
	caminho := filepath.Join(t.TempDir(), "sub", "maria.json")

	endereco, err := Criar(caminho, "senha-boa")
	if err != nil {
		t.Fatalf("Criar: %v", err)
	}

	chave, err := Abrir(caminho, "senha-boa")
	if err != nil {
		t.Fatalf("Abrir: %v", err)
	}
	if got := crypto.PubkeyToAddress(chave.PublicKey); got != endereco {
		t.Fatalf("endereco = %s, want %s", got, endereco)
	}

	if _, err := Abrir(caminho, "senha-errada"); err == nil {
		t.Fatal("Abrir com senha errada deveria falhar")
	}
}

func TestImportarMigraParaOutraSenha(t *testing.T) {
	dir := t.TempDir()
	origem := filepath.Join(dir, "vaijunto-maria.json")
	destino := filepath.Join(dir, "rotacapixaba-maria.json")

	endereco, err := Criar(origem, "senha-antiga")
	if err != nil {
		t.Fatalf("Criar: %v", err)
	}

	migrado, err := Importar(origem, "senha-antiga", destino, "senha-nova")
	if err != nil {
		t.Fatalf("Importar: %v", err)
	}
	if migrado != endereco {
		t.Fatalf("endereco mudou na migracao: %s != %s", migrado, endereco)
	}

	if _, err := Abrir(destino, "senha-antiga"); err == nil {
		t.Fatal("destino nao deveria abrir com a senha antiga")
	}
	if _, err := Abrir(destino, "senha-nova"); err != nil {
		t.Fatalf("Abrir destino com a senha nova: %v", err)
	}
}

func TestAssinarEVerificar(t *testing.T) {
	chave, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	endereco := crypto.PubkeyToAddress(chave.PublicKey)

	chaveContrato, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	contrato := crypto.PubkeyToAddress(chaveContrato.PublicKey)
	d, err := DigestCancelar(big.NewInt(502), contrato, "vaijunto-tx-1")
	if err != nil {
		t.Fatalf("DigestCancelar: %v", err)
	}

	assinatura, err := Assinar(chave, d)
	if err != nil {
		t.Fatalf("Assinar: %v", err)
	}
	if len(assinatura) != 65 {
		t.Fatalf("len(assinatura) = %d, want 65", len(assinatura))
	}
	if v := assinatura[64]; v != 27 && v != 28 {
		t.Fatalf("v = %d, want 27 ou 28", v)
	}

	recuperado, err := Verificar(d, assinatura)
	if err != nil {
		t.Fatalf("Verificar: %v", err)
	}
	if recuperado != endereco {
		t.Fatalf("recuperado = %s, want %s", recuperado, endereco)
	}

	// Um bit alterado muda o signatário recuperado (D48).
	adulterada := append([]byte{}, assinatura...)
	adulterada[0] ^= 0xFF
	if outro, err := Verificar(d, adulterada); err == nil && outro == endereco {
		t.Fatal("assinatura adulterada nao deveria recuperar o mesmo endereco")
	}
}

func TestVerificarRejeitaTamanhoErrado(t *testing.T) {
	if _, err := Verificar([32]byte{}, []byte{1, 2, 3}); err != ErrAssinaturaMalformada {
		t.Fatalf("err = %v, want ErrAssinaturaMalformada", err)
	}
}
