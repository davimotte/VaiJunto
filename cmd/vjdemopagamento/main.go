// Comando vjdemopagamento é o TN-5 (seção 12.4 do PROJETO_P3.md): o fluxo de
// pagamento completo da seção 6.7 contra nós reais do ledger, sem depender
// do CLI interativo (passageiro e motorista são chaves geradas na hora, como
// em internal/ledger/fumaca_test.go). Fala direto com internal/ledger, com as
// três contas operadoras de rede/contas: registra o passageiro e um
// motorista por empresa, emite créditos, bloqueia, vincula um itinerário de
// três pernas (uma por empresa) e conclui depois da chegada.
package main

import (
	"context"
	"crypto/rand"
	"flag"
	"fmt"
	"log"
	"math/big"
	"path/filepath"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"vaijunto/internal/carteira"
	"vaijunto/internal/ledger"
)

const (
	empresaVaijunto       = "vaijunto"
	empresaRotacapixaba   = "rotacapixaba"
	empresaRotafluminense = "rotafluminense"
)

func main() {
	nos := flag.String("ledger", "", "nós do ledger, em ordem de preferência, separados por vírgula")
	enderecoContrato := flag.String("contrato", "", "endereço do contrato Consorcio")
	dirContas := flag.String("contas", "rede/contas", "diretório com as chaves das contas operadoras (seção 13.1)")
	prazo := flag.Duration("prazo", 20*time.Second, "prazo para falar com o ledger e esperar cada recibo")
	valorCentavos := flag.Int("valor", 9000, "valor total da reserva, em centavos, dividido em 3 pernas iguais")
	flag.Parse()

	if *nos == "" || *enderecoContrato == "" {
		log.Fatal("vjdemopagamento: --ledger e --contrato são obrigatórias")
	}
	if !common.IsHexAddress(*enderecoContrato) {
		log.Fatalf("vjdemopagamento: --contrato %q não é um endereço válido", *enderecoContrato)
	}
	contrato := common.HexToAddress(*enderecoContrato)
	urls := strings.Split(*nos, ",")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	empresas := []string{empresaVaijunto, empresaRotacapixaba, empresaRotafluminense}
	ledgers := make(map[string]*ledger.Ledger, len(empresas))
	for _, empresa := range empresas {
		chave, err := crypto.LoadECDSA(filepath.Join(*dirContas, empresa, "key"))
		if err != nil {
			log.Fatalf("vjdemopagamento: chave de %s: %v", empresa, err)
		}
		l, err := ledger.Novo(ctx, urls, contrato, chave, *prazo)
		if err != nil {
			log.Fatalf("vjdemopagamento: ledger de %s: %v", empresa, err)
		}
		ledgers[empresa] = l
	}
	vaijunto := ledgers[empresaVaijunto]

	chavePassageiro, err := crypto.GenerateKey()
	if err != nil {
		log.Fatalf("vjdemopagamento: GenerateKey passageiro: %v", err)
	}
	passageiro := crypto.PubkeyToAddress(chavePassageiro.PublicKey)
	fmt.Printf("passageiro novo: %s\n", passageiro.Hex())

	hashIdentidade := crypto.Keccak256Hash(fmt.Appendf(nil, "demo-pagamento-%d", time.Now().UnixNano()))
	if _, err := vaijunto.Registrar(ctx, passageiro, hashIdentidade); err != nil {
		log.Fatalf("vjdemopagamento: Registrar passageiro: %v", err)
	}
	fmt.Println("passageiro registrado em vaijunto")

	motoristas := make(map[string]common.Address, len(empresas))
	for i, empresa := range empresas {
		chave, err := crypto.GenerateKey()
		if err != nil {
			log.Fatalf("vjdemopagamento: GenerateKey motorista %s: %v", empresa, err)
		}
		motorista := crypto.PubkeyToAddress(chave.PublicKey)
		hash := crypto.Keccak256Hash(fmt.Appendf(nil, "demo-pagamento-motorista-%d-%d", i, time.Now().UnixNano()))
		if _, err := ledgers[empresa].Registrar(ctx, motorista, hash); err != nil {
			log.Fatalf("vjdemopagamento: Registrar motorista de %s: %v", empresa, err)
		}
		motoristas[empresa] = motorista
		fmt.Printf("motorista de %s registrado: %s\n", empresa, motorista.Hex())
	}

	if _, err := vaijunto.Emitir(ctx, passageiro, *valorCentavos); err != nil {
		log.Fatalf("vjdemopagamento: Emitir: %v", err)
	}
	fmt.Printf("emitidos %d centavos para o passageiro\n", *valorCentavos)

	var pedidoID [32]byte
	if _, err := rand.Read(pedidoID[:]); err != nil {
		log.Fatalf("vjdemopagamento: pedidoID aleatorio: %v", err)
	}

	digestBloquear, err := carteira.DigestBloquear(vaijunto.ChainID(), contrato, pedidoID, big.NewInt(int64(*valorCentavos)), empresaVaijunto)
	if err != nil {
		log.Fatalf("vjdemopagamento: DigestBloquear: %v", err)
	}
	assinaturaBloquear, err := carteira.Assinar(chavePassageiro, digestBloquear)
	if err != nil {
		log.Fatalf("vjdemopagamento: assinar bloquear: %v", err)
	}
	if _, err := vaijunto.Bloquear(ctx, pedidoID, passageiro, *valorCentavos, empresaVaijunto, assinaturaBloquear); err != nil {
		log.Fatalf("vjdemopagamento: Bloquear: %v", err)
	}
	fmt.Println("valor bloqueado")

	// D52: só o tempo do bloco decide; a margem dá tempo da transação de
	// vincular ser minerada antes de chegar à partida da 1ª perna.
	agora := time.Now()
	partida := agora.Add(10 * time.Second)
	chegada := agora.Add(16 * time.Second)
	valorPorPerna := *valorCentavos / len(empresas)
	pernas := make([]ledger.Perna, len(empresas))
	for i, empresa := range empresas {
		pernas[i] = ledger.Perna{
			CaronaID:      fmt.Sprintf("%s-demo-pagamento-%d", empresa, time.Now().UnixNano()),
			Empresa:       empresa,
			Motorista:     motoristas[empresa],
			ValorCentavos: valorPorPerna,
			Partida:       partida.Add(time.Duration(i) * 2 * time.Second),
			Chegada:       chegada.Add(time.Duration(i) * 2 * time.Second),
		}
	}
	// O valor da última perna absorve o resto da divisão inteira, para que a
	// soma das pernas bata exatamente com o valor bloqueado (TC-5).
	pernas[len(pernas)-1].ValorCentavos += *valorCentavos - valorPorPerna*len(empresas)

	txID := fmt.Sprintf("vaijunto-demo-pagamento-%d", time.Now().UnixNano())
	if _, err := vaijunto.Vincular(ctx, pedidoID, txID, pernas); err != nil {
		log.Fatalf("vjdemopagamento: Vincular: %v", err)
	}
	fmt.Printf("vinculado a txID=%s, com %d pernas\n", txID, len(pernas))

	chegadaDaUltimaPerna := pernas[len(pernas)-1].Chegada
	espera := time.Until(chegadaDaUltimaPerna) + time.Second
	if espera > 0 {
		fmt.Printf("esperando %s até a chegada da última perna...\n", espera.Round(time.Second))
		time.Sleep(espera)
	}

	if _, err := vaijunto.Concluir(ctx, txID); err != nil {
		log.Fatalf("vjdemopagamento: Concluir: %v", err)
	}
	fmt.Println("concluido: motoristas pagos")

	for empresa, motorista := range motoristas {
		saldo, err := vaijunto.Saldo(ctx, motorista)
		if err != nil {
			log.Fatalf("vjdemopagamento: Saldo do motorista de %s: %v", empresa, err)
		}
		fmt.Printf("saldo do motorista de %s: %d centavos\n", empresa, saldo)
	}

	fmt.Printf("OK: txID=%s pedidoID=%x\n", txID, pedidoID)
}
