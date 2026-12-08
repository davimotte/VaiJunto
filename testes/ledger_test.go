package testes

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"testing"
	"time"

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
