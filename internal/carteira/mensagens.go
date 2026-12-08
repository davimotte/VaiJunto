package carteira

import (
	"crypto/ecdsa"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// dominio amarra a assinatura a esta rede e a este contrato (D48); tem que
// ser, byte a byte, a mesma string do contrato (Assinaturas.sol).
const dominio = "VAIJUNTO-P3"

// campo é um valor já anotado com o seu tipo ABI, para a codificação de um
// digest (ver digest, abaixo).
type campo struct {
	tipo  string
	valor any
}

func str(v string) campo          { return campo{"string", v} }
func addr(v common.Address) campo { return campo{"address", v} }
func b32(v [32]byte) campo        { return campo{"bytes32", v} }
func u8(v uint8) campo            { return campo{"uint8", v} }
func u256(v *big.Int) campo       { return campo{"uint256", v} }

// digest reproduz, em Go, o `keccak256(abi.encode("VAIJUNTO-P3", chainid,
// enderecoDoContrato, TIPO, campos...))` da seção 5.5 do PROJETO_P3.md — a
// mesma codificação ABI que `abi.encode` usa no Solidity (regra 11 do
// CLAUDE.md: esta é a única implementação Go). O teste TL-1, em
// internal/ledger, confere que bate com a implementação do contrato.
func digest(chainID *big.Int, contrato common.Address, tipo string, campos ...campo) ([32]byte, error) {
	todos := append([]campo{str(dominio), u256(chainID), addr(contrato), str(tipo)}, campos...)

	args := make(abi.Arguments, 0, len(todos))
	valores := make([]any, 0, len(todos))
	for _, c := range todos {
		t, err := abi.NewType(c.tipo, "", nil)
		if err != nil {
			return [32]byte{}, fmt.Errorf("carteira: tipo abi %q: %w", c.tipo, err)
		}
		args = append(args, abi.Argument{Type: t})
		valores = append(valores, c.valor)
	}

	codificado, err := args.Pack(valores...)
	if err != nil {
		return [32]byte{}, fmt.Errorf("carteira: codificar mensagem %q: %w", tipo, err)
	}
	return crypto.Keccak256Hash(codificado), nil
}

// Cada função abaixo é o digest de um tipo de mensagem da tabela da seção
// 5.5. A ordem dos campos é a da tabela.

func DigestBloquear(chainID *big.Int, contrato common.Address, pedidoID [32]byte, valorCentavos *big.Int, coordenador string) ([32]byte, error) {
	return digest(chainID, contrato, "BLOQUEAR", b32(pedidoID), u256(valorCentavos), str(coordenador))
}

func DigestCancelar(chainID *big.Int, contrato common.Address, txID string) ([32]byte, error) {
	return digest(chainID, contrato, "CANCELAR", str(txID))
}

func DigestCancelarCarona(chainID *big.Int, contrato common.Address, caronaID string) ([32]byte, error) {
	return digest(chainID, contrato, "CANCELAR_CARONA", str(caronaID))
}

func DigestAvaliar(chainID *big.Int, contrato common.Address, txID string, motorista common.Address, nota uint8) ([32]byte, error) {
	return digest(chainID, contrato, "AVALIAR", str(txID), addr(motorista), u8(nota))
}

func DigestAusencia(chainID *big.Int, contrato common.Address, txID string, motorista common.Address) ([32]byte, error) {
	return digest(chainID, contrato, "AUSENCIA", str(txID), addr(motorista))
}

func DigestDenunciar(chainID *big.Int, contrato common.Address, txID string, alvo common.Address, motivo uint8) ([32]byte, error) {
	return digest(chainID, contrato, "DENUNCIAR", str(txID), addr(alvo), u8(motivo))
}

func DigestTransferir(chainID *big.Int, contrato common.Address, para common.Address, valorCentavos, nonce *big.Int) ([32]byte, error) {
	return digest(chainID, contrato, "TRANSFERIR", addr(para), u256(valorCentavos), u256(nonce))
}

func DigestMigrar(chainID *big.Int, contrato common.Address, novaEmpresa string, nonce *big.Int) ([32]byte, error) {
	return digest(chainID, contrato, "MIGRAR", str(novaEmpresa), u256(nonce))
}

// DigestRegistro: só o servidor verifica esta mensagem, como prova de posse
// da chave antes do `registrar` (seção 8.1); o contrato nunca a recebe.
func DigestRegistro(chainID *big.Int, contrato common.Address, empresa, usuario string, endereco common.Address) ([32]byte, error) {
	return digest(chainID, contrato, "REGISTRO", str(empresa), str(usuario), addr(endereco))
}

// Assinar aplica o prefixo do EIP-191 (o mesmo de accounts.TextHash) sobre o
// digest e devolve a assinatura no formato que o contrato aceita: 65 bytes,
// com o byte de recuperação em {27, 28} (D48; `ecrecover` do Solidity exige
// esse formato, mas `crypto.Sign` devolve {0, 1}).
func Assinar(chave *ecdsa.PrivateKey, digest [32]byte) ([]byte, error) {
	hash := accounts.TextHash(digest[:])
	assinatura, err := crypto.Sign(hash, chave)
	if err != nil {
		return nil, fmt.Errorf("carteira: assinar: %w", err)
	}
	assinatura[64] += 27
	return assinatura, nil
}

// Verificar recupera o endereço que produziu assinatura sobre digest, com o
// mesmo prefixo EIP-191 de Assinar. É o que o servidor usa para a prova de
// posse do REGISTRO (seção 8.1); o contrato faz o equivalente com
// `ecrecover` para as demais mensagens.
func Verificar(digest [32]byte, assinatura []byte) (common.Address, error) {
	if len(assinatura) != 65 {
		return common.Address{}, ErrAssinaturaMalformada
	}
	v := assinatura[64]
	if v != 27 && v != 28 {
		return common.Address{}, ErrAssinaturaMalformada
	}

	semRecuperacao := make([]byte, 65)
	copy(semRecuperacao, assinatura)
	semRecuperacao[64] = v - 27

	hash := accounts.TextHash(digest[:])
	publica, err := crypto.SigToPub(hash, semRecuperacao)
	if err != nil {
		return common.Address{}, fmt.Errorf("%w: %v", ErrAssinaturaMalformada, err)
	}
	return crypto.PubkeyToAddress(*publica), nil
}
