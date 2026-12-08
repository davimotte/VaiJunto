package testes

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"vaijunto/internal/carteira"
	"vaijunto/internal/dominio"
	"vaijunto/internal/ledger"
	"vaijunto/internal/protocolo"
	"vaijunto/internal/transacao"
)

// Testes de integração do ledger (seção 12.3 do PROJETO_P3.md): as três
// empresas do consórcio, como em qualquer outro teste deste pacote, mais a
// cadeia simulada do go-ethereum no lugar do Besu. Cada teste fala com o
// Coordenador e o Participante **direto**, sem passar pelo TCP: o PROTOCOL.md
// só ganha os campos de ledger na v3 (fase P3-4), e estes testes afirmam a
// camada 5, que já existe.

// caronasLedgerTresEmpresas monta um itinerário de 3 pernas encadeadas
// (vaijunto → rotacapixaba → rotafluminense, todas de "joao"), com partida e
// chegada relativas a time.Now(): diferente de caronasEncadeadas (datas
// fixas, hoje já no passado), estes testes precisam de partida no futuro de
// verdade, porque o contrato decide `cancelar` e `concluir` pelo tempo do
// bloco da cadeia simulada, que nasce perto do relógio real da máquina.
//
// Devolve os bytes de caronas.json por empresa, a partida da 1ª perna e a
// chegada da última — as duas que valor_centavos e os testes de prazo
// precisam.
func caronasLedgerTresEmpresas(assentosPorEmpresa map[string]int) (map[string][]byte, time.Time, time.Time) {
	agora := time.Now().In(dominio.FusoDasCidades())
	saltos := []struct {
		empresa       string
		origem        string
		destino       string
		partida       time.Time
		chegada       time.Time
		precoCentavos int
	}{
		{"vaijunto", "Salvador", "Feira de Santana", agora.Add(2 * time.Hour), agora.Add(3 * time.Hour), 2000},
		{"rotacapixaba", "Feira de Santana", "Jequié", agora.Add(4 * time.Hour), agora.Add(5 * time.Hour), 3000},
		{"rotafluminense", "Jequié", "Vitória da Conquista", agora.Add(6 * time.Hour), agora.Add(7 * time.Hour), 4000},
	}

	caronas := make(map[string][]byte, len(saltos))
	for _, s := range saltos {
		assentos, pedida := assentosPorEmpresa[s.empresa]
		if !pedida {
			continue
		}
		caronas[s.empresa] = fmt.Appendf(nil, `[{"id":%q,"motorista":"joao",
			"rota":[%q,%q],"horarios":[%q,%q],
			"assentos":%d,"precos_centavos":[%d]}]`,
			s.empresa+":car-1", s.origem, s.destino,
			s.partida.Format(time.RFC3339), s.chegada.Format(time.RFC3339),
			assentos, s.precoCentavos)
	}
	return caronas, saltos[0].partida, saltos[len(saltos)-1].chegada
}

// itensLedgerTresEmpresas são os dominio.ItemReserva de caronasLedgerTresEmpresas,
// um trecho por empresa.
func itensLedgerTresEmpresas() []dominio.ItemReserva {
	return []dominio.ItemReserva{
		{CaronaID: "vaijunto:car-1", De: 0, Ate: 1},
		{CaronaID: "rotacapixaba:car-1", De: 0, Ate: 1},
		{CaronaID: "rotafluminense:car-1", De: 0, Ate: 1},
	}
}

// valorLedgerTresEmpresas é a soma dos preços das 3 pernas: 2000+3000+4000.
const valorLedgerTresEmpresas = 9000

// assinarBloquear monta e assina o BLOQUEAR de maria para pedidoID (D48).
func assinarBloquear(t *testing.T, amb *ambienteLedger, maria usuarioLedger, pedidoID [32]byte, valorCentavos int, coordenador string) []byte {
	t.Helper()
	digest, err := carteira.DigestBloquear(amb.chainID, amb.contrato, pedidoID, big.NewInt(int64(valorCentavos)), coordenador)
	if err != nil {
		t.Fatalf("DigestBloquear: %v", err)
	}
	assinatura, err := carteira.Assinar(maria.chave, digest)
	if err != nil {
		t.Fatalf("Assinar BLOQUEAR: %v", err)
	}
	return assinatura
}

// assinarCancelar monta e assina o CANCELAR de maria para txID (D48).
func assinarCancelar(t *testing.T, amb *ambienteLedger, maria usuarioLedger, txID string) []byte {
	t.Helper()
	digest, err := carteira.DigestCancelar(amb.chainID, amb.contrato, txID)
	if err != nil {
		t.Fatalf("DigestCancelar: %v", err)
	}
	assinatura, err := carteira.Assinar(maria.chave, digest)
	if err != nil {
		t.Fatalf("Assinar CANCELAR: %v", err)
	}
	return assinatura
}

// assinarCancelarCarona monta e assina o CANCELAR_CARONA do motorista (D48).
func assinarCancelarCarona(t *testing.T, amb *ambienteLedger, motorista usuarioLedger, caronaID string) []byte {
	t.Helper()
	digest, err := carteira.DigestCancelarCarona(amb.chainID, amb.contrato, caronaID)
	if err != nil {
		t.Fatalf("DigestCancelarCarona: %v", err)
	}
	assinatura, err := carteira.Assinar(motorista.chave, digest)
	if err != nil {
		t.Fatalf("Assinar CANCELAR_CARONA: %v", err)
	}
	return assinatura
}

// esperarSituacaoPedido espera até que pedidoID alcance a situação querida.
func esperarSituacaoPedido(t *testing.T, l *ledger.Ledger, pedidoID [32]byte, querida ledger.Situacao) {
	t.Helper()
	limite := time.Now().Add(prazoDeQuiescencia)
	for time.Now().Before(limite) {
		pedido, err := l.Pedido(context.Background(), pedidoID)
		if err == nil && pedido.Situacao == querida {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	pedido, _ := l.Pedido(context.Background(), pedidoID)
	t.Fatalf("pedido %x: situação = %s, want %s em %s", pedidoID, pedido.Situacao, querida, prazoDeQuiescencia)
}

// TestTL2_ReservaComTresEmpresas é o TL-2 da seção 12.3: reserva de ponta a
// ponta com ledger — bloquear, votação do 2PC, vincular e, depois da
// chegada, os 3 pagamentos de `concluir` na mesma transação (D51).
func TestTL2_ReservaComTresEmpresas(t *testing.T) {
	amb := novoAmbienteLedger(t, time.Hour, 24*time.Hour)
	caronas, _, chegada := caronasLedgerTresEmpresas(map[string]int{
		"vaijunto": 1, "rotacapixaba": 1, "rotafluminense": 1,
	})
	consorcio := subirConsorcioP2(t, opcoesConsorcio{
		caronas:            caronas,
		auditoria:          true,
		ledgerAmb:          amb,
		intervaloConclusao: 50 * time.Millisecond,
	})
	vj := consorcio["vaijunto"]

	maria := registrarUsuarioLedger(t, amb, vj, "maria", valorLedgerTresEmpresas)
	registrarUsuarioLedger(t, amb, vj, "joao", 0)
	registrarUsuarioLedger(t, amb, consorcio["rotacapixaba"], "joao", 0)
	registrarUsuarioLedger(t, amb, consorcio["rotafluminense"], "joao", 0)

	pedidoID := pedidoLedgerNovo(t)
	assinatura := assinarBloquear(t, amb, maria, pedidoID, valorLedgerTresEmpresas, "vaijunto")

	reservaFeita, _, err := vj.coordenador.ReservarLedger(context.Background(),
		dominio.Passageiro{Ref: "vaijunto:maria", Nome: "Maria Souza"}, "maria",
		itensLedgerTresEmpresas(), maria.endereco, pedidoID, valorLedgerTresEmpresas, assinatura)
	if err != nil {
		t.Fatalf("ReservarLedger: %v", err)
	}

	esperarSituacaoLedger(t, amb, vj.ledger, reservaFeita.ID, ledger.SituacaoVinculado)

	pedido, err := vj.ledger.Pedido(context.Background(), pedidoID)
	if err != nil {
		t.Fatalf("Pedido: %v", err)
	}
	if pedido.ValorCentavos != valorLedgerTresEmpresas {
		t.Errorf("pedido.ValorCentavos = %d, want %d", pedido.ValorCentavos, valorLedgerTresEmpresas)
	}

	// Depois da chegada: `concluir` paga as 3 pernas na mesma transação
	// (D51). AvancarTempo só adianta o relógio da cadeia simulada, não o
	// relógio real do processo — e é pelo relógio real que
	// Estado.ReservasParaConcluir decide se vale a pena chamar o contrato
	// (seção 6.6), então aqui o teste chama Concluir direto, como a tarefa
	// periódica chamaria se o tempo real também tivesse passado.
	amb.AvancarTempo(t, time.Until(chegada)+time.Minute)
	if _, err := vj.ledger.Concluir(context.Background(), reservaFeita.ID); err != nil {
		t.Fatalf("Concluir: %v", err)
	}
	esperarSituacaoLedger(t, amb, vj.ledger, reservaFeita.ID, ledger.SituacaoConcluido)

	esperarQuiescencia(t, consorcio)
	todas := auditoriasDe(t, consorcio)
	verificarInvariantesP2(t, todas)
}

// TestTL3_ReservaAbortadaPorSemAssento é o TL-3: a última perna não tem
// assento, a votação não chega à unanimidade, e o dinheiro bloqueado volta
// pelo LEDGER_ESTORNAR — nenhum assento foi tocado por mais tempo que o da
// própria votação (I-P3-2: nenhum pedido fica BLOQUEADO depois da
// quiescência).
func TestTL3_ReservaAbortadaPorSemAssento(t *testing.T) {
	amb := novoAmbienteLedger(t, time.Hour, 24*time.Hour)
	caronas, _, _ := caronasLedgerTresEmpresas(map[string]int{
		"vaijunto": 1, "rotacapixaba": 1, "rotafluminense": 1,
	})
	consorcio := subirConsorcioP2(t, opcoesConsorcio{
		caronas: caronas, auditoria: true, ledgerAmb: amb,
	})
	vj := consorcio["vaijunto"]

	maria := registrarUsuarioLedger(t, amb, vj, "maria", valorLedgerTresEmpresas)
	registrarUsuarioLedger(t, amb, vj, "joao", 0)
	registrarUsuarioLedger(t, amb, consorcio["rotacapixaba"], "joao", 0)
	registrarUsuarioLedger(t, amb, consorcio["rotafluminense"], "joao", 0)

	// Ocupa o único assento de rotafluminense:car-1 com outra reserva, para
	// que a de maria encontre a última perna esgotada: CarregarCaronas exige
	// pelo menos 1 assento, então "sem assento" precisa nascer de outra
	// reserva já confirmada, não de uma carona com 0 lugares.
	rf := consorcio["rotafluminense"]
	if _, _, err := rf.coordenador.Reservar(context.Background(),
		dominio.Passageiro{Ref: "rotafluminense:pedro", Nome: "Pedro Alves"}, "pedro",
		[]dominio.ItemReserva{{CaronaID: "rotafluminense:car-1", De: 0, Ate: 1}}); err != nil {
		t.Fatalf("reserva de ocupação em rotafluminense: %v", err)
	}

	pedidoID := pedidoLedgerNovo(t)
	assinatura := assinarBloquear(t, amb, maria, pedidoID, valorLedgerTresEmpresas, "vaijunto")

	_, _, err := vj.coordenador.ReservarLedger(context.Background(),
		dominio.Passageiro{Ref: "vaijunto:maria", Nome: "Maria Souza"}, "maria",
		itensLedgerTresEmpresas(), maria.endereco, pedidoID, valorLedgerTresEmpresas, assinatura)
	if !errors.Is(err, dominio.ErrSemAssento) {
		var semAssento *dominio.ErroSemAssento
		if !errors.As(err, &semAssento) {
			t.Fatalf("ReservarLedger: err = %v, want SEM_ASSENTO", err)
		}
	}

	esperarSituacaoPedido(t, vj.ledger, pedidoID, ledger.SituacaoEstornado)
	saldo, err := vj.ledger.Saldo(context.Background(), maria.endereco)
	if err != nil {
		t.Fatalf("Saldo: %v", err)
	}
	if saldo != valorLedgerTresEmpresas {
		t.Errorf("saldo de maria = %d, want %d (devolvido inteiro)", saldo, valorLedgerTresEmpresas)
	}

	esperarQuiescencia(t, consorcio)
	todas := auditoriasDe(t, consorcio)
	verificarInvariantesP2(t, todas)
}

// TestTL4_GastoDuploPelaInterface é o TL-4: o mesmo passageiro, com saldo
// para uma reserva só, assina dois BLOQUEAR para pedidos diferentes e os dois
// chegam ao ledger — contornando a D35 (que vive no coordenador, não no
// contrato) com duas chamadas diretas. Um bloqueia; o outro reverte por
// saldo (I-P3-1: a soma de saldos e pedidos nunca passa do emitido).
func TestTL4_GastoDuploPelaInterface(t *testing.T) {
	amb := novoAmbienteLedger(t, time.Hour, 24*time.Hour)
	consorcio := subirConsorcioP2(t, opcoesConsorcio{
		caronas:   map[string][]byte{"vaijunto": {'[', ']'}},
		ledgerAmb: amb,
	})
	vj := consorcio["vaijunto"]
	maria := registrarUsuarioLedger(t, amb, vj, "maria", 5000)

	pedidoA := pedidoLedgerNovo(t)
	pedidoB := pedidoLedgerNovo(t)
	assinA := assinarBloquear(t, amb, maria, pedidoA, 5000, "vaijunto")
	assinB := assinarBloquear(t, amb, maria, pedidoB, 5000, "vaijunto")

	ctx := context.Background()
	_, errA := vj.ledger.Bloquear(ctx, pedidoA, maria.endereco, 5000, "vaijunto", assinA)
	_, errB := vj.ledger.Bloquear(ctx, pedidoB, maria.endereco, 5000, "vaijunto", assinB)

	sucessos := 0
	for _, err := range []error{errA, errB} {
		switch {
		case err == nil:
			sucessos++
		case errors.Is(err, ledger.ErrSaldoInsuficiente):
			// esperado para o segundo
		default:
			t.Fatalf("Bloquear: err = %v, want nil ou ErrSaldoInsuficiente", err)
		}
	}
	if sucessos != 1 {
		t.Fatalf("bloqueios bem-sucedidos = %d, want exatamente 1", sucessos)
	}

	saldo, err := vj.ledger.Saldo(ctx, maria.endereco)
	if err != nil {
		t.Fatalf("Saldo: %v", err)
	}
	if saldo != 0 {
		t.Errorf("saldo restante = %d, want 0 (os 5000 estão presos num pedido só)", saldo)
	}
}

// TestTL5_PassageiroSemSaldo é o TL-5: o bloquear reverte por saldo
// insuficiente, e o RESERVAR termina aí — nenhum PREPARAR chega aos
// participantes, então nenhum assento é tocado.
func TestTL5_PassageiroSemSaldo(t *testing.T) {
	amb := novoAmbienteLedger(t, time.Hour, 24*time.Hour)
	caronas, _, _ := caronasLedgerTresEmpresas(map[string]int{
		"vaijunto": 1, "rotacapixaba": 1, "rotafluminense": 1,
	})
	consorcio := subirConsorcioP2(t, opcoesConsorcio{
		caronas: caronas, ledgerAmb: amb,
	})
	vj := consorcio["vaijunto"]

	// Registrada, mas sem Emitir: saldo zero.
	maria := registrarUsuarioLedger(t, amb, vj, "maria", 0)
	registrarUsuarioLedger(t, amb, vj, "joao", 0)
	registrarUsuarioLedger(t, amb, consorcio["rotacapixaba"], "joao", 0)
	registrarUsuarioLedger(t, amb, consorcio["rotafluminense"], "joao", 0)

	pedidoID := pedidoLedgerNovo(t)
	assinatura := assinarBloquear(t, amb, maria, pedidoID, valorLedgerTresEmpresas, "vaijunto")

	_, _, err := vj.coordenador.ReservarLedger(context.Background(),
		dominio.Passageiro{Ref: "vaijunto:maria", Nome: "Maria Souza"}, "maria",
		itensLedgerTresEmpresas(), maria.endereco, pedidoID, valorLedgerTresEmpresas, assinatura)
	if !errors.Is(err, ledger.ErrSaldoInsuficiente) {
		t.Fatalf("ReservarLedger: err = %v, want ErrSaldoInsuficiente", err)
	}

	// Nenhuma perna remota foi tocada: nem rotacapixaba, nem rotafluminense
	// têm participação para uma transação que nunca chegou a votar.
	for _, nome := range []string{"rotacapixaba", "rotafluminense"} {
		carona, _, err := consorcio[nome].estado.DetalharCarona(nome+":car-1", "joao")
		if err != nil {
			t.Fatalf("DetalharCarona %s: %v", nome, err)
		}
		if carona.Livres[0] != 1 {
			t.Errorf("%s: livres = %d, want 1 (assento nunca tocado)", nome, carona.Livres[0])
		}
	}
}

// TestTL6_QuedaDoCoordenadorDepoisDoBloquear é o TL-6: o coordenador cai no
// ponto coord-apos-bloquear (D31), depois do recibo do bloquear e antes de
// decidir qualquer coisa. No replay, a recuperação encontra PEDIDO_REGISTRADO
// sem decisão e estorna (seção 6.5) — o abort presumido da D23, agora
// estendido ao ledger.
func TestTL6_QuedaDoCoordenadorDepoisDoBloquear(t *testing.T) {
	amb := novoAmbienteLedger(t, time.Hour, 24*time.Hour)
	caronas, _, _ := caronasLedgerTresEmpresas(map[string]int{
		"vaijunto": 1, "rotacapixaba": 1, "rotafluminense": 1,
	})
	dirLogs := t.TempDir()
	op := opcoesConsorcio{
		caronas:   caronas,
		ledgerAmb: amb,
		dirLogs:   dirLogs,
		falhaEm:   map[string]string{"vaijunto": string(transacao.PontoCoordAposBloquear)},
	}
	consorcio := subirConsorcioP2(t, op)
	vj := consorcio["vaijunto"]

	maria := registrarUsuarioLedger(t, amb, vj, "maria", valorLedgerTresEmpresas)
	registrarUsuarioLedger(t, amb, vj, "joao", 0)
	registrarUsuarioLedger(t, amb, consorcio["rotacapixaba"], "joao", 0)
	registrarUsuarioLedger(t, amb, consorcio["rotafluminense"], "joao", 0)

	pedidoID := pedidoLedgerNovo(t)
	assinatura := assinarBloquear(t, amb, maria, pedidoID, valorLedgerTresEmpresas, "vaijunto")

	go func() {
		_, _, _ = vj.coordenador.ReservarLedger(context.Background(),
			dominio.Passageiro{Ref: "vaijunto:maria", Nome: "Maria Souza"}, "maria",
			itensLedgerTresEmpresas(), maria.endereco, pedidoID, valorLedgerTresEmpresas, assinatura)
	}()

	ponto := esperarQueda(t, vj)
	if ponto != transacao.PontoCoordAposBloquear {
		t.Fatalf("queda no ponto %q, want %q", ponto, transacao.PontoCoordAposBloquear)
	}

	nova := religarEmpresa(t, consorcio, "vaijunto", op)
	esperarSituacaoPedido(t, nova.ledger, pedidoID, ledger.SituacaoEstornado)

	saldo, err := nova.ledger.Saldo(context.Background(), maria.endereco)
	if err != nil {
		t.Fatalf("Saldo: %v", err)
	}
	if saldo != valorLedgerTresEmpresas {
		t.Errorf("saldo de maria = %d, want %d (devolvido pela recuperação)", saldo, valorLedgerTresEmpresas)
	}
}

// TestTL7_QuedaDepoisDeDecisaoConfirmar é o TL-7: o coordenador cai no ponto
// coord-antes-de-vincular (D31), com DECISAO_CONFIRMAR e o aviso
// LEDGER_VINCULAR já gravados com fsync, mas a entrega ainda não disparada.
// Na volta, a retomada do outbox (seção 9.3) entrega o `vincular`.
func TestTL7_QuedaDepoisDeDecisaoConfirmar(t *testing.T) {
	amb := novoAmbienteLedger(t, time.Hour, 24*time.Hour)
	caronas, _, _ := caronasLedgerTresEmpresas(map[string]int{
		"vaijunto": 1, "rotacapixaba": 1, "rotafluminense": 1,
	})
	dirLogs := t.TempDir()
	op := opcoesConsorcio{
		caronas:   caronas,
		ledgerAmb: amb,
		dirLogs:   dirLogs,
		falhaEm:   map[string]string{"vaijunto": string(transacao.PontoCoordAntesDeVincular)},
	}
	consorcio := subirConsorcioP2(t, op)
	vj := consorcio["vaijunto"]

	maria := registrarUsuarioLedger(t, amb, vj, "maria", valorLedgerTresEmpresas)
	registrarUsuarioLedger(t, amb, vj, "joao", 0)
	registrarUsuarioLedger(t, amb, consorcio["rotacapixaba"], "joao", 0)
	registrarUsuarioLedger(t, amb, consorcio["rotafluminense"], "joao", 0)

	pedidoID := pedidoLedgerNovo(t)
	assinatura := assinarBloquear(t, amb, maria, pedidoID, valorLedgerTresEmpresas, "vaijunto")

	var txID string
	go func() {
		r, _, _ := vj.coordenador.ReservarLedger(context.Background(),
			dominio.Passageiro{Ref: "vaijunto:maria", Nome: "Maria Souza"}, "maria",
			itensLedgerTresEmpresas(), maria.endereco, pedidoID, valorLedgerTresEmpresas, assinatura)
		txID = r.ID
	}()

	ponto := esperarQueda(t, vj)
	if ponto != transacao.PontoCoordAntesDeVincular {
		t.Fatalf("queda no ponto %q, want %q", ponto, transacao.PontoCoordAntesDeVincular)
	}

	nova := religarEmpresa(t, consorcio, "vaijunto", op)

	// A reserva sobreviveu ao replay (DECISAO_CONFIRMAR estava com fsync);
	// o txID é lido dela, e não da goroutine que caiu antes de atribuí-lo.
	// ReservasLedgerAtivas, e não ReservasNaoConcluidas, porque esta última
	// também fica vazia assim que a recuperação reenvia CONFIRMAR e termina
	// a fase 2 — o que pode já ter acontecido pelo tempo desta leitura.
	ativas := nova.estado.ReservasLedgerAtivas()
	if len(ativas) != 1 {
		t.Fatalf("ReservasLedgerAtivas = %d, want 1", len(ativas))
	}
	txID = ativas[0].ID

	esperarSituacaoLedger(t, amb, nova.ledger, txID, ledger.SituacaoVinculado)
}

// TestTL8_BloquearDepoisDoEstornar é o TL-8: um `estornar` chega ao ledger
// antes do `bloquear` correspondente — o veto da D38 aplicado ao contrato
// (seção 6.2, item 3). O pedido fica VETADO, e o `bloquear` atrasado
// reverte sem prender nada.
func TestTL8_BloquearDepoisDoEstornar(t *testing.T) {
	amb := novoAmbienteLedger(t, time.Hour, 24*time.Hour)
	consorcio := subirConsorcioP2(t, opcoesConsorcio{
		caronas:   map[string][]byte{"vaijunto": {'[', ']'}},
		ledgerAmb: amb,
	})
	vj := consorcio["vaijunto"]
	maria := registrarUsuarioLedger(t, amb, vj, "maria", 5000)

	pedidoID := pedidoLedgerNovo(t)
	ctx := context.Background()

	if _, err := vj.ledger.Estornar(ctx, pedidoID); err != nil {
		t.Fatalf("Estornar (veto): %v", err)
	}
	esperarSituacaoPedido(t, vj.ledger, pedidoID, ledger.SituacaoVetado)

	assinatura := assinarBloquear(t, amb, maria, pedidoID, 5000, "vaijunto")
	_, err := vj.ledger.Bloquear(ctx, pedidoID, maria.endereco, 5000, "vaijunto", assinatura)
	if !errors.Is(err, ledger.ErrViolacao) {
		t.Fatalf("Bloquear sobre pedido vetado: err = %v, want ErrViolacao", err)
	}

	saldo, err := vj.ledger.Saldo(ctx, maria.endereco)
	if err != nil {
		t.Fatalf("Saldo: %v", err)
	}
	if saldo != 5000 {
		t.Errorf("saldo de maria = %d, want 5000 (intacto)", saldo)
	}
}

// TestTL9_CancelamentoPeloPassageiro é o TL-9: dentro do prazo, o
// `cancelar` devolve 100% e os assentos; fora do prazo, o contrato recusa e
// nada muda — sem revalidar o prazo no servidor (D52), que só obedece ao
// resultado do ledger.
func TestTL9_CancelamentoPeloPassageiro(t *testing.T) {
	amb := novoAmbienteLedger(t, time.Hour, 24*time.Hour)

	cenario := func(t *testing.T, dentroDoPrazo bool) {
		caronas, partida, _ := caronasLedgerTresEmpresas(map[string]int{
			"vaijunto": 1, "rotacapixaba": 1, "rotafluminense": 1,
		})
		consorcio := subirConsorcioP2(t, opcoesConsorcio{
			caronas: caronas, auditoria: true, ledgerAmb: amb,
		})
		vj := consorcio["vaijunto"]

		maria := registrarUsuarioLedger(t, amb, vj, "maria", valorLedgerTresEmpresas)
		registrarUsuarioLedger(t, amb, vj, "joao", 0)
		registrarUsuarioLedger(t, amb, consorcio["rotacapixaba"], "joao", 0)
		registrarUsuarioLedger(t, amb, consorcio["rotafluminense"], "joao", 0)

		pedidoID := pedidoLedgerNovo(t)
		assinaturaBloquear := assinarBloquear(t, amb, maria, pedidoID, valorLedgerTresEmpresas, "vaijunto")
		reservaFeita, _, err := vj.coordenador.ReservarLedger(context.Background(),
			dominio.Passageiro{Ref: "vaijunto:maria", Nome: "Maria Souza"}, "maria",
			itensLedgerTresEmpresas(), maria.endereco, pedidoID, valorLedgerTresEmpresas, assinaturaBloquear)
		if err != nil {
			t.Fatalf("ReservarLedger: %v", err)
		}
		esperarSituacaoLedger(t, amb, vj.ledger, reservaFeita.ID, ledger.SituacaoVinculado)

		if !dentroDoPrazo {
			// A antecedência é de 1h: adianta o relógio da cadeia para 30 min
			// antes da partida, dentro da janela em que o contrato recusa.
			amb.AvancarTempo(t, time.Until(partida)-30*time.Minute)
		}

		assinaturaCancelar := assinarCancelar(t, amb, maria, reservaFeita.ID)
		avisos, err := vj.coordenador.CancelarReservaLedger(context.Background(), reservaFeita.ID, "maria", assinaturaCancelar)

		if dentroDoPrazo {
			if err != nil {
				t.Fatalf("CancelarReservaLedger: %v", err)
			}
			vj.entregador.Enfileirar(avisos)
			esperarSituacaoLedger(t, amb, vj.ledger, reservaFeita.ID, ledger.SituacaoCancelado)
			saldo, err := vj.ledger.Saldo(context.Background(), maria.endereco)
			if err != nil {
				t.Fatalf("Saldo: %v", err)
			}
			if saldo != valorLedgerTresEmpresas {
				t.Errorf("saldo de maria = %d, want %d (devolvido inteiro)", saldo, valorLedgerTresEmpresas)
			}
			r, _ := vj.estado.Reserva(reservaFeita.ID)
			if r.Ativa {
				t.Errorf("reserva %s ainda ativa, want cancelada", reservaFeita.ID)
			}
		} else {
			if !errors.Is(err, ledger.ErrForaDoPrazo) {
				t.Fatalf("CancelarReservaLedger fora do prazo: err = %v, want ErrForaDoPrazo", err)
			}
			r, _ := vj.estado.Reserva(reservaFeita.ID)
			if !r.Ativa {
				t.Errorf("reserva %s foi desativada, want continuar ativa (cancelamento recusado)", reservaFeita.ID)
			}
			situacao, err := vj.ledger.SituacaoDaViagem(context.Background(), reservaFeita.ID)
			if err != nil || situacao != ledger.SituacaoVinculado {
				t.Errorf("situação da viagem = %v (err=%v), want VINCULADO (nada mudou)", situacao, err)
			}
		}
	}

	t.Run("dentro_do_prazo", func(t *testing.T) { cenario(t, true) })
	t.Run("fora_do_prazo", func(t *testing.T) { cenario(t, false) })
}

// TestTL10_CancelamentoDeCaronaComReservaDeOutraEmpresa é o TL-10: o
// motorista de uma perna intermediária cancela a própria carona, e a cascata
// (seção 7.2) chega ao coordenador — outra empresa — que decide o
// cancelamento do itinerário inteiro e propaga o LEDGER_CANCELAR_POR_CARONA:
// 100% de volta ao passageiro, e um cancelamento tardio para o motorista
// (dentro da janela de 24h desta config).
func TestTL10_CancelamentoDeCaronaComReservaDeOutraEmpresa(t *testing.T) {
	amb := novoAmbienteLedger(t, time.Hour, 24*time.Hour)
	caronas, _, _ := caronasLedgerTresEmpresas(map[string]int{
		"vaijunto": 1, "rotacapixaba": 1, "rotafluminense": 1,
	})
	consorcio := subirConsorcioP2(t, opcoesConsorcio{
		caronas: caronas, auditoria: true, ledgerAmb: amb,
	})
	vj, rc := consorcio["vaijunto"], consorcio["rotacapixaba"]

	maria := registrarUsuarioLedger(t, amb, vj, "maria", valorLedgerTresEmpresas)
	registrarUsuarioLedger(t, amb, vj, "joao", 0)
	joaoRC := registrarUsuarioLedger(t, amb, rc, "joao", 0)
	registrarUsuarioLedger(t, amb, consorcio["rotafluminense"], "joao", 0)

	pedidoID := pedidoLedgerNovo(t)
	assinaturaBloquear := assinarBloquear(t, amb, maria, pedidoID, valorLedgerTresEmpresas, "vaijunto")
	reservaFeita, _, err := vj.coordenador.ReservarLedger(context.Background(),
		dominio.Passageiro{Ref: "vaijunto:maria", Nome: "Maria Souza"}, "maria",
		itensLedgerTresEmpresas(), maria.endereco, pedidoID, valorLedgerTresEmpresas, assinaturaBloquear)
	if err != nil {
		t.Fatalf("ReservarLedger: %v", err)
	}
	esperarSituacaoLedger(t, amb, vj.ledger, reservaFeita.ID, ledger.SituacaoVinculado)

	// rotacapixaba, dona da perna do meio, não coordena esta reserva: a
	// cascata precisa atravessar para vaijunto decidir e falar com o ledger.
	assinaturaCarona := assinarCancelarCarona(t, amb, joaoRC, "rotacapixaba:car-1")
	_, avisos, err := rc.participante.CancelarCaronaLedger(context.Background(),
		"rotacapixaba:car-1", "joao", joaoRC.endereco, assinaturaCarona, time.Now())
	if err != nil {
		t.Fatalf("CancelarCaronaLedger: %v", err)
	}
	rc.entregador.Enfileirar(avisos)

	esperarSituacaoLedger(t, amb, vj.ledger, reservaFeita.ID, ledger.SituacaoCancelado)

	saldo, err := vj.ledger.Saldo(context.Background(), maria.endereco)
	if err != nil {
		t.Fatalf("Saldo: %v", err)
	}
	if saldo != valorLedgerTresEmpresas {
		t.Errorf("saldo de maria = %d, want %d (devolvido inteiro)", saldo, valorLedgerTresEmpresas)
	}

	reputacao, err := vj.ledger.Reputacao(context.Background(), joaoRC.endereco)
	if err != nil {
		t.Fatalf("Reputacao: %v", err)
	}
	if reputacao.CancelamentosTardios != 1 {
		t.Errorf("cancelamentos tardios de joao (rotacapixaba) = %d, want 1", reputacao.CancelamentosTardios)
	}

	esperarQuiescencia(t, consorcio)
	todas := auditoriasDe(t, consorcio)
	verificarInvariantesP2(t, todas)
}

// caronaLedgerUmaEmpresa é caronasLedgerTresEmpresas com uma perna só, para
// os testes de identidade e reputação do TL-11, que não precisam das três
// empresas.
func caronaLedgerUmaEmpresa(empresa string, precoCentavos int) ([]byte, time.Time, time.Time) {
	agora := time.Now().In(dominio.FusoDasCidades())
	partida := agora.Add(2 * time.Hour)
	chegada := agora.Add(3 * time.Hour)
	carona := fmt.Appendf(nil, `[{"id":%q,"motorista":"joao",
		"rota":["Salvador","Feira de Santana"],"horarios":[%q,%q],
		"assentos":1,"precos_centavos":[%d]}]`,
		empresa+":car-1", partida.Format(time.RFC3339), chegada.Format(time.RFC3339), precoCentavos)
	return carona, partida, chegada
}

// TestTL11_RegistroDuplicadoEMigracaoComReputacaoIntacta é o TL-11 (seção
// 12.3 do PROJETO_P3.md): uma chave nova para um CPF já registrado é
// recusada com IDENTIDADE_JA_REGISTRADA (D53, Identidade.sol); a migração
// com a chave antiga passa para a nova empresa sem tocar a reputação já
// construída — a garantia inteira de D53 é essa: trocar de empresa não é
// trocar de identidade.
func TestTL11_RegistroDuplicadoEMigracaoComReputacaoIntacta(t *testing.T) {
	amb := novoAmbienteLedger(t, time.Hour, 24*time.Hour)
	const preco = 2000
	carona, _, chegada := caronaLedgerUmaEmpresa("vaijunto", preco)
	consorcio := subirConsorcioP2(t, opcoesConsorcio{
		// rotacapixaba entra vazia: é só o destino da migração de joao, sem
		// caronas próprias neste teste.
		caronas:            map[string][]byte{"vaijunto": carona, "rotacapixaba": {'[', ']'}},
		auditoria:          true,
		ledgerAmb:          amb,
		intervaloConclusao: 50 * time.Millisecond,
	})
	vj, rc := consorcio["vaijunto"], consorcio["rotacapixaba"]
	ctx := context.Background()

	maria := registrarUsuarioLedger(t, amb, vj, "maria", preco)

	// joao é registrado aqui, e não por registrarUsuarioLedger, porque o
	// teste precisa do hashIdentidade exato para tentar reaproveitá-lo numa
	// chave nova a seguir — hashIdentidade representa "o CPF de joao".
	chaveJoao, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey joao: %v", err)
	}
	enderecoJoao := crypto.PubkeyToAddress(chaveJoao.PublicKey)
	hashIdentidade := crypto.Keccak256Hash([]byte("joao-cpf-fixo-tl11"))
	if _, err := vj.ledger.Registrar(ctx, enderecoJoao, hashIdentidade); err != nil {
		t.Fatalf("Registrar joao: %v", err)
	}
	if err := vj.estado.RegistrarCarteira("joao", enderecoJoao.Hex()); err != nil {
		t.Fatalf("RegistrarCarteira joao: %v", err)
	}
	joao := usuarioLedger{chave: chaveJoao, endereco: enderecoJoao}

	// Uma viagem completa de verdade, para joao ter reputação a perder caso a
	// migração a resetasse por engano.
	pedidoID := pedidoLedgerNovo(t)
	assinaturaBloquear := assinarBloquear(t, amb, maria, pedidoID, preco, "vaijunto")
	reservaFeita, _, err := vj.coordenador.ReservarLedger(context.Background(),
		dominio.Passageiro{Ref: "vaijunto:maria", Nome: "Maria Souza"}, "maria",
		[]dominio.ItemReserva{{CaronaID: "vaijunto:car-1", De: 0, Ate: 1}},
		maria.endereco, pedidoID, preco, assinaturaBloquear)
	if err != nil {
		t.Fatalf("ReservarLedger: %v", err)
	}
	esperarSituacaoLedger(t, amb, vj.ledger, reservaFeita.ID, ledger.SituacaoVinculado)

	amb.AvancarTempo(t, time.Until(chegada)+time.Minute)
	if _, err := vj.ledger.Concluir(ctx, reservaFeita.ID); err != nil {
		t.Fatalf("Concluir: %v", err)
	}
	esperarSituacaoLedger(t, amb, vj.ledger, reservaFeita.ID, ledger.SituacaoConcluido)

	digestAvaliar, err := carteira.DigestAvaliar(amb.chainID, amb.contrato, reservaFeita.ID, joao.endereco, 5)
	if err != nil {
		t.Fatalf("DigestAvaliar: %v", err)
	}
	assinaturaAvaliar, err := carteira.Assinar(maria.chave, digestAvaliar)
	if err != nil {
		t.Fatalf("Assinar AVALIAR: %v", err)
	}
	if _, err := vj.ledger.Avaliar(ctx, reservaFeita.ID, joao.endereco, 5, assinaturaAvaliar); err != nil {
		t.Fatalf("Avaliar: %v", err)
	}

	antes, err := vj.ledger.Reputacao(ctx, joao.endereco)
	if err != nil {
		t.Fatalf("Reputacao (antes): %v", err)
	}
	if antes.Avaliacoes != 1 {
		t.Fatalf("avaliações de joao antes da migração = %d, want 1", antes.Avaliacoes)
	}

	// Uma chave NOVA para o mesmo CPF (mesmo hashIdentidade), em outra
	// empresa: o contrato recusa — ninguém reabre a própria reputação do
	// zero só trocando de chave.
	chaveNova, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey chaveNova: %v", err)
	}
	enderecoNovo := crypto.PubkeyToAddress(chaveNova.PublicKey)
	_, err = rc.ledger.Registrar(ctx, enderecoNovo, hashIdentidade)
	if !errors.Is(err, ledger.ErrIdentidadeJaRegistrada) {
		t.Fatalf("Registrar com chave nova para CPF já registrado: err = %v, want ErrIdentidadeJaRegistrada", err)
	}

	// Migração com a chave ANTIGA: passa, e a reputação não muda.
	nonce, err := rc.ledger.Nonce(ctx, joao.endereco)
	if err != nil {
		t.Fatalf("Nonce: %v", err)
	}
	digestMigrar, err := carteira.DigestMigrar(amb.chainID, amb.contrato, "rotacapixaba", new(big.Int).SetUint64(nonce))
	if err != nil {
		t.Fatalf("DigestMigrar: %v", err)
	}
	assinaturaMigrar, err := carteira.Assinar(joao.chave, digestMigrar)
	if err != nil {
		t.Fatalf("Assinar MIGRAR: %v", err)
	}
	if _, err := rc.ledger.Migrar(ctx, joao.endereco, "rotacapixaba", assinaturaMigrar); err != nil {
		t.Fatalf("Migrar: %v", err)
	}

	usuario, err := vj.ledger.Usuario(ctx, joao.endereco)
	if err != nil {
		t.Fatalf("Usuario: %v", err)
	}
	if usuario.Empresa != "rotacapixaba" {
		t.Errorf("empresa de joao depois da migração = %q, want rotacapixaba", usuario.Empresa)
	}

	depois, err := vj.ledger.Reputacao(ctx, joao.endereco)
	if err != nil {
		t.Fatalf("Reputacao (depois): %v", err)
	}
	if depois.Avaliacoes != antes.Avaliacoes || depois.SomaNotas != antes.SomaNotas {
		t.Errorf("reputação mudou com a migração: antes = %+v, depois = %+v", antes, depois)
	}

	esperarQuiescencia(t, consorcio)
	todas := auditoriasDe(t, consorcio)
	verificarInvariantesP2(t, todas)
}

// TestFluxoCompletoComLedgerPeloProtocolo é o teste de fumaça da fase P3-4
// (seção 14 do PROJETO_P3.md): carteira, créditos, busca, reserva, conclusão
// e avaliação, tudo pelo protocolo v3 de verdade — uma conexão TCP, como um
// CLI faria —, e não pelo Coordenador direto como os demais TL-*. É esta
// cobertura que falta às pontas (servidor/carteira.go e as mensagens
// REGISTRAR_CARTEIRA, COMPRAR_CREDITOS e AVALIAR), que nenhum TL anterior
// exercitava pela rede.
func TestFluxoCompletoComLedgerPeloProtocolo(t *testing.T) {
	amb := novoAmbienteLedger(t, time.Hour, 24*time.Hour)
	const preco = 2500
	carona, partida, chegada := caronaLedgerUmaEmpresa("vaijunto", preco)
	consorcio := subirConsorcioP2(t, opcoesConsorcio{
		caronas:            map[string][]byte{"vaijunto": carona},
		tcp:                true,
		busca:              true,
		auditoria:          true,
		ledgerAmb:          amb,
		intervaloConclusao: 50 * time.Millisecond,
	})
	vj := consorcio["vaijunto"]
	ctx := context.Background()

	// joao (motorista) é registrado direto no ledger, fora do protocolo: o
	// que este teste afirma pela rede é o lado do passageiro.
	registrarUsuarioLedger(t, amb, vj, "joao", 0)

	c := conectar(t, vj.endereco)
	login := c.entrar("maria", "abcd")
	if login.Ledger == nil {
		t.Fatalf("LOGIN sem ledger: ChainID = %+v, want não-nulo com --ledger", login.Ledger)
	}
	if login.Endereco != "" {
		t.Fatalf("LOGIN.endereco = %q, want vazio (maria ainda não registrou carteira)", login.Endereco)
	}

	// 1) Carteira (seção 8.1): maria registra uma chave nova.
	chaveMaria, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey maria: %v", err)
	}
	enderecoMaria := crypto.PubkeyToAddress(chaveMaria.PublicKey)
	digestRegistro, err := carteira.DigestRegistro(
		big.NewInt(login.Ledger.ChainID), common.HexToAddress(login.Ledger.Contrato), "vaijunto", "maria", enderecoMaria)
	if err != nil {
		t.Fatalf("DigestRegistro: %v", err)
	}
	assinaturaRegistro, err := carteira.Assinar(chaveMaria, digestRegistro)
	if err != nil {
		t.Fatalf("Assinar REGISTRO: %v", err)
	}
	var registroResp protocolo.RegistrarCarteiraResposta
	c.exigirOK(protocolo.TipoRegistrarCarteira, protocolo.RegistrarCarteiraRequisicao{
		Endereco:   enderecoMaria.Hex(),
		Assinatura: carteira.CodificarAssinatura(assinaturaRegistro),
	}, &registroResp)
	if registroResp.Endereco != enderecoMaria.Hex() {
		t.Fatalf("REGISTRAR_CARTEIRA.endereco = %q, want %q", registroResp.Endereco, enderecoMaria.Hex())
	}

	// 2) Créditos (seção 11.2): compra o valor exato da viagem.
	var saldoResp protocolo.ComprarCreditosResposta
	c.exigirOK(protocolo.TipoComprarCreditos, protocolo.ComprarCreditosRequisicao{ValorCentavos: preco}, &saldoResp)
	if saldoResp.SaldoCentavos != preco {
		t.Fatalf("COMPRAR_CREDITOS.saldo_centavos = %d, want %d", saldoResp.SaldoCentavos, preco)
	}
	var consultaResp protocolo.ConsultarSaldoResposta
	c.exigirOK(protocolo.TipoConsultarSaldo, vazio, &consultaResp)
	if consultaResp.SaldoCentavos != preco {
		t.Fatalf("CONSULTAR_SALDO.saldo_centavos = %d, want %d", consultaResp.SaldoCentavos, preco)
	}

	// 3) Busca (seção 5.8): a mesma consulta de sempre, agora sobre uma
	// empresa em modo ledger.
	var buscaResp protocolo.BuscarItinerariosResposta
	c.exigirOK(protocolo.TipoBuscarItinerarios, protocolo.BuscarItinerariosRequisicao{
		Origem: "Salvador", Destino: "Feira de Santana", Data: partida.Format("2006-01-02"),
	}, &buscaResp)
	if len(buscaResp.Itinerarios) != 1 {
		t.Fatalf("BUSCAR_ITINERARIOS: %d itinerários, want 1", len(buscaResp.Itinerarios))
	}

	// 4) Reserva (seção 11.1, D50): maria assina BLOQUEAR para o valor exato
	// do itinerário encontrado.
	pedidoIDBrutos, pedidoIDTexto, err := carteira.GerarPedidoID()
	if err != nil {
		t.Fatalf("GerarPedidoID: %v", err)
	}
	digestBloquear, err := carteira.DigestBloquear(
		amb.chainID, amb.contrato, pedidoIDBrutos, big.NewInt(int64(preco)), "vaijunto")
	if err != nil {
		t.Fatalf("DigestBloquear: %v", err)
	}
	assinaturaBloquear, err := carteira.Assinar(chaveMaria, digestBloquear)
	if err != nil {
		t.Fatalf("Assinar BLOQUEAR: %v", err)
	}
	var reservaResp protocolo.ReservarResposta
	c.exigirOK(protocolo.TipoReservar, protocolo.ReservarRequisicao{
		Trechos: []protocolo.ItemReserva{{CaronaID: "vaijunto:car-1", De: 0, Ate: 1}},
		Pedido: &protocolo.PedidoLedger{
			PedidoID:      pedidoIDTexto,
			ValorCentavos: preco,
			Assinatura:    carteira.CodificarAssinatura(assinaturaBloquear),
		},
	}, &reservaResp)
	if reservaResp.PrecoTotalCentavos != preco {
		t.Fatalf("RESERVAR.preco_total_centavos = %d, want %d", reservaResp.PrecoTotalCentavos, preco)
	}
	esperarSituacaoLedger(t, amb, vj.ledger, reservaResp.ReservaID, ledger.SituacaoVinculado)

	// 5) Conclusão (seção 6.6): avança o relógio da cadeia até depois da
	// chegada e chama Concluir direto, como a tarefa periódica chamaria se o
	// tempo real também tivesse passado (mesma ressalva de TestTL2).
	amb.AvancarTempo(t, time.Until(chegada)+time.Minute)
	if _, err := vj.ledger.Concluir(ctx, reservaResp.ReservaID); err != nil {
		t.Fatalf("Concluir: %v", err)
	}
	esperarSituacaoLedger(t, amb, vj.ledger, reservaResp.ReservaID, ledger.SituacaoConcluido)

	var listaResp protocolo.ListarMinhasReservasResposta
	c.exigirOK(protocolo.TipoListarMinhasReservas, protocolo.ListarMinhasReservasRequisicao{}, &listaResp)
	if len(listaResp.Reservas) != 1 {
		t.Fatalf("LISTAR_MINHAS_RESERVAS: %d reservas, want 1", len(listaResp.Reservas))
	}
	reserva := listaResp.Reservas[0]
	if reserva.Pagamento != ledger.SituacaoConcluido.String() {
		t.Errorf("LISTAR_MINHAS_RESERVAS.pagamento = %q, want %q", reserva.Pagamento, ledger.SituacaoConcluido.String())
	}
	if len(reserva.Trechos) != 1 || reserva.Trechos[0].Endereco == "" {
		t.Fatalf("LISTAR_MINHAS_RESERVAS: trecho sem endereço do motorista: %+v", reserva.Trechos)
	}
	motoristaEndereco := common.HexToAddress(reserva.Trechos[0].Endereco)

	// 6) Avaliação (D53): maria assina AVALIAR para joao, pelo protocolo.
	digestAvaliar, err := carteira.DigestAvaliar(amb.chainID, amb.contrato, reserva.ReservaID, motoristaEndereco, 5)
	if err != nil {
		t.Fatalf("DigestAvaliar: %v", err)
	}
	assinaturaAvaliar, err := carteira.Assinar(chaveMaria, digestAvaliar)
	if err != nil {
		t.Fatalf("Assinar AVALIAR: %v", err)
	}
	c.exigirOK(protocolo.TipoAvaliar, protocolo.AvaliarRequisicao{
		ReservaID:  reserva.ReservaID,
		CaronaID:   reserva.Trechos[0].CaronaID,
		Nota:       5,
		Assinatura: carteira.CodificarAssinatura(assinaturaAvaliar),
	}, nil)

	var reputacaoResp protocolo.ConsultarReputacaoResposta
	c.exigirOK(protocolo.TipoConsultarReputacao, protocolo.ConsultarReputacaoRequisicao{Endereco: motoristaEndereco.Hex()}, &reputacaoResp)
	if reputacaoResp.Avaliacoes != 1 || reputacaoResp.MediaNotas != 5 {
		t.Errorf("CONSULTAR_REPUTACAO = %+v, want 1 avaliação com média 5", reputacaoResp)
	}

	esperarQuiescencia(t, consorcio)
	todas := auditoriasDe(t, consorcio)
	verificarInvariantesP2(t, todas)
}

// TestTL12_ModoSemLedgerContinuaComoNoP2 é o TL-12: sem --ledger (D54), o
// Coordenador se comporta exatamente como no P2 — mesma assinatura de
// Reservar e CancelarReserva, mesmo resultado —, e é isso que todo o resto
// deste pacote de testes já demonstra ao passar sem nenhuma alteração. Este
// teste é só a afirmação direta, local, de que um Coordenador sem Ledger
// configurado (ConfigCoordenador.Ledger == nil, o zero-value) nunca toca os
// métodos *Ledger — eles não têm como ser chamados por acidente pelo
// caminho do P2, porque Reservar e ReservarLedger são métodos diferentes.
func TestTL12_ModoSemLedgerContinuaComoNoP2(t *testing.T) {
	consorcio := subirConsorcioP2(t, opcoesConsorcio{
		caronas:   map[string][]byte{"vaijunto": caronasDe("vaijunto", 1)},
		tcp:       true,
		auditoria: true,
		// ledgerAmb ausente: modo P2 (D54).
	})

	cliente := conectar(t, consorcio["vaijunto"].endereco)
	cliente.entrar("maria", "abcd")
	resposta := cliente.enviar(protocolo.TipoReservar, reserva(trecho("vaijunto:car-1", 0, 1)))
	if resposta.Status != "OK" {
		t.Fatalf("RESERVAR sem ledger: status = %s, codigo = %s, want OK", resposta.Status, resposta.Codigo)
	}

	esperarQuiescencia(t, consorcio)
	todas := auditoriasDe(t, consorcio)
	verificarInvariantesP2(t, todas)
}
