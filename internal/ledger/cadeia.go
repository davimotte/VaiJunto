package ledger

import (
	"context"
	"fmt"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/ethclient"
)

// NoAltura é o que o comando "cadeia" do vjauditor (D55, seção 10) sabe de um
// nó: direto, sem failover entre urls — a comparação entre nós é o próprio
// objetivo do comando, então cada url é consultada por si.
type NoAltura struct {
	URL     string
	Altura  uint64
	Hash    common.Hash
	HashPai common.Hash
	Erro    error
}

// blocoBruto é só o que "cadeia" precisa do bloco, lido pelo JSON-RPC cru —
// nunca por types.Header.Hash(). O bloco QBFT do Besu leva, na extraData, os
// selos dos validadores num formato que o go-ethereum genérico não entende;
// recomputar o hash localmente a partir do cabeçalho dá um hash diferente do
// hash real do bloco (confirmado nesta fase). O hash tem que vir do próprio
// nó, sempre.
type blocoBruto struct {
	Number     hexutil.Uint64 `json:"number"`
	Hash       common.Hash    `json:"hash"`
	ParentHash common.Hash    `json:"parentHash"`
}

func lerBloco(ctx context.Context, url string, altura *uint64) (blocoBruto, error) {
	cli, err := ethclient.DialContext(ctx, url)
	if err != nil {
		return blocoBruto{}, err
	}
	defer cli.Close()

	tag := "latest"
	if altura != nil {
		tag = hexutil.EncodeUint64(*altura)
	}
	var bloco *blocoBruto
	if err := cli.Client().CallContext(ctx, &bloco, "eth_getBlockByNumber", tag, false); err != nil {
		return blocoBruto{}, err
	}
	if bloco == nil {
		return blocoBruto{}, fmt.Errorf("ledger: no ainda nao alcancou a altura pedida")
	}
	return *bloco, nil
}

// Alturas lê, em cada url de urls, a altura e o hash do último bloco. Um nó
// fora do ar aparece com Erro preenchido, sem interromper os demais.
func Alturas(ctx context.Context, urls []string) []NoAltura {
	resultado := make([]NoAltura, len(urls))
	for i, u := range urls {
		resultado[i] = NoAltura{URL: u}
		bloco, err := lerBloco(ctx, u, nil)
		if err != nil {
			resultado[i].Erro = err
			continue
		}
		resultado[i].Altura = uint64(bloco.Number)
		resultado[i].Hash = bloco.Hash
		resultado[i].HashPai = bloco.ParentHash
	}
	return resultado
}

// HashNaAltura lê, em cada url, o hash do bloco na altura dada. Um nó que
// não respondeu ou ainda não alcançou essa altura simplesmente fica de fora
// do mapa devolvido.
func HashNaAltura(ctx context.Context, urls []string, altura uint64) map[string]common.Hash {
	resultado := make(map[string]common.Hash, len(urls))
	for _, u := range urls {
		bloco, err := lerBloco(ctx, u, &altura)
		if err != nil {
			continue
		}
		resultado[u] = bloco.Hash
	}
	return resultado
}
