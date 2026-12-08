// Comando vjimplantar implanta o contrato Consorcio na rede do ledger, de
// forma idempotente: a conta implantadora é fixa, a primeira transação dela
// tem nonce 0, e por isso o endereço do contrato é determinístico
// (crypto.CreateAddress), sem precisar de um registro externo do endereço
// (seção 13.2 do PROJETO_P3.md). Se já houver código nesse endereço, não
// implanta de novo; só imprime o endereço.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"

	"vaijunto/internal/ledger/contrato"
)

func main() {
	urls := flag.String("ledger", "", "nós do ledger, em ordem de preferência, separados por vírgula (ex.: http://localhost:18545,http://localhost:18548)")
	dirContas := flag.String("contas", "rede/contas", "diretório com as chaves e endereços das contas (seção 13.1)")
	listaEmpresas := flag.String("empresas", "vaijunto,rotacapixaba,rotafluminense", "empresas do consórcio, na ordem dos operadores (D47)")
	antecedenciaCancelamento := flag.Duration("antecedencia-cancelamento", time.Hour, "D52: antecedência mínima para o passageiro cancelar com devolução")
	janelaTardia := flag.Duration("janela-tardia", 24*time.Hour, "D52: janela antes da partida que marca um cancelamento como tardio")
	prazo := flag.Duration("prazo", 10*time.Second, "prazo para falar com o ledger e esperar o recibo")
	flag.Parse()

	if *urls == "" {
		log.Fatal("vjimplantar: --ledger é obrigatória")
	}
	empresas := strings.Split(*listaEmpresas, ",")

	ctx, cancel := context.WithTimeout(context.Background(), *prazo)
	defer cancel()

	implantador, err := crypto.LoadECDSA(filepath.Join(*dirContas, "implantador", "key"))
	if err != nil {
		log.Fatalf("vjimplantar: chave do implantador: %v", err)
	}
	enderecoImplantador := crypto.PubkeyToAddress(implantador.PublicKey)

	operadores := make([]common.Address, len(empresas))
	for i, empresa := range empresas {
		endereco, err := lerEndereco(filepath.Join(*dirContas, empresa, "endereco"))
		if err != nil {
			log.Fatalf("vjimplantar: endereço do operador de %s: %v", empresa, err)
		}
		operadores[i] = endereco
	}

	cliente, err := discarPrimeiroQueResponder(ctx, strings.Split(*urls, ","))
	if err != nil {
		log.Fatalf("vjimplantar: nenhum nó do ledger respondeu: %v", err)
	}
	defer cliente.Close()

	chainID, err := cliente.ChainID(ctx)
	if err != nil {
		log.Fatalf("vjimplantar: chainID: %v", err)
	}

	// Seção 13.2: nonce 0 do implantador ⇒ endereço determinístico. Se já há
	// código lá, a implantação é a mesma de uma execução anterior.
	enderecoContrato := crypto.CreateAddress(enderecoImplantador, 0)
	codigo, err := cliente.CodeAt(ctx, enderecoContrato, nil)
	if err != nil {
		log.Fatalf("vjimplantar: CodeAt(%s): %v", enderecoContrato, err)
	}
	if len(codigo) > 0 {
		fmt.Println(enderecoContrato.Hex())
		return
	}

	opts, err := bind.NewKeyedTransactorWithChainID(implantador, chainID)
	if err != nil {
		log.Fatalf("vjimplantar: transactor: %v", err)
	}
	opts.Context = ctx
	opts.GasPrice = big.NewInt(0) // D43: gás gratuito na rede do consórcio

	endereco, tx, _, err := contrato.DeployConsorcio(
		opts, cliente, empresas, operadores,
		big.NewInt(int64(antecedenciaCancelamento.Seconds())),
		big.NewInt(int64(janelaTardia.Seconds())),
	)
	if err != nil {
		log.Fatalf("vjimplantar: implantação: %v", err)
	}
	if endereco != enderecoContrato {
		log.Fatalf("vjimplantar: endereço implantado (%s) diferente do previsto (%s)", endereco, enderecoContrato)
	}

	recibo, err := bind.WaitMined(ctx, cliente, tx)
	if err != nil {
		log.Fatalf("vjimplantar: esperar o recibo: %v", err)
	}
	if recibo.Status == 0 {
		log.Fatalf("vjimplantar: implantação revertida no bloco %s", recibo.BlockNumber)
	}

	fmt.Println(endereco.Hex())
}

func lerEndereco(caminho string) (common.Address, error) {
	bruto, err := os.ReadFile(caminho)
	if err != nil {
		return common.Address{}, err
	}
	texto := strings.TrimSpace(string(bruto))
	if !common.IsHexAddress(texto) {
		return common.Address{}, fmt.Errorf("%q não é um endereço válido", texto)
	}
	return common.HexToAddress(texto), nil
}

// discarPrimeiroQueResponder tenta cada url em ordem (D44, seção 9.2) e
// devolve o primeiro cliente que responde ao chainID.
func discarPrimeiroQueResponder(ctx context.Context, urls []string) (*ethclient.Client, error) {
	var ultimoErr error
	for _, u := range urls {
		cli, err := ethclient.DialContext(ctx, u)
		if err != nil {
			ultimoErr = err
			continue
		}
		if _, err := cli.ChainID(ctx); err != nil {
			cli.Close()
			ultimoErr = err
			continue
		}
		return cli, nil
	}
	return nil, ultimoErr
}
