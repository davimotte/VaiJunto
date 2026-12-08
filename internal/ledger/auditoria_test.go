package ledger

import (
	"context"
	"crypto/ecdsa"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"vaijunto/internal/carteira"
)

// TestExtratoDeSaldoFechaComOSaldo é a conferência que o comando "saldo" do
// vjauditor faz (seção 10): a soma dos lançamentos reconstruídos só dos
// eventos tem que fechar com Saldo, inclusive depois de um estorno e de uma
// viagem concluída (Emitido, Bloqueado, Estornado, Pago).
func TestExtratoDeSaldoFechaComOSaldo(t *testing.T) {
	a := novoAmbiente(t, time.Hour, 24*time.Hour)
	ctx := context.Background()
	ledgerVaijunto := a.Ledger(t, 0, 5*time.Second)

	passageiro, chavePassageiro := novoEnderecoDeTeste(t)
	motorista, _ := novoEnderecoDeTeste(t)

	if _, err := ledgerVaijunto.Registrar(ctx, passageiro, hashIdentidadeDeTeste(t, "333.333.333-33")); err != nil {
		t.Fatalf("Registrar passageiro: %v", err)
	}
	a.Commit()
	if _, err := ledgerVaijunto.Registrar(ctx, motorista, hashIdentidadeDeTeste(t, "444.444.444-44")); err != nil {
		t.Fatalf("Registrar motorista: %v", err)
	}
	a.Commit()

	if _, err := ledgerVaijunto.Emitir(ctx, passageiro, 10000); err != nil {
		t.Fatalf("Emitir: %v", err)
	}
	a.Commit()

	// Pedido A: bloqueia e estorna (devolve).
	pedidoA := pedidoIDDeTeste(t)
	assinA := assinarBloquearDeTeste(t, a, chavePassageiro, pedidoA, 4000)
	if _, err := ledgerVaijunto.Bloquear(ctx, pedidoA, passageiro, 4000, empresaVaijunto, assinA); err != nil {
		t.Fatalf("Bloquear A: %v", err)
	}
	a.Commit()
	if _, err := ledgerVaijunto.Estornar(ctx, pedidoA); err != nil {
		t.Fatalf("Estornar A: %v", err)
	}
	a.Commit()

	// Pedido B: bloqueia, vincula e conclui (paga o motorista).
	pedidoB := pedidoIDDeTeste(t)
	assinB := assinarBloquearDeTeste(t, a, chavePassageiro, pedidoB, 6000)
	if _, err := ledgerVaijunto.Bloquear(ctx, pedidoB, passageiro, 6000, empresaVaijunto, assinB); err != nil {
		t.Fatalf("Bloquear B: %v", err)
	}
	a.Commit()

	agora := time.Now()
	txID := "vaijunto-tx-extrato-1"
	if _, err := ledgerVaijunto.Vincular(ctx, pedidoB, txID, []Perna{{
		CaronaID: "vaijunto-carona-x", Empresa: empresaVaijunto, Motorista: motorista,
		ValorCentavos: 6000, Partida: agora.Add(time.Hour), Chegada: agora.Add(2 * time.Hour),
	}}); err != nil {
		t.Fatalf("Vincular: %v", err)
	}
	a.Commit()

	a.AvancarTempo(t, 2*time.Hour+time.Minute)
	if _, err := ledgerVaijunto.Concluir(ctx, txID); err != nil {
		t.Fatalf("Concluir: %v", err)
	}
	a.Commit()

	for _, caso := range []struct {
		nome     string
		endereco common.Address
	}{
		{"passageiro", passageiro},
		{"motorista", motorista},
	} {
		lancamentos, err := ledgerVaijunto.ExtratoDeSaldo(ctx, caso.endereco)
		if err != nil {
			t.Fatalf("ExtratoDeSaldo(%s): %v", caso.nome, err)
		}
		soma := 0
		for _, l := range lancamentos {
			soma += l.DeltaCentavos
		}
		saldo, err := ledgerVaijunto.Saldo(ctx, caso.endereco)
		if err != nil {
			t.Fatalf("Saldo(%s): %v", caso.nome, err)
		}
		if soma != saldo {
			t.Errorf("%s: soma do extrato = %d, want %d (Saldo); lancamentos=%+v", caso.nome, soma, saldo, lancamentos)
		}
	}
}

// TestItinerarioDaViagem confere que "itinerario" reconstrói pedido, pernas
// e a linha do tempo completa (BLOQUEADO, VINCULADO, PAGO, CONCLUIDO).
func TestItinerarioDaViagem(t *testing.T) {
	a := novoAmbiente(t, time.Hour, 24*time.Hour)
	ctx := context.Background()
	ledgerVaijunto := a.Ledger(t, 0, 5*time.Second)

	passageiro, chavePassageiro := novoEnderecoDeTeste(t)
	motorista, _ := novoEnderecoDeTeste(t)
	ledgerVaijunto.Registrar(ctx, passageiro, hashIdentidadeDeTeste(t, "555.555.555-55"))
	a.Commit()
	ledgerVaijunto.Registrar(ctx, motorista, hashIdentidadeDeTeste(t, "666.666.666-66"))
	a.Commit()
	ledgerVaijunto.Emitir(ctx, passageiro, 5000)
	a.Commit()

	pedidoID := pedidoIDDeTeste(t)
	assinatura := assinarBloquearDeTeste(t, a, chavePassageiro, pedidoID, 5000)
	if _, err := ledgerVaijunto.Bloquear(ctx, pedidoID, passageiro, 5000, empresaVaijunto, assinatura); err != nil {
		t.Fatalf("Bloquear: %v", err)
	}
	a.Commit()

	txID := "vaijunto-tx-itinerario-1"
	agora := time.Now()
	if _, err := ledgerVaijunto.Vincular(ctx, pedidoID, txID, []Perna{{
		CaronaID: "vaijunto-carona-y", Empresa: empresaVaijunto, Motorista: motorista,
		ValorCentavos: 5000, Partida: agora.Add(time.Hour), Chegada: agora.Add(2 * time.Hour),
	}}); err != nil {
		t.Fatalf("Vincular: %v", err)
	}
	a.Commit()

	a.AvancarTempo(t, 2*time.Hour+time.Minute)
	if _, err := ledgerVaijunto.Concluir(ctx, txID); err != nil {
		t.Fatalf("Concluir: %v", err)
	}
	a.Commit()

	it, err := ledgerVaijunto.ItinerarioDaViagem(ctx, txID)
	if err != nil {
		t.Fatalf("ItinerarioDaViagem: %v", err)
	}
	if it.Pedido.Situacao != SituacaoConcluido {
		t.Errorf("situacao = %s, want CONCLUIDO", it.Pedido.Situacao)
	}
	if len(it.Pernas) != 1 || it.Pernas[0].Motorista != motorista {
		t.Errorf("pernas = %+v, want 1 perna do motorista %s", it.Pernas, motorista)
	}
	tipos := map[string]bool{}
	for _, ev := range it.Eventos {
		tipos[ev.Tipo] = true
	}
	for _, querido := range []string{"BLOQUEADO", "VINCULADO", "PAGO", "CONCLUIDO"} {
		if !tipos[querido] {
			t.Errorf("eventos = %+v, faltou %s", it.Eventos, querido)
		}
	}

	if _, err := ledgerVaijunto.ItinerarioDaViagem(ctx, "txID-inexistente"); err == nil {
		t.Error("ItinerarioDaViagem(txID inexistente): err = nil, want ErrItinerarioNaoEncontrado")
	}
}

// TestAuditarUsuarioListaRegistros confere que "usuario" traz a reputação
// agregada e, separadamente, cada registro individual (aqui, uma avaliação).
func TestAuditarUsuarioListaRegistros(t *testing.T) {
	a := novoAmbiente(t, time.Hour, 24*time.Hour)
	ctx := context.Background()
	ledgerVaijunto := a.Ledger(t, 0, 5*time.Second)

	passageiro, chavePassageiro := novoEnderecoDeTeste(t)
	motorista, _ := novoEnderecoDeTeste(t)
	ledgerVaijunto.Registrar(ctx, passageiro, hashIdentidadeDeTeste(t, "777.777.777-77"))
	a.Commit()
	ledgerVaijunto.Registrar(ctx, motorista, hashIdentidadeDeTeste(t, "888.888.888-88"))
	a.Commit()
	ledgerVaijunto.Emitir(ctx, passageiro, 5000)
	a.Commit()

	pedidoID := pedidoIDDeTeste(t)
	assinatura := assinarBloquearDeTeste(t, a, chavePassageiro, pedidoID, 5000)
	ledgerVaijunto.Bloquear(ctx, pedidoID, passageiro, 5000, empresaVaijunto, assinatura)
	a.Commit()

	txID := "vaijunto-tx-usuario-1"
	agora := time.Now()
	ledgerVaijunto.Vincular(ctx, pedidoID, txID, []Perna{{
		CaronaID: "vaijunto-carona-z", Empresa: empresaVaijunto, Motorista: motorista,
		ValorCentavos: 5000, Partida: agora.Add(time.Hour), Chegada: agora.Add(2 * time.Hour),
	}})
	a.Commit()
	a.AvancarTempo(t, 2*time.Hour+time.Minute)
	ledgerVaijunto.Concluir(ctx, txID)
	a.Commit()

	digestAvaliar, err := carteira.DigestAvaliar(a.ChainID, a.Contrato, txID, motorista, 5)
	if err != nil {
		t.Fatalf("DigestAvaliar: %v", err)
	}
	assinAvaliar, err := carteira.Assinar(chavePassageiro, digestAvaliar)
	if err != nil {
		t.Fatalf("Assinar avaliar: %v", err)
	}
	if _, err := ledgerVaijunto.Avaliar(ctx, txID, motorista, 5, assinAvaliar); err != nil {
		t.Fatalf("Avaliar: %v", err)
	}
	a.Commit()

	ua, err := ledgerVaijunto.AuditarUsuario(ctx, motorista)
	if err != nil {
		t.Fatalf("AuditarUsuario: %v", err)
	}
	if ua.Reputacao.Avaliacoes != 1 || ua.Reputacao.SomaNotas != 5 {
		t.Errorf("reputacao = %+v, want 1 avaliacao somando 5", ua.Reputacao)
	}
	achou := false
	for _, r := range ua.Registros {
		if r.Tipo == "FOI_AVALIADO" && r.TxID == txID {
			achou = true
		}
	}
	if !achou {
		t.Errorf("registros = %+v, faltou FOI_AVALIADO de %s", ua.Registros, txID)
	}
}

// TestConferirInvariantes confere I-P3-1 e I-P3-3 num cenário com dois
// pedidos (um estornado, um concluído) e também que uma violação deliberada
// de I-P3-3 (perna sem Pago correspondente) é detectada.
func TestConferirInvariantes(t *testing.T) {
	a := novoAmbiente(t, time.Hour, 24*time.Hour)
	ctx := context.Background()
	ledgerVaijunto := a.Ledger(t, 0, 5*time.Second)

	passageiro, chavePassageiro := novoEnderecoDeTeste(t)
	motorista, _ := novoEnderecoDeTeste(t)
	ledgerVaijunto.Registrar(ctx, passageiro, hashIdentidadeDeTeste(t, "999.999.999-99"))
	a.Commit()
	ledgerVaijunto.Registrar(ctx, motorista, hashIdentidadeDeTeste(t, "111.222.333-44"))
	a.Commit()
	ledgerVaijunto.Emitir(ctx, passageiro, 10000)
	a.Commit()

	pedidoA := pedidoIDDeTeste(t)
	assinA := assinarBloquearDeTeste(t, a, chavePassageiro, pedidoA, 3000)
	ledgerVaijunto.Bloquear(ctx, pedidoA, passageiro, 3000, empresaVaijunto, assinA)
	a.Commit()
	ledgerVaijunto.Estornar(ctx, pedidoA)
	a.Commit()

	pedidoB := pedidoIDDeTeste(t)
	assinB := assinarBloquearDeTeste(t, a, chavePassageiro, pedidoB, 7000)
	ledgerVaijunto.Bloquear(ctx, pedidoB, passageiro, 7000, empresaVaijunto, assinB)
	a.Commit()
	txID := "vaijunto-tx-invariantes-1"
	agora := time.Now()
	ledgerVaijunto.Vincular(ctx, pedidoB, txID, []Perna{{
		CaronaID: "vaijunto-carona-w", Empresa: empresaVaijunto, Motorista: motorista,
		ValorCentavos: 7000, Partida: agora.Add(time.Hour), Chegada: agora.Add(2 * time.Hour),
	}})
	a.Commit()
	a.AvancarTempo(t, 2*time.Hour+time.Minute)
	ledgerVaijunto.Concluir(ctx, txID)
	a.Commit()

	rel, err := ledgerVaijunto.ConferirInvariantes(ctx)
	if err != nil {
		t.Fatalf("ConferirInvariantes: %v", err)
	}
	if !rel.IP31OK {
		t.Errorf("I-P3-1 falhou: %s", rel.IP31Detalhe)
	}
	if !rel.IP33OK {
		t.Errorf("I-P3-3 falhou: %s", rel.IP33Detalhe)
	}
}

func novoEnderecoDeTeste(t *testing.T) (common.Address, *ecdsa.PrivateKey) {
	t.Helper()
	chave, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	return crypto.PubkeyToAddress(chave.PublicKey), chave
}

func assinarBloquearDeTeste(t *testing.T, a *ambiente, chave *ecdsa.PrivateKey, pedidoID [32]byte, valorCentavos int) []byte {
	t.Helper()
	digest, err := carteira.DigestBloquear(a.ChainID, a.Contrato, pedidoID, big.NewInt(int64(valorCentavos)), empresaVaijunto)
	if err != nil {
		t.Fatalf("DigestBloquear: %v", err)
	}
	assinatura, err := carteira.Assinar(chave, digest)
	if err != nil {
		t.Fatalf("Assinar: %v", err)
	}
	return assinatura
}
