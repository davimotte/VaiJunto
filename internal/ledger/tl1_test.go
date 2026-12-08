package ledger

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/crypto"

	"vaijunto/internal/carteira"
	"vaijunto/internal/ledger/contrato"
)

// TestTL1DigestGoIgualAoDigestDoContrato confere, para cada tipo de mensagem
// da seção 5.5 do PROJETO_P3.md, que o digest calculado em Go
// (internal/carteira) é byte a byte igual ao que o contrato calcula na sua
// função `digest<Tipo>`. É a regra 11 do CLAUDE.md: uma única implementação
// Go, com este teste a confirmar que bate com a do contrato.
func TestTL1DigestGoIgualAoDigestDoContrato(t *testing.T) {
	a := novoAmbiente(t, time.Hour, 24*time.Hour)
	con, err := contrato.NewConsorcio(a.Contrato, a.backend.Client())
	if err != nil {
		t.Fatalf("NewConsorcio: %v", err)
	}
	opts := &bind.CallOpts{Context: context.Background()}

	chaveMotorista, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	motorista := crypto.PubkeyToAddress(chaveMotorista.PublicKey)

	pedidoID := [32]byte{1, 2, 3}
	valor := big.NewInt(43000)
	nonce := big.NewInt(7)

	casos := []struct {
		nome    string
		doGo    func() ([32]byte, error)
		doChain func() ([32]byte, error)
	}{
		{
			"BLOQUEAR",
			func() ([32]byte, error) {
				return carteira.DigestBloquear(a.ChainID, a.Contrato, pedidoID, valor, empresaVaijunto)
			},
			func() ([32]byte, error) { return con.DigestBloquear(opts, pedidoID, valor, empresaVaijunto) },
		},
		{
			"CANCELAR",
			func() ([32]byte, error) { return carteira.DigestCancelar(a.ChainID, a.Contrato, "vaijunto-tx-1") },
			func() ([32]byte, error) { return con.DigestCancelar(opts, "vaijunto-tx-1") },
		},
		{
			"CANCELAR_CARONA",
			func() ([32]byte, error) {
				return carteira.DigestCancelarCarona(a.ChainID, a.Contrato, "vaijunto-carona-1")
			},
			func() ([32]byte, error) { return con.DigestCancelarCarona(opts, "vaijunto-carona-1") },
		},
		{
			"AVALIAR",
			func() ([32]byte, error) {
				return carteira.DigestAvaliar(a.ChainID, a.Contrato, "vaijunto-tx-1", motorista, 5)
			},
			func() ([32]byte, error) { return con.DigestAvaliar(opts, "vaijunto-tx-1", motorista, 5) },
		},
		{
			"AUSENCIA",
			func() ([32]byte, error) {
				return carteira.DigestAusencia(a.ChainID, a.Contrato, "vaijunto-tx-1", motorista)
			},
			func() ([32]byte, error) { return con.DigestAusencia(opts, "vaijunto-tx-1", motorista) },
		},
		{
			"DENUNCIAR",
			func() ([32]byte, error) {
				return carteira.DigestDenunciar(a.ChainID, a.Contrato, "vaijunto-tx-1", motorista, 2)
			},
			func() ([32]byte, error) { return con.DigestDenunciar(opts, "vaijunto-tx-1", motorista, 2) },
		},
		{
			"TRANSFERIR",
			func() ([32]byte, error) {
				return carteira.DigestTransferir(a.ChainID, a.Contrato, motorista, valor, nonce)
			},
			func() ([32]byte, error) { return con.DigestTransferir(opts, motorista, valor, nonce) },
		},
		{
			"MIGRAR",
			func() ([32]byte, error) {
				return carteira.DigestMigrar(a.ChainID, a.Contrato, empresaRotacapixaba, nonce)
			},
			func() ([32]byte, error) { return con.DigestMigrar(opts, empresaRotacapixaba, nonce) },
		},
		{
			"REGISTRO",
			func() ([32]byte, error) {
				return carteira.DigestRegistro(a.ChainID, a.Contrato, empresaVaijunto, "maria", motorista)
			},
			func() ([32]byte, error) { return con.DigestRegistro(opts, empresaVaijunto, "maria", motorista) },
		},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			doGo, err := c.doGo()
			if err != nil {
				t.Fatalf("digest Go: %v", err)
			}
			doChain, err := c.doChain()
			if err != nil {
				t.Fatalf("digest do contrato: %v", err)
			}
			if doGo != doChain {
				t.Fatalf("digest diferente:\n  go:       %x\n  contrato: %x", doGo, doChain)
			}
		})
	}
}
