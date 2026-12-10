// Package ledger é o único pacote que fala com o nó Besu (regra 12 do
// CLAUDE.md). Expõe um cliente com failover entre nós, um envio protegido só
// na obtenção do nonce (regra 2), e a tradução das reversões do contrato em
// sentinelas Go, por uma tabela única.
package ledger

import (
	"errors"
	"fmt"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/ethclient"
)

// Sentinelas. A tradução para código de protocolo (seção 11.3 do
// PROJETO_P3.md) fica na borda, nunca aqui.
var (
	ErrSaldoInsuficiente      = errors.New("ledger: saldo insuficiente")
	ErrAssinaturaInvalida     = errors.New("ledger: assinatura invalida")
	ErrForaDoPrazo            = errors.New("ledger: fora do prazo de cancelamento")
	ErrRegistroRecusado       = errors.New("ledger: registro recusado")
	ErrIdentidadeJaRegistrada = errors.New("ledger: identidade ja registrada")
	ErrViolacao               = errors.New("ledger: transicao invalida")
	ErrLedgerIndisponivel     = errors.New("ledger: nenhum no respondeu")
)

// tabelaReversoes traduz cada mensagem de `require` do contrato (seção 5.3)
// numa sentinela. O teste TestTabelaReversoesCobreTodoOContrato, neste
// pacote, lê contratos/src/*.sol e confere que nenhuma mensagem fica de fora.
var tabelaReversoes = map[string]error{
	// Assinaturas.sol
	"assinatura: tamanho invalido": ErrAssinaturaInvalida,
	"assinatura: s alto":           ErrAssinaturaInvalida,
	"assinatura: v invalido":       ErrAssinaturaInvalida,
	"assinatura: invalida":         ErrAssinaturaInvalida,

	// Consorcio.sol (construtor)
	"consorcio: listas de tamanhos diferentes": ErrViolacao,
	"consorcio: nenhuma empresa":               ErrViolacao,
	"consorcio: operador invalido":             ErrViolacao,

	// Identidade.sol
	"identidade: nao e operadora":          ErrViolacao,
	"identidade: empresa errada":           ErrViolacao,
	"identidade: usuario ja registrado":    ErrViolacao,
	"identidade: identidade ja registrada": ErrIdentidadeJaRegistrada,
	"identidade: usuario nao registrado":   ErrViolacao,
	"identidade: assinatura invalida":      ErrAssinaturaInvalida,

	// Moeda.sol
	"moeda: usuario nao registrado":   ErrViolacao,
	"moeda: usuario de outra empresa": ErrViolacao,
	"moeda: assinatura invalida":      ErrAssinaturaInvalida,
	"moeda: saldo insuficiente":       ErrSaldoInsuficiente,

	// Viagens.sol
	"viagens: empresa errada":                     ErrViolacao,
	"viagens: pedido vetado":                      ErrViolacao,
	"viagens: pedido ja existe":                   ErrViolacao,
	"viagens: assinatura invalida":                ErrAssinaturaInvalida,
	"viagens: saldo insuficiente":                 ErrSaldoInsuficiente,
	"viagens: pedido nao bloqueado":               ErrViolacao,
	"viagens: sem pernas":                         ErrViolacao,
	"viagens: motorista nao registrado":           ErrViolacao,
	"viagens: soma das pernas diferente do valor": ErrViolacao,
	"viagens: transicao invalida":                 ErrViolacao,
	"viagens: pedido nao vinculado":               ErrViolacao,
	"viagens: viagem ainda nao chegou":            ErrViolacao,
	"viagens: prazo de cancelamento expirado":     ErrForaDoPrazo,
	"viagens: carona ja cancelada":                ErrViolacao,
	"viagens: carona nao cancelada":               ErrViolacao,
	"viagens: carona nao pertence a viagem":       ErrViolacao,

	// Reputacao.sol
	"reputacao: assinatura invalida":            ErrAssinaturaInvalida,
	"reputacao: viagem nao concluida":           ErrRegistroRecusado,
	"reputacao: nota invalida":                  ErrRegistroRecusado,
	"reputacao: motorista nao dirigiu a viagem": ErrRegistroRecusado,
	"reputacao: ja avaliado":                    ErrRegistroRecusado,
	"reputacao: ausencia ja registrada":         ErrRegistroRecusado,
	"reputacao: autor e alvo iguais":            ErrRegistroRecusado,
	"reputacao: autor nao participa da viagem":  ErrRegistroRecusado,
	"reputacao: alvo nao participa da viagem":   ErrRegistroRecusado,
	"reputacao: ja denunciado":                  ErrRegistroRecusado,
}

// erroSemantico diz se err já é (ou envolve) uma das sentinelas acima — ou
// seja, é uma resposta do contrato, e não uma falha de rede. Quem envia ou lê
// não deve tentar o próximo nó nesse caso: o motivo não muda de nó para nó.
func erroSemantico(err error) bool {
	for _, sentinela := range []error{
		ErrSaldoInsuficiente, ErrAssinaturaInvalida, ErrForaDoPrazo,
		ErrRegistroRecusado, ErrIdentidadeJaRegistrada, ErrViolacao,
	} {
		if errors.Is(err, sentinela) {
			return true
		}
	}
	return false
}

// decodificarReversao tenta extrair a mensagem de `require` de err — a vinda
// da reversão de uma chamada ou de uma estimativa de gás — e traduzi-la pela
// tabelaReversoes. Se não conseguir decidir, devolve err sem alteração (quem
// chama trata como falha de nó, e tenta o próximo).
func decodificarReversao(err error) error {
	if err == nil {
		return nil
	}
	if dados, ok := ethclient.RevertErrorData(err); ok {
		if mensagem, uerr := abi.UnpackRevert(dados); uerr == nil {
			if sentinela, achou := tabelaReversoes[mensagem]; achou {
				return sentinela
			}
			return fmt.Errorf("ledger: reversao do contrato sem tradutor: %q: %w", mensagem, err)
		}
	}
	if mensagem, achou := extrairMotivoDoErro(err.Error()); achou {
		if sentinela, ok := tabelaReversoes[mensagem]; ok {
			return sentinela
		}
	}
	return err
}

// extrairMotivoDoErro cobre o formato que alguns nós (incluindo o Besu)
// devolvem na própria mensagem de erro JSON-RPC, sem o campo "data" que
// ethclient.RevertErrorData exige: "execution reverted: <motivo>".
func extrairMotivoDoErro(msg string) (string, bool) {
	_, motivo, achou := strings.Cut(msg, "execution reverted: ")
	if !achou {
		return "", false
	}
	return strings.TrimSpace(motivo), true
}
