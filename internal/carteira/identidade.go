package carteira

import (
	"crypto/rand"
	"fmt"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
)

// salIdentidade é a constante do consórcio citada na seção 8.1 do
// PROJETO_P3.md (D53): dificulta descobrir o CPF a partir do hash por tabela
// pronta. Fixa no código, e não configurável, porque trocá-la invalidaria
// todo registro já feito — é da mesma natureza do endereço do contrato.
const salIdentidade = "VAIJUNTO-P3-SAL-IDENTIDADE"

// HashIdentidade calcula hash(CPF ‖ SAL_IDENTIDADE) (D53), a única
// implementação deste hash: quem registra uma carteira (seção 8.1) chama
// esta função com o CPF guardado em usuarios.json, nunca recalcula o
// keccak256 por conta própria.
func HashIdentidade(cpf string) [32]byte {
	return crypto.Keccak256Hash([]byte(cpf + salIdentidade))
}

// GerarPedidoID sorteia os 32 bytes aleatórios do pedido_id (seção 5.5 do
// PROJETO_P3.md): o cliente o gera antes de conhecer o txID, que só nasce no
// coordenador (D36). Devolve o valor bruto, para assinar BLOQUEAR, e o texto
// hex ("0x" + 64 algarismos) que atravessa o protocolo e o WAL.
func GerarPedidoID() ([32]byte, string, error) {
	var id [32]byte
	if _, err := rand.Read(id[:]); err != nil {
		return [32]byte{}, "", fmt.Errorf("carteira: gerar pedido_id: %w", err)
	}
	return id, common.Hash(id).Hex(), nil
}

// CodificarAssinatura e DecodificarAssinatura atravessam o protocolo TCP como
// texto hex ("0x" + 130 algarismos, os 65 bytes de Assinar) — único formato
// usado pelos dois CLIs e pelo servidor, para que nenhum dos dois lados
// precise inventar a própria codificação.
func CodificarAssinatura(assinatura []byte) string {
	return hexutil.Encode(assinatura)
}

func DecodificarAssinatura(texto string) ([]byte, error) {
	b, err := hexutil.Decode(texto)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrAssinaturaMalformada, err)
	}
	if len(b) != 65 {
		return nil, ErrAssinaturaMalformada
	}
	return b, nil
}

// DecodificarEndereco valida e converte um endereço hex vindo do protocolo.
// common.HexToAddress nunca falha por si só — ela aceita qualquer string e
// preenche com zeros à esquerda —, e é exatamente por isso que a validação
// com IsHexAddress vem antes: sem ela, um endereço malformado seria aceito
// como um endereço válido, só que diferente do que o cliente quis dizer.
func DecodificarEndereco(texto string) (common.Address, error) {
	if !common.IsHexAddress(texto) {
		return common.Address{}, ErrAssinaturaMalformada
	}
	return common.HexToAddress(texto), nil
}
