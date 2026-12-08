// Comando vjauditor é o auditor independente do consórcio (D55, seção 10 do
// PROJETO_P3.md): um CLI somente leitura (exceto "concluir", a única escrita,
// que qualquer conta pode chamar por D51) que fala só com os nós do ledger,
// por --nos, e não conhece nenhum servidor de empresa. Importa só
// internal/ledger e internal/ledger/contrato.
package main

import (
	"context"
	"crypto/ecdsa"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"vaijunto/internal/ledger"
)

func main() {
	nos := flag.String("nos", "", "nós do ledger, separados por vírgula (ex.: http://localhost:18545,http://localhost:18548)")
	enderecoContrato := flag.String("contrato", "", "endereço do contrato Consorcio")
	caminhoChave := flag.String("chave", "rede/contas/auditor/key", "chave da conta do auditor, só usada por \"concluir\" (D51)")
	prazo := flag.Duration("prazo", 10*time.Second, "prazo para falar com o ledger")
	comparar := flag.Bool("comparar", false, "faz cada consulta em todos os --nos e mostra se as respostas coincidem")
	flag.Parse()

	if *nos == "" {
		log.Fatal("vjauditor: --nos é obrigatória")
	}
	urls := strings.Split(*nos, ",")

	args := flag.Args()
	if len(args) == 0 {
		log.Fatal("vjauditor: uso: vjauditor --nos=... --contrato=... <cadeia|saldo <endereco>|itinerario <txID>|usuario <endereco>|invariantes|concluir <txID>>")
	}
	comando, resto := args[0], args[1:]

	ctx, cancel := context.WithTimeout(context.Background(), *prazo*time.Duration(len(urls)+1))
	defer cancel()

	// "cadeia" não precisa do contrato: é só consenso entre nós.
	if comando == "cadeia" {
		comandoCadeia(ctx, urls)
		return
	}

	if *enderecoContrato == "" || !common.IsHexAddress(*enderecoContrato) {
		log.Fatal("vjauditor: --contrato é obrigatória e precisa ser um endereço válido")
	}
	contrato := common.HexToAddress(*enderecoContrato)

	chave, err := crypto.LoadECDSA(*caminhoChave)
	if err != nil {
		log.Fatalf("vjauditor: chave do auditor (%s): %v", *caminhoChave, err)
	}

	ledgers, rotulos, err := montarLedgers(ctx, urls, contrato, chave, *prazo, *comparar)
	if err != nil {
		log.Fatalf("vjauditor: %v", err)
	}

	switch comando {
	case "saldo":
		exigirArgs(resto, 1, "saldo <endereco>")
		comandoSaldo(ctx, ledgers, rotulos, common.HexToAddress(resto[0]))
	case "itinerario":
		exigirArgs(resto, 1, "itinerario <txID>")
		comandoItinerario(ctx, ledgers, rotulos, resto[0])
	case "usuario":
		exigirArgs(resto, 1, "usuario <endereco>")
		comandoUsuario(ctx, ledgers, rotulos, common.HexToAddress(resto[0]))
	case "invariantes":
		comandoInvariantes(ctx, ledgers, rotulos)
	case "concluir":
		exigirArgs(resto, 1, "concluir <txID>")
		comandoConcluir(ctx, ledgers[0], resto[0])
	default:
		log.Fatalf("vjauditor: comando desconhecido %q", comando)
	}
}

func exigirArgs(args []string, n int, uso string) {
	if len(args) != n {
		log.Fatalf("vjauditor: uso: vjauditor ... %s", uso)
	}
}

// montarLedgers devolve, sem --comparar, um só *ledger.Ledger com failover
// sobre todos os urls (na ordem dada); com --comparar, um *ledger.Ledger por
// url, sem failover, para que cada consulta vá a um nó específico.
func montarLedgers(ctx context.Context, urls []string, contrato common.Address, chave *ecdsa.PrivateKey, prazo time.Duration, comparar bool) ([]*ledger.Ledger, []string, error) {
	if !comparar {
		l, err := ledger.Novo(ctx, urls, contrato, chave, prazo)
		if err != nil {
			return nil, nil, err
		}
		return []*ledger.Ledger{l}, []string{strings.Join(urls, ",")}, nil
	}

	ledgers := make([]*ledger.Ledger, len(urls))
	for i, u := range urls {
		l, err := ledger.Novo(ctx, []string{u}, contrato, chave, prazo)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", u, err)
		}
		ledgers[i] = l
	}
	return ledgers, urls, nil
}

func novaTabela() *tabwriter.Writer {
	return tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
}
