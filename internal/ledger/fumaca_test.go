package ledger

import (
	"context"
	"crypto/rand"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/crypto"

	"math/big"

	"vaijunto/internal/carteira"
)

// TestFumacaBloquearVincularConcluir percorre o caminho feliz completo da
// seção 6 do PROJETO_P3.md pela cadeia simulada: registrar o passageiro e o
// motorista, emitir créditos, bloquear o valor da reserva, vincular à
// viagem, avançar o tempo até a chegada e concluir — o que paga o motorista.
// Confere os saldos antes e depois (I-P3-1: nada é criado ou destruído fora
// de Emitir).
func TestFumacaBloquearVincularConcluir(t *testing.T) {
	a := novoAmbiente(t, time.Hour, 24*time.Hour)
	ctx := context.Background()
	ledgerVaijunto := a.Ledger(t, 0, 5*time.Second)

	chavePassageiro, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey passageiro: %v", err)
	}
	passageiro := crypto.PubkeyToAddress(chavePassageiro.PublicKey)

	chaveMotorista, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey motorista: %v", err)
	}
	motorista := crypto.PubkeyToAddress(chaveMotorista.PublicKey)

	hashPassageiro := hashIdentidadeDeTeste(t, "111.111.111-11")
	if _, err := ledgerVaijunto.Registrar(ctx, passageiro, hashPassageiro); err != nil {
		t.Fatalf("Registrar passageiro: %v", err)
	}
	a.Commit()

	hashMotorista := hashIdentidadeDeTeste(t, "222.222.222-22")
	if _, err := ledgerVaijunto.Registrar(ctx, motorista, hashMotorista); err != nil {
		t.Fatalf("Registrar motorista: %v", err)
	}
	a.Commit()

	const valorCentavos = 43000
	if _, err := ledgerVaijunto.Emitir(ctx, passageiro, valorCentavos); err != nil {
		t.Fatalf("Emitir: %v", err)
	}
	a.Commit()

	saldoAntes, err := ledgerVaijunto.Saldo(ctx, passageiro)
	if err != nil {
		t.Fatalf("Saldo (antes): %v", err)
	}
	if saldoAntes != valorCentavos {
		t.Fatalf("saldo apos emitir = %d, want %d", saldoAntes, valorCentavos)
	}

	pedidoID := pedidoIDDeTeste(t)
	digestBloquear, err := carteira.DigestBloquear(a.ChainID, a.Contrato, pedidoID, big.NewInt(valorCentavos), empresaVaijunto)
	if err != nil {
		t.Fatalf("digest bloquear: %v", err)
	}
	assinaturaBloquear, err := carteira.Assinar(chavePassageiro, digestBloquear)
	if err != nil {
		t.Fatalf("assinar bloquear: %v", err)
	}

	if _, err := ledgerVaijunto.Bloquear(ctx, pedidoID, passageiro, valorCentavos, empresaVaijunto, assinaturaBloquear); err != nil {
		t.Fatalf("Bloquear: %v", err)
	}
	a.Commit()

	saldoBloqueado, err := ledgerVaijunto.Saldo(ctx, passageiro)
	if err != nil {
		t.Fatalf("Saldo (apos bloquear): %v", err)
	}
	if saldoBloqueado != 0 {
		t.Fatalf("saldo apos bloquear = %d, want 0", saldoBloqueado)
	}

	agora := time.Now()
	partida := agora.Add(2 * time.Hour)
	chegada := agora.Add(3 * time.Hour)
	txID := "vaijunto-tx-fumaca-1"
	pernas := []Perna{{
		CaronaID:      "vaijunto-carona-1",
		Empresa:       empresaVaijunto,
		Motorista:     motorista,
		ValorCentavos: valorCentavos,
		Partida:       partida,
		Chegada:       chegada,
	}}

	if _, err := ledgerVaijunto.Vincular(ctx, pedidoID, txID, pernas); err != nil {
		t.Fatalf("Vincular: %v", err)
	}
	a.Commit()

	situacao, err := ledgerVaijunto.SituacaoDaViagem(ctx, txID)
	if err != nil {
		t.Fatalf("SituacaoDaViagem (apos vincular): %v", err)
	}
	if situacao != SituacaoVinculado {
		t.Fatalf("situacao = %s, want %s", situacao, SituacaoVinculado)
	}

	a.AvancarTempo(t, 3*time.Hour+time.Minute)

	if _, err := ledgerVaijunto.Concluir(ctx, txID); err != nil {
		t.Fatalf("Concluir: %v", err)
	}
	a.Commit()

	situacao, err = ledgerVaijunto.SituacaoDaViagem(ctx, txID)
	if err != nil {
		t.Fatalf("SituacaoDaViagem (apos concluir): %v", err)
	}
	if situacao != SituacaoConcluido {
		t.Fatalf("situacao = %s, want %s", situacao, SituacaoConcluido)
	}

	saldoMotorista, err := ledgerVaijunto.Saldo(ctx, motorista)
	if err != nil {
		t.Fatalf("Saldo motorista: %v", err)
	}
	if saldoMotorista != valorCentavos {
		t.Fatalf("saldo motorista = %d, want %d", saldoMotorista, valorCentavos)
	}

	saldoPassageiroFinal, err := ledgerVaijunto.Saldo(ctx, passageiro)
	if err != nil {
		t.Fatalf("Saldo passageiro (final): %v", err)
	}
	if saldoPassageiroFinal != 0 {
		t.Fatalf("saldo passageiro final = %d, want 0", saldoPassageiroFinal)
	}
}

func hashIdentidadeDeTeste(t *testing.T, cpf string) [32]byte {
	t.Helper()
	return crypto.Keccak256Hash([]byte(cpf))
}

func pedidoIDDeTeste(t *testing.T) [32]byte {
	t.Helper()
	var id [32]byte
	if _, err := rand.Read(id[:]); err != nil {
		t.Fatalf("rand.Read: %v", err)
	}
	return id
}
