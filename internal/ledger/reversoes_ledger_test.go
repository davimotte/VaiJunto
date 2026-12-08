package ledger

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/crypto"

	"vaijunto/internal/carteira"
)

// TestErrosDoLedger confere, de ponta a ponta (ledger → cadeia simulada →
// decodificarReversao), que uma chamada que reverte no contrato volta como a
// sentinela certa — e não só como uma string na tabela (reversoes_test.go já
// cobre isso).
func TestErrosDoLedger(t *testing.T) {
	a := novoAmbiente(t, time.Hour, 24*time.Hour)
	ctx := context.Background()
	ledgerVaijunto := a.Ledger(t, 0, 5*time.Second)

	t.Run("saldo insuficiente", func(t *testing.T) {
		chavePassageiro, err := crypto.GenerateKey()
		if err != nil {
			t.Fatalf("GenerateKey: %v", err)
		}
		passageiro := crypto.PubkeyToAddress(chavePassageiro.PublicKey)
		if _, err := ledgerVaijunto.Registrar(ctx, passageiro, hashIdentidadeDeTeste(t, "100")); err != nil {
			t.Fatalf("Registrar: %v", err)
		}

		pedidoID := pedidoIDDeTeste(t)
		digest, err := carteira.DigestBloquear(a.ChainID, a.Contrato, pedidoID, big.NewInt(100), empresaVaijunto)
		if err != nil {
			t.Fatalf("DigestBloquear: %v", err)
		}
		assinatura, err := carteira.Assinar(chavePassageiro, digest)
		if err != nil {
			t.Fatalf("Assinar: %v", err)
		}

		_, err = ledgerVaijunto.Bloquear(ctx, pedidoID, passageiro, 100, empresaVaijunto, assinatura)
		if !errors.Is(err, ErrSaldoInsuficiente) {
			t.Fatalf("err = %v, want ErrSaldoInsuficiente", err)
		}
	})

	t.Run("assinatura invalida", func(t *testing.T) {
		chavePassageiro, err := crypto.GenerateKey()
		if err != nil {
			t.Fatalf("GenerateKey: %v", err)
		}
		passageiro := crypto.PubkeyToAddress(chavePassageiro.PublicKey)
		if _, err := ledgerVaijunto.Registrar(ctx, passageiro, hashIdentidadeDeTeste(t, "101")); err != nil {
			t.Fatalf("Registrar: %v", err)
		}
		if _, err := ledgerVaijunto.Emitir(ctx, passageiro, 1000); err != nil {
			t.Fatalf("Emitir: %v", err)
		}

		pedidoID := pedidoIDDeTeste(t)
		chaveErrada, err := crypto.GenerateKey()
		if err != nil {
			t.Fatalf("GenerateKey: %v", err)
		}
		digest, err := carteira.DigestBloquear(a.ChainID, a.Contrato, pedidoID, big.NewInt(1000), empresaVaijunto)
		if err != nil {
			t.Fatalf("DigestBloquear: %v", err)
		}
		assinatura, err := carteira.Assinar(chaveErrada, digest)
		if err != nil {
			t.Fatalf("Assinar: %v", err)
		}

		_, err = ledgerVaijunto.Bloquear(ctx, pedidoID, passageiro, 1000, empresaVaijunto, assinatura)
		if !errors.Is(err, ErrAssinaturaInvalida) {
			t.Fatalf("err = %v, want ErrAssinaturaInvalida", err)
		}
	})

	t.Run("identidade ja registrada", func(t *testing.T) {
		chave1, err := crypto.GenerateKey()
		if err != nil {
			t.Fatalf("GenerateKey: %v", err)
		}
		chave2, err := crypto.GenerateKey()
		if err != nil {
			t.Fatalf("GenerateKey: %v", err)
		}
		hash := hashIdentidadeDeTeste(t, "102")
		if _, err := ledgerVaijunto.Registrar(ctx, crypto.PubkeyToAddress(chave1.PublicKey), hash); err != nil {
			t.Fatalf("Registrar (1o): %v", err)
		}

		_, err = ledgerVaijunto.Registrar(ctx, crypto.PubkeyToAddress(chave2.PublicKey), hash)
		if !errors.Is(err, ErrIdentidadeJaRegistrada) {
			t.Fatalf("err = %v, want ErrIdentidadeJaRegistrada", err)
		}
	})
}
