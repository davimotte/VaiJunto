package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"sort"

	"github.com/ethereum/go-ethereum/common"

	"vaijunto/internal/ledger"
)

// comandoCadeia é "cadeia" (seção 10): altura e hash do último bloco de
// cada nó, mais a altura exata em que um nó passa a divergir da maioria —
// é com isso que o auditor aponta, no telão, qual nó foi adulterado (D56).
func comandoCadeia(ctx context.Context, urls []string) {
	infos := ledger.Alturas(ctx, urls)

	tab := novaTabela()
	fmt.Fprintln(tab, "NO\tALTURA\tHASH\tHASH DO PAI\tERRO")
	for _, info := range infos {
		erro := ""
		if info.Erro != nil {
			erro = info.Erro.Error()
		}
		fmt.Fprintf(tab, "%s\t%d\t%s\t%s\t%s\n", info.URL, info.Altura, info.Hash.Hex(), info.HashPai.Hex(), erro)
	}
	tab.Flush()

	var minAltura uint64
	primeiro := true
	for _, info := range infos {
		if info.Erro != nil {
			continue
		}
		if primeiro || info.Altura < minAltura {
			minAltura = info.Altura
			primeiro = false
		}
	}
	if primeiro {
		fmt.Println("\nnenhum no respondeu: nada para comparar")
		return
	}

	divergeDesde := map[string]uint64{}
	faltam := len(urls)
	for h := uint64(0); h <= minAltura && faltam > 0; h++ {
		hashes := ledger.HashNaAltura(ctx, urls, h)
		maioria := hashMaisComum(hashes)
		for _, u := range urls {
			if _, jaMarcado := divergeDesde[u]; jaMarcado {
				continue
			}
			hash, ok := hashes[u]
			if !ok {
				continue
			}
			if hash != maioria {
				divergeDesde[u] = h
				faltam--
			}
		}
	}

	fmt.Println()
	if len(divergeDesde) == 0 {
		fmt.Printf("todos os nós concordam, hash a hash, até a altura %d (a menor altura comum)\n", minAltura)
		return
	}
	for _, u := range urls {
		if altura, ok := divergeDesde[u]; ok {
			fmt.Printf("NO DIVERGENTE: %s diverge da maioria a partir da altura %d\n", u, altura)
		}
	}
}

func hashMaisComum(hashes map[string]common.Hash) common.Hash {
	contagem := map[common.Hash]int{}
	for _, h := range hashes {
		contagem[h]++
	}
	var maioria common.Hash
	melhor := -1
	// ordena as chaves só para que, em caso de empate, o resultado não
	// dependa da ordem de iteração do mapa (determinismo do relatório).
	chaves := make([]common.Hash, 0, len(contagem))
	for h := range contagem {
		chaves = append(chaves, h)
	}
	sort.Slice(chaves, func(i, j int) bool { return chaves[i].Hex() < chaves[j].Hex() })
	for _, h := range chaves {
		if contagem[h] > melhor {
			melhor = contagem[h]
			maioria = h
		}
	}
	return maioria
}

// comandoSaldo é "saldo <endereco>" (seção 10): saldo atual e o extrato
// reconstruído só dos eventos, com a conferência de que o extrato fecha.
func comandoSaldo(ctx context.Context, ledgers []*ledger.Ledger, rotulos []string, endereco common.Address) {
	tab := novaTabela()
	fmt.Fprintln(tab, "NO\tSALDO\tEXTRATO\tFECHA?")
	var extratoRepresentativo []ledger.LancamentoSaldo
	var ledgerRepresentativo *ledger.Ledger
	for i, l := range ledgers {
		saldo, errSaldo := l.Saldo(ctx, endereco)
		lancamentos, errExtrato := l.ExtratoDeSaldo(ctx, endereco)
		if errSaldo != nil || errExtrato != nil {
			fmt.Fprintf(tab, "%s\tERRO\tERRO\t-\t(%v / %v)\n", rotulos[i], errSaldo, errExtrato)
			continue
		}
		soma := 0
		for _, l := range lancamentos {
			soma += l.DeltaCentavos
		}
		fmt.Fprintf(tab, "%s\t%d\t%d\t%v\n", rotulos[i], saldo, soma, soma == saldo)
		if ledgerRepresentativo == nil {
			extratoRepresentativo = lancamentos
			ledgerRepresentativo = l
		}
	}
	tab.Flush()

	fmt.Println("\nextrato (eventos, em ordem de bloco):")
	tab = novaTabela()
	fmt.Fprintln(tab, "BLOCO\tTEMPO\tTIPO\tDELTA (centavos)\tREFERENCIA")
	for _, lcto := range extratoRepresentativo {
		fmt.Fprintf(tab, "%d\t%s\t%s\t%+d\t%s\n", lcto.Bloco, tempoDoBlocoOuTraco(ctx, ledgerRepresentativo, lcto.Bloco), lcto.Tipo, lcto.DeltaCentavos, lcto.Referencia)
	}
	tab.Flush()
}

// comandoItinerario é "itinerario <txID>" (seção 10): pedido, pernas,
// motoristas e empresas, cada mudança de situação com bloco, pagamentos.
func comandoItinerario(ctx context.Context, ledgers []*ledger.Ledger, rotulos []string, txID string) {
	tab := novaTabela()
	fmt.Fprintln(tab, "NO\tSITUACAO\tVALOR (centavos)\tPASSAGEIRO\tCOORDENADOR")
	var representativo ledger.Itinerario
	var ledgerRepresentativo *ledger.Ledger
	for i, l := range ledgers {
		it, err := l.ItinerarioDaViagem(ctx, txID)
		if err != nil {
			fmt.Fprintf(tab, "%s\tERRO\t-\t-\t-\t(%v)\n", rotulos[i], err)
			continue
		}
		fmt.Fprintf(tab, "%s\t%s\t%d\t%s\t%s\n", rotulos[i], it.Pedido.Situacao, it.Pedido.ValorCentavos, it.Pedido.Passageiro.Hex(), it.Pedido.Coordenador)
		if ledgerRepresentativo == nil {
			representativo = it
			ledgerRepresentativo = l
		}
	}
	tab.Flush()

	if ledgerRepresentativo == nil {
		log.Fatal("vjauditor: itinerario: nenhum no respondeu")
	}

	fmt.Println("\npernas:")
	tab = novaTabela()
	fmt.Fprintln(tab, "CARONA\tEMPRESA\tMOTORISTA\tVALOR (centavos)\tPARTIDA\tCHEGADA")
	for _, p := range representativo.Pernas {
		fmt.Fprintf(tab, "%s\t%s\t%s\t%d\t%s\t%s\n", p.CaronaID, p.Empresa, p.Motorista.Hex(), p.ValorCentavos, p.Partida, p.Chegada)
	}
	tab.Flush()

	fmt.Println("\nlinha do tempo:")
	tab = novaTabela()
	fmt.Fprintln(tab, "BLOCO\tTEMPO\tEVENTO\tDETALHE")
	for _, ev := range representativo.Eventos {
		fmt.Fprintf(tab, "%d\t%s\t%s\t%s\n", ev.Bloco, tempoDoBlocoOuTraco(ctx, ledgerRepresentativo, ev.Bloco), ev.Tipo, ev.Detalhe)
	}
	tab.Flush()
}

// tempoDoBlocoOuTraco busca o tempo do bloco só para exibição (seção 10:
// "cada mudança de situação com bloco e tempo"); uma falha de rede nessa
// chamada auxiliar não derruba o comando, só aparece como "-".
func tempoDoBlocoOuTraco(ctx context.Context, l *ledger.Ledger, bloco uint64) string {
	tempo, err := l.TempoDoBloco(ctx, bloco)
	if err != nil {
		return "-"
	}
	return tempo.Format("2006-01-02 15:04:05")
}

// comandoUsuario é "usuario <endereco>" (seção 10): empresa atual,
// migrações, reputação e todos os registros, com a viagem de cada um.
func comandoUsuario(ctx context.Context, ledgers []*ledger.Ledger, rotulos []string, endereco common.Address) {
	tab := novaTabela()
	fmt.Fprintln(tab, "NO\tEMPRESA\tREGISTRADO\tNOTA MEDIA\tAVALIACOES\tAUSENCIAS\tCANCEL. TARDIOS\tDENUNCIAS")
	var representativo ledger.UsuarioAuditado
	var ledgerRepresentativo *ledger.Ledger
	for i, l := range ledgers {
		ua, err := l.AuditarUsuario(ctx, endereco)
		if err != nil {
			fmt.Fprintf(tab, "%s\tERRO\t-\t-\t-\t-\t-\t-\t(%v)\n", rotulos[i], err)
			continue
		}
		notaMedia := "-"
		if ua.Reputacao.Avaliacoes > 0 {
			notaMedia = fmt.Sprintf("%.2f", float64(ua.Reputacao.SomaNotas)/float64(ua.Reputacao.Avaliacoes))
		}
		fmt.Fprintf(tab, "%s\t%s\t%v\t%s\t%d\t%d\t%d\t%d\n", rotulos[i], ua.Info.Empresa, ua.Info.Registrado,
			notaMedia, ua.Reputacao.Avaliacoes, ua.Reputacao.Ausencias, ua.Reputacao.CancelamentosTardios, ua.Reputacao.Denuncias)
		if ledgerRepresentativo == nil {
			representativo = ua
			ledgerRepresentativo = l
		}
	}
	tab.Flush()

	if ledgerRepresentativo == nil {
		log.Fatal("vjauditor: usuario: nenhum no respondeu")
	}

	fmt.Println("\nregistros:")
	tab = novaTabela()
	fmt.Fprintln(tab, "BLOCO\tTEMPO\tTIPO\tTXID\tDETALHE")
	for _, r := range representativo.Registros {
		fmt.Fprintf(tab, "%d\t%s\t%s\t%s\t%s\n", r.Bloco, tempoDoBlocoOuTraco(ctx, ledgerRepresentativo, r.Bloco), r.Tipo, r.TxID, r.Detalhe)
	}
	tab.Flush()
}

// comandoInvariantes é "invariantes" (seção 10): reaproveita as funções de
// I-P3-1 e I-P3-3 em internal/ledger, uma por nó.
func comandoInvariantes(ctx context.Context, ledgers []*ledger.Ledger, rotulos []string) {
	tab := novaTabela()
	fmt.Fprintln(tab, "NO\tI-P3-1\tI-P3-3\tDETALHE I-P3-1\tDETALHE I-P3-3")
	falhou := false
	for i, l := range ledgers {
		rel, err := l.ConferirInvariantes(ctx)
		if err != nil {
			fmt.Fprintf(tab, "%s\tERRO\tERRO\t(%v)\t-\n", rotulos[i], err)
			falhou = true
			continue
		}
		fmt.Fprintf(tab, "%s\t%s\t%s\t%s\t%s\n", rotulos[i], okOuFalhou(rel.IP31OK), okOuFalhou(rel.IP33OK), rel.IP31Detalhe, rel.IP33Detalhe)
		if !rel.IP31OK || !rel.IP33OK {
			falhou = true
		}
	}
	tab.Flush()
	if falhou {
		os.Exit(1)
	}
}

func okOuFalhou(ok bool) string {
	if ok {
		return "OK"
	}
	return "FALHOU"
}

// comandoConcluir é "concluir <txID>" (seção 10): a única escrita, com a
// chave do próprio auditor (D51 deixa qualquer conta chamar).
func comandoConcluir(ctx context.Context, l *ledger.Ledger, txID string) {
	recibo, err := l.Concluir(ctx, txID)
	if err != nil {
		log.Fatalf("vjauditor: concluir %s: %v", txID, err)
	}
	fmt.Printf("concluido: txID=%s bloco=%s hash=%s\n", txID, recibo.BlockNumber, recibo.TxHash.Hex())
}
