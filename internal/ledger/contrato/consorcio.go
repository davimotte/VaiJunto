// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package contrato

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"time"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
	_ = time.Tick
	_ = context.Background
)

// ReputacaoReputacaoDe is an auto generated low-level Go binding around an user-defined struct.
type ReputacaoReputacaoDe struct {
	SomaNotas            *big.Int
	Avaliacoes           *big.Int
	Ausencias            *big.Int
	CancelamentosTardios *big.Int
	Denuncias            *big.Int
}

// ViagensPerna is an auto generated low-level Go binding around an user-defined struct.
type ViagensPerna struct {
	CaronaID  string
	Empresa   string
	Motorista common.Address
	Valor     *big.Int
	Partida   uint64
	Chegada   uint64
}

// ConsorcioMetaData contains all meta data concerning the Consorcio contract.
var ConsorcioMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"empresas\",\"type\":\"string[]\",\"internalType\":\"string[]\"},{\"name\":\"operadores\",\"type\":\"address[]\",\"internalType\":\"address[]\"},{\"name\":\"antecedenciaCancelamento_\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"janelaTardia_\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"antecedenciaCancelamento\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"avaliar\",\"inputs\":[{\"name\":\"txID\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"motorista\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"nota\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"assinatura\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"bloquear\",\"inputs\":[{\"name\":\"pedidoID\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"passageiro\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"valor\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"coordenador\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"assinatura\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"cancelamentosTardiosDe\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"cancelar\",\"inputs\":[{\"name\":\"txID\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"assinatura\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"cancelarCarona\",\"inputs\":[{\"name\":\"caronaID\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"motorista\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"assinatura\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"cancelarPorCarona\",\"inputs\":[{\"name\":\"txID\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"caronaID\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"caronaCanceladaEm\",\"inputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"concluir\",\"inputs\":[{\"name\":\"txID\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"contaDaIdentidade\",\"inputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"denunciar\",\"inputs\":[{\"name\":\"txID\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"autor\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"alvo\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"motivo\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"assinatura\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"digestAusencia\",\"inputs\":[{\"name\":\"txID\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"motorista\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"digestAvaliar\",\"inputs\":[{\"name\":\"txID\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"motorista\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"nota\",\"type\":\"uint8\",\"internalType\":\"uint8\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"digestBloquear\",\"inputs\":[{\"name\":\"pedidoID\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"valor\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"coordenador\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"digestCancelar\",\"inputs\":[{\"name\":\"txID\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"digestCancelarCarona\",\"inputs\":[{\"name\":\"caronaID\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"digestDenunciar\",\"inputs\":[{\"name\":\"txID\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"alvo\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"motivo\",\"type\":\"uint8\",\"internalType\":\"uint8\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"digestMigrar\",\"inputs\":[{\"name\":\"novaEmpresa\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"nonce\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"digestRegistro\",\"inputs\":[{\"name\":\"empresa\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"usuario\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"endereco\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"digestTransferir\",\"inputs\":[{\"name\":\"para\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"valor\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"nonce\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"emitidoPorEmpresa\",\"inputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"emitidoTotal\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"emitir\",\"inputs\":[{\"name\":\"usuario\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"valor\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"empresaDoOperador\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"estornar\",\"inputs\":[{\"name\":\"pedidoID\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"janelaTardia\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"migrar\",\"inputs\":[{\"name\":\"usuario\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"novaEmpresa\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"assinatura\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"nonces\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"pedidoDaViagem\",\"inputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"pedidos\",\"inputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"passageiro\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"coordenador\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"valor\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"situacao\",\"type\":\"uint8\",\"internalType\":\"enumViagens.Situacao\"},{\"name\":\"txID\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"partida\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"chegada\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"pernasDe\",\"inputs\":[{\"name\":\"pedidoID\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"tuple[]\",\"internalType\":\"structViagens.Perna[]\",\"components\":[{\"name\":\"caronaID\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"empresa\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"motorista\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"valor\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"partida\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"chegada\",\"type\":\"uint64\",\"internalType\":\"uint64\"}]}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"registrar\",\"inputs\":[{\"name\":\"usuario\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"hashIdentidade\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"registrarAusencia\",\"inputs\":[{\"name\":\"txID\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"motorista\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"assinatura\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"reputacaoDe\",\"inputs\":[{\"name\":\"usuario\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"tuple\",\"internalType\":\"structReputacao.ReputacaoDe\",\"components\":[{\"name\":\"somaNotas\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"avaliacoes\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"ausencias\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"cancelamentosTardios\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"denuncias\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"saldo\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"situacaoDaViagem\",\"inputs\":[{\"name\":\"txID\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint8\",\"internalType\":\"enumViagens.Situacao\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"transferir\",\"inputs\":[{\"name\":\"de\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"para\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"valor\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"assinatura\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"usuarios\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"hashIdentidade\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"empresa\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"registrado\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"vincular\",\"inputs\":[{\"name\":\"pedidoID\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"txID\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"pernasDoPedido\",\"type\":\"tuple[]\",\"internalType\":\"structViagens.Perna[]\",\"components\":[{\"name\":\"caronaID\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"empresa\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"motorista\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"valor\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"partida\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"chegada\",\"type\":\"uint64\",\"internalType\":\"uint64\"}]}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"AusenciaRegistrada\",\"inputs\":[{\"name\":\"txIDHash\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"txID\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"},{\"name\":\"motorista\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Avaliado\",\"inputs\":[{\"name\":\"txIDHash\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"txID\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"},{\"name\":\"passageiro\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"motorista\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"nota\",\"type\":\"uint8\",\"indexed\":false,\"internalType\":\"uint8\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Bloqueado\",\"inputs\":[{\"name\":\"pedidoID\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"passageiro\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"valor\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"CancelamentoTardio\",\"inputs\":[{\"name\":\"quem\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"txIDHash\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"motivo\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"CaronaCancelada\",\"inputs\":[{\"name\":\"caronaIDHash\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"caronaID\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"},{\"name\":\"motorista\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"quando\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Concluido\",\"inputs\":[{\"name\":\"txIDHash\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"txID\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Denunciado\",\"inputs\":[{\"name\":\"txIDHash\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"txID\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"},{\"name\":\"autor\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"alvo\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"motivo\",\"type\":\"uint8\",\"indexed\":false,\"internalType\":\"uint8\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Emitido\",\"inputs\":[{\"name\":\"usuario\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"empresa\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"},{\"name\":\"valor\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Estornado\",\"inputs\":[{\"name\":\"pedidoID\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"passageiro\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"valor\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Pago\",\"inputs\":[{\"name\":\"txIDHash\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"txID\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"},{\"name\":\"motorista\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"empresa\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"},{\"name\":\"valor\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Transferido\",\"inputs\":[{\"name\":\"de\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"para\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"valor\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"UsuarioMigrado\",\"inputs\":[{\"name\":\"usuario\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"novaEmpresa\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"UsuarioRegistrado\",\"inputs\":[{\"name\":\"usuario\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"empresa\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"},{\"name\":\"hashIdentidade\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Vetado\",\"inputs\":[{\"name\":\"pedidoID\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"ViagemCancelada\",\"inputs\":[{\"name\":\"txIDHash\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"txID\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"},{\"name\":\"motivo\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Vinculado\",\"inputs\":[{\"name\":\"pedidoID\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"txIDHash\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"txID\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"}],\"anonymous\":false}]",
	Bin: "0x60c060405234801561001057600080fd5b506040516157d63803806157d683398101604081905261002f916102d9565b608082905260a081905282518451146100a05760405162461bcd60e51b815260206004820152602860248201527f636f6e736f7263696f3a206c69737461732064652074616d616e686f73206469604482015267666572656e74657360c01b60648201526084015b60405180910390fd5b60008451116100f15760405162461bcd60e51b815260206004820152601a60248201527f636f6e736f7263696f3a206e656e68756d6120656d70726573610000000000006044820152606401610097565b60005b84518110156101e45760006001600160a01b031684828151811061011a5761011a610446565b60200260200101516001600160a01b0316036101785760405162461bcd60e51b815260206004820152601c60248201527f636f6e736f7263696f3a206f70657261646f7220696e76616c69646f000000006044820152606401610097565b84818151811061018a5761018a610446565b60200260200101516000808684815181106101a7576101a7610446565b60200260200101516001600160a01b03166001600160a01b0316815260200190815260200160002090816101db91906104f2565b506001016100f4565b50505050506105b4565b634e487b7160e01b600052604160045260246000fd5b604051601f8201601f191681016001600160401b038111828210171561022c5761022c6101ee565b604052919050565b60006001600160401b0382111561024d5761024d6101ee565b5060051b60200190565b600082601f83011261026857600080fd5b815161027b61027682610234565b610204565b8082825260208201915060208360051b86010192508583111561029d57600080fd5b602085015b838110156102cf5780516001600160a01b03811681146102c157600080fd5b8352602092830192016102a2565b5095945050505050565b600080600080608085870312156102ef57600080fd5b84516001600160401b0381111561030557600080fd5b8501601f8101871361031657600080fd5b805161032461027682610234565b8082825260208201915060208360051b85010192508983111561034657600080fd5b602084015b838110156104025780516001600160401b0381111561036957600080fd5b8501603f81018c1361037a57600080fd5b60208101516001600160401b03811115610396576103966101ee565b6103a9601f8201601f1916602001610204565b8181526040838301018e10156103be57600080fd5b60005b828110156103e157808401604001516020838301810191909152016103c1565b5060006020838301015280865250505060208301925060208101905061034b565b506020890151909750925050506001600160401b0381111561042357600080fd5b61042f87828801610257565b604087015160609097015195989097509350505050565b634e487b7160e01b600052603260045260246000fd5b600181811c9082168061047057607f821691505b60208210810361049057634e487b7160e01b600052602260045260246000fd5b50919050565b601f8211156104ed57828211156104ed57806000526020600020601f840160051c60208510156104c4575060005b90810190601f840160051c0360005b818110156104e9576000838201556001016104d3565b5050505b505050565b81516001600160401b0381111561050b5761050b6101ee565b61051f81610519845461045c565b84610496565b6020601f821160018114610553576000831561053b5750848201515b600019600385901b1c1916600184901b1784556105ad565b600084815260208120601f198516915b828110156105835787850151825560209485019460019092019101610563565b50848210156105a15786840151600019600387901b60f8161c191681555b505060018360011b0184555b5050505050565b60805160a0516151e86105ee600039600081816104880152818161217b015261254a0152600081816104f5015261208901526151e86000f3fe608060405234801561001057600080fd5b506004361061023c5760003560e01c80637ecebe001161013b578063c8615b84116100b8578063e6b750de1161007c578063e6b750de146105e3578063e827872614610603578063ec7258df14610644578063f6b91ea914610657578063f9c25b031461067957600080fd5b8063c8615b841461052a578063caf718051461053d578063d0a8f1aa14610592578063d4f08834146105a5578063e6aa9e90146105d057600080fd5b8063b94fd732116100ff578063b94fd732146104aa578063b9a65b6c146104bd578063bcd944aa146104dd578063be2b5c55146104f0578063c1cf04a01461051757600080fd5b80637ecebe001461040a5780638533ea201461042a5780639d8e23191461044a578063aa68d4711461045d578063b4092bca1461048357600080fd5b8063450ce0d3116101c95780635ae1f8371161018d5780635ae1f837146103915780636723a68f146103a457806368c3b5f1146103c45780636e487bc1146103d757806379f5e3ef146103ea57600080fd5b8063450ce0d31461033c578063478fdcc7146103455780634947b3e5146103585780634c7021031461036b5780635461a4581461037e57600080fd5b806331df0f7a1161021057806331df0f7a146102a257806333141df3146102b557806338463659146102c857806339d9378c146102db578063422fb5251461031c57600080fd5b8062a9cbf3146102415780630ce902a8146102565780632e2755a0146102695780632fd4da481461027c575b600080fd5b61025461024f366004613b65565b61068c565b005b610254610264366004613bd2565b6108db565b610254610277366004613c5a565b610b6d565b61028f61028a366004613da6565b610ebe565b6040519081526020015b60405180910390f35b6102546102b0366004613e05565b610f1d565b6102546102c3366004613b65565b611155565b6102546102d6366004613e6e565b611319565b6103046102e9366004613f1b565b6002602052600090815260409020546001600160a01b031681565b6040516001600160a01b039091168152602001610299565b61028f61032a366004613f34565b60046020526000908152604090205481565b61028f60065481565b61028f610353366004613f58565b61181a565b610254610366366004613f8c565b611873565b610254610379366004614022565b611b31565b61025461038c36600461409c565b611f49565b61025461039f36600461409c565b61226e565b61028f6103b2366004613f34565b600b6020526000908152604090205481565b6102546103d236600461410b565b61265c565b61028f6103e536600461414c565b612934565b61028f6103f8366004613f1b565b60086020526000908152604090205481565b61028f610418366004613f34565b60036020526000908152604090205481565b61043d61043836600461410b565b612991565b60405161029991906141c8565b6102546104583660046141d6565b6129e9565b61047061046b366004613f1b565b612bf6565b604051610299979695949392919061428f565b61028f7f000000000000000000000000000000000000000000000000000000000000000081565b6102546104b8366004613e05565b612d61565b6104d06104cb366004613f1b565b612f20565b6040516102999190614305565b61028f6104eb3660046143d9565b6130fc565b61028f7f000000000000000000000000000000000000000000000000000000000000000081565b61028f61052536600461440e565b61313c565b61028f61053836600461445d565b61317c565b61055061054b366004613f34565b6131bc565b6040516102999190600060a082019050825182526020830151602083015260408301516040830152606083015160608301526080830151608083015292915050565b61028f6105a0366004613da6565b61326f565b61028f6105b3366004613f58565b805160208183018101805160058252928201919093012091525481565b6102546105de366004613f1b565b6132af565b6105f66105f1366004613f34565b613440565b60405161029991906144d8565b61062c610611366004613f1b565b600a602052600090815260409020546001600160401b031681565b6040516001600160401b039091168152602001610299565b61028f6106523660046144eb565b6134da565b61066a610665366004613f34565b613518565b6040516102999392919061453c565b61028f610687366004613f58565b6135c5565b6000610696613601565b6001600160a01b03841660009081526001602052604090206002015490915060ff166107095760405162461bcd60e51b815260206004820152601d60248201527f6d6f6564613a207573756172696f206e616f207265676973747261646f00000060448201526064015b60405180910390fd5b6001600160a01b03831660009081526001602081905260409091200180546107ca919061073590614567565b80601f016020809104026020016040519081016040528092919081815260200182805461076190614567565b80156107ae5780601f10610783576101008083540402835291602001916107ae565b820191906000526020600020905b81548152906001019060200180831161079157829003601f168201915b5050505050828051602091820120825192909101919091201490565b6108165760405162461bcd60e51b815260206004820152601f60248201527f6d6f6564613a207573756172696f206465206f7574726120656d7072657361006044820152606401610700565b6001600160a01b0383166000908152600460205260408120805484929061083e9084906145b7565b925050819055508160058260405161085691906145ca565b9081526020016040518091039020600082825461087391906145b7565b92505081905550816006600082825461088c91906145b7565b92505081905550826001600160a01b03167f37343920d371d89c6848c919c6d012621c0a016286a95213e5247e8391543d8682846040516108ce9291906145e6565b60405180910390a2505050565b6001600160a01b038516600090815260036020526040812054906109008686846130fc565b905060006109448286868080601f0160208091040260200160405190810160405280939291908181526020018383808284376000920191909152506136f392505050565b9050876001600160a01b0316816001600160a01b0316146109a75760405162461bcd60e51b815260206004820152601a60248201527f6d6f6564613a20617373696e617475726120696e76616c6964610000000000006044820152606401610700565b6001600160a01b03881660009081526001602052604090206002015460ff1680156109ed57506001600160a01b03871660009081526001602052604090206002015460ff165b610a395760405162461bcd60e51b815260206004820152601d60248201527f6d6f6564613a207573756172696f206e616f207265676973747261646f0000006044820152606401610700565b6001600160a01b038816600090815260046020526040902054861115610aa15760405162461bcd60e51b815260206004820152601960248201527f6d6f6564613a2073616c646f20696e737566696369656e7465000000000000006044820152606401610700565b610aac8360016145b7565b6001600160a01b038916600090815260036020908152604080832093909355600490529081208054889290610ae2908490614608565b90915550506001600160a01b03871660009081526004602052604081208054889290610b0f9084906145b7565b92505081905550866001600160a01b0316886001600160a01b03167f3f2cb24dbe0b1e81bc6b43eea88561d8d23fac7cacfe5974c187d9902d693f7a88604051610b5b91815260200190565b60405180910390a35050505050505050565b600080610b7a898961391d565b91509150856001600160a01b0316876001600160a01b031603610bdf5760405162461bcd60e51b815260206004820152601e60248201527f72657075746163616f3a206175746f72206520616c766f2069677561697300006044820152606401610700565b6000610c63610c278b8b8080601f0160208091040260200160405190810160405280939291908181526020018383808284376000920191909152508c92508b915061326f9050565b86868080601f0160208091040260200160405190810160405280939291908181526020018383808284376000920191909152506136f392505050565b9050876001600160a01b0316816001600160a01b031614610c965760405162461bcd60e51b81526004016107009061461b565b610ca182848a6139e2565b610cfe5760405162461bcd60e51b815260206004820152602860248201527f72657075746163616f3a206175746f72206e616f207061727469636970612064604482015267612076696167656d60c01b6064820152608401610700565b610d098284896139e2565b610d655760405162461bcd60e51b815260206004820152602760248201527f72657075746163616f3a20616c766f206e616f207061727469636970612064616044820152662076696167656d60c81b6064820152608401610700565b60008a8a604051610d77929190614652565b60408051918290039091206000818152600f60209081528382206001600160a01b03808f168452908252848320908d1683529052919091205490915060ff1615610e035760405162461bcd60e51b815260206004820152601860248201527f72657075746163616f3a206a612064656e756e636961646f00000000000000006044820152606401610700565b6000818152600f602090815260408083206001600160a01b03808e168552908352818420908c1684528252808320805460ff19166001908117909155600c9092528220600301805491929091610e5a9084906145b7565b92505081905550876001600160a01b0316896001600160a01b0316827fd53abe7c40ab441eb62dd4ea6fac47810433740067810fdf95b9220cfb5d9e758e8e8c604051610ea99392919061468b565b60405180910390a45050505050505050505050565b60006040518060400160405280600b81526020016a5641494a554e544f2d503360a81b8152504630868686604051602001610efe969594939291906146b2565b6040516020818303038152906040528051906020012090509392505050565b600080610f2a878761391d565b915091506000610f7188888080601f0160208091040260200160405190810160405280939291908181526020018383808284376000920191909152508a92506134da915050565b90506000610fb58287878080601f0160208091040260200160405190810160405280939291908181526020018383808284376000920191909152506136f392505050565b9050866001600160a01b0316816001600160a01b031614610fe85760405162461bcd60e51b81526004016107009061461b565b610ff28488613a0d565b61100e5760405162461bcd60e51b815260040161070090614734565b60008989604051611020929190614652565b60408051918290039091206000818152600e60209081528382206001600160a01b038d1683529052919091205490915060ff16156110aa5760405162461bcd60e51b815260206004820152602160248201527f72657075746163616f3a20617573656e636961206a61207265676973747261646044820152606160f81b6064820152608401610700565b6000818152600e602090815260408083206001600160a01b03808d168552908352818420805460ff1916600190811790915588549091168452600c90925282206002018054919290916110fe9084906145b7565b92505081905550876001600160a01b0316817f3e8aa21f3eed855d6d60aa437155d830533b2c64c292f346b162b359be4b569d8c8c60405161114192919061477d565b60405180910390a350505050505050505050565b600061115f613601565b6001600160a01b03841660009081526001602052604090206002015490915060ff16156111d85760405162461bcd60e51b815260206004820152602160248201527f6964656e7469646164653a207573756172696f206a61207265676973747261646044820152606f60f81b6064820152608401610700565b6000828152600260205260409020546001600160a01b0316156112495760405162461bcd60e51b8152602060048201526024808201527f6964656e7469646164653a206964656e746964616465206a61207265676973746044820152637261646160e01b6064820152608401610700565b60408051606081018252838152602080820184815260018385018190526001600160a01b0388166000908152928190529390912082518155905191929091908201906112959082614801565b506040918201516002918201805460ff1916911515919091179055600084815260209190915281902080546001600160a01b0319166001600160a01b03861690811790915590518391907f6f7b675e3c1dbd7c261d71b38bdb82cf6e76f9880d24fa25ce5d08c6569865e79061130c9085906144d8565b60405180910390a3505050565b60008581526007602052604090206002600382015460ff16600681111561134257611342614190565b0361134d5750611813565b6001600382015460ff16600681111561136857611368614190565b146113b55760405162461bcd60e51b815260206004820152601d60248201527f76696167656e733a2070656469646f206e616f20626c6f71756561646f0000006044820152606401610700565b6114636113c0613601565b8260010180546113cf90614567565b80601f01602080910402602001604051908101604052809291908181526020018280546113fb90614567565b80156114485780601f1061141d57610100808354040283529160200191611448565b820191906000526020600020905b81548152906001019060200180831161142b57829003601f168201915b50505050508051602091820120825192909101919091201490565b6114a95760405162461bcd60e51b815260206004820152601760248201527676696167656e733a20656d70726573612065727261646160481b6044820152606401610700565b816114ec5760405162461bcd60e51b815260206004820152601360248201527276696167656e733a2073656d207065726e617360681b6044820152606401610700565b6000805b838110156115e3576001600086868481811061150e5761150e6148b9565b905060200281019061152091906148cf565b611531906060810190604001613f34565b6001600160a01b0316815260208101919091526040016000206002015460ff166115a75760405162461bcd60e51b815260206004820152602160248201527f76696167656e733a206d6f746f7269737461206e616f207265676973747261646044820152606f60f81b6064820152608401610700565b8484828181106115b9576115b96148b9565b90506020028101906115cb91906148cf565b6115d99060600135836145b7565b91506001016114f0565b508160020154811461164b5760405162461bcd60e51b815260206004820152602b60248201527f76696167656e733a20736f6d6120646173207065726e6173206469666572656e60448201526a3a32903237903b30b637b960a91b6064820152608401610700565b60038201805460ff19166002179055600482016116698688836148e5565b508383600081811061167d5761167d6148b9565b905060200281019061168f91906148cf565b6116a09060a08101906080016149b3565b60058301805467ffffffffffffffff19166001600160401b039290921691909117905583836116d0600182614608565b8181106116df576116df6148b9565b90506020028101906116f191906148cf565b6117029060c081019060a0016149b3565b6005830180546001600160401b0392909216600160401b0267ffffffffffffffff60401b19909216919091179055600087815260096020526040812061174791613a82565b60005b838110156117b0576000888152600960205260409020858583818110611772576117726148b9565b905060200281019061178491906148cf565b8154600181018355600092835260209092209091600502016117a68282614a30565b505060010161174a565b50600086866040516117c3929190614652565b6040805191829003822060008181526008602052919091208a90559150819089907f919c567a40ffc8f6b209604f0b36e975296179a4c31a34b84f35fd7cfef11df790610b5b908b908b9061477d565b5050505050565b60006040518060400160405280600b81526020016a5641494a554e544f2d503360a81b8152504630846040516020016118569493929190614bb8565b604051602081830303815290604052805190602001209050919050565b600080611880888861391d565b9150915060006118c989898080601f0160208091040260200160405190810160405280939291908181526020018383808284376000920191909152508b92508a9150610ebe9050565b9050600061190d8287878080601f0160208091040260200160405190810160405280939291908181526020018383808284376000920191909152506136f392505050565b83549091506001600160a01b0380831691161461193c5760405162461bcd60e51b81526004016107009061461b565b60018760ff1610158015611954575060058760ff1611155b6119a05760405162461bcd60e51b815260206004820152601860248201527f72657075746163616f3a206e6f746120696e76616c69646100000000000000006044820152606401610700565b6119aa8489613a0d565b6119c65760405162461bcd60e51b815260040161070090614734565b60008a8a6040516119d8929190614652565b60408051918290039091206000818152600d60209081528382206001600160a01b038e1683529052919091205490915060ff1615611a515760405162461bcd60e51b815260206004820152601660248201527572657075746163616f3a206a61206176616c6961646f60501b6044820152606401610700565b6000818152600d602090815260408083206001600160a01b038d1684528252808320805460ff19166001179055600c9091528120805460ff8b169290611a989084906145b7565b90915550506001600160a01b0389166000908152600c602052604081206001908101805491929091611acb9084906145b7565b92505081905550886001600160a01b03168460000160009054906101000a90046001600160a01b03166001600160a01b0316827f4b5dd02750c93de7d46578f6fbaad69c5084ce0dc0a9ec0f2d7a318c1b66084e8e8e8d604051610ea99392919061468b565b611b63611b3c613601565b6001600160a01b03881660009081526001602081905260409091200180546113cf90614567565b611ba95760405162461bcd60e51b815260206004820152601760248201527676696167656e733a20656d70726573612065727261646160481b6044820152606401610700565b60008781526007602052604090206003015460ff166006816006811115611bd257611bd2614190565b03611c185760405162461bcd60e51b815260206004820152601660248201527576696167656e733a2070656469646f2076657461646f60501b6044820152606401610700565b6000816006811115611c2c57611c2c614190565b14611c795760405162461bcd60e51b815260206004820152601960248201527f76696167656e733a2070656469646f206a6120657869737465000000000000006044820152606401610700565b6000611cbc898888888080601f01602080910402602001604051908101604052809392919081815260200183838082843760009201919091525061313c92505050565b90506000611d008286868080601f0160208091040260200160405190810160405280939291908181526020018383808284376000920191909152506136f392505050565b9050886001600160a01b0316816001600160a01b031614611d335760405162461bcd60e51b815260040161070090614c14565b6001600160a01b038916600090815260046020526040902054881115611d9b5760405162461bcd60e51b815260206004820152601b60248201527f76696167656e733a2073616c646f20696e737566696369656e746500000000006044820152606401610700565b6001600160a01b038916600090815260046020526040812080548a9290611dc3908490614608565b925050819055506040518060e001604052808a6001600160a01b0316815260200188888080601f016020809104026020016040519081016040528093929190818152602001838380828437600092019190915250505090825250602081018a905260400160018152604080516020808201835260008083528185019290925282840182905260609093018190528d81526007835220825181546001600160a01b0319166001600160a01b03909116178155908201516001820190611e879082614801565b5060408201516002820155606082015160038201805460ff19166001836006811115611eb557611eb5614190565b021790555060808201516004820190611ece9082614801565b5060a08201516005909101805460c0909301516001600160401b03908116600160401b026001600160801b03199094169216919091179190911790556040516001600160a01b038a16908b907f211218186b566ad2211eb71020bae1a646ec9ec89efca59fc3ef38d4388baf8490611141908c815260200190565b6000600860008686604051611f5f929190614652565b604080519182900390912082526020808301939093529081016000908120548082526007909352209091506002600382015460ff166006811115611fa557611fa5614190565b14611fc25760405162461bcd60e51b815260040161070090614c4b565b600061200387878080601f01602080910402602001604051908101604052809392919081815260200183838082843760009201919091525061181a92505050565b905060006120478287878080601f0160208091040260200160405190810160405280939291908181526020018383808284376000920191909152506136f392505050565b83549091506001600160a01b038083169116146120765760405162461bcd60e51b815260040161070090614c14565b60058301546001600160401b03166120ae7f0000000000000000000000000000000000000000000000000000000000000000426145b7565b111561210c5760405162461bcd60e51b815260206004820152602760248201527f76696167656e733a207072617a6f2064652063616e63656c616d656e746f20656044820152667870697261646f60c81b6064820152608401610700565b6003830180546004919060ff19166001830217905550600283015483546001600160a01b0316600090815260046020526040812080549091906121509084906145b7565b9091555050604051600090612168908a908a90614652565b60405190819003902060058501549091507f0000000000000000000000000000000000000000000000000000000000000000906121af9042906001600160401b0316614608565b10156122295783546001600160a01b03166000908152600b602052604081208054600192906121df9084906145b7565b9091555050835460405182916001600160a01b0316907fcba3a04efaf3c1bbbce1872018205175e331d4dd769a2c440d726719bc62f76e9061222090614c82565b60405180910390a35b807f4f9dc3134cccf334a26643ad74367ad5ee2fda26655d0dd61ca42bb737727cc18a8a60405161225b929190614cac565b60405180910390a2505050505050505050565b6000600860008686604051612284929190614652565b604080519182900390912082526020808301939093529081016000908120548082526007909352209091506004600382015460ff1660068111156122ca576122ca614190565b036122d6575050612656565b6002600382015460ff1660068111156122f1576122f1614190565b1461230e5760405162461bcd60e51b815260040161070090614c4b565b60008484604051612320929190614652565b60408051918290039091206000818152600a602052918220549092506001600160401b0316908190036123955760405162461bcd60e51b815260206004820152601d60248201527f76696167656e733a206361726f6e61206e616f2063616e63656c6164610000006044820152606401610700565b6000848152600960205260408120908080805b845481101561246a57868582815481106123c4576123c46148b9565b90600052602060002090600502016000016040516123e29190614cf2565b6040518091039020036124625760019350848181548110612405576124056148b9565b906000526020600020906005020160020160009054906101000a90046001600160a01b0316925084818154811061243e5761243e6148b9565b60009182526020909120600460059092020101546001600160401b0316915061246a565b6001016123a8565b50826124c65760405162461bcd60e51b815260206004820152602560248201527f76696167656e733a206361726f6e61206e616f2070657274656e636520612076604482015264696167656d60d81b6064820152608401610700565b6003870180546004919060ff19166001830217905550600287015487546001600160a01b03166000908152600460205260408120805490919061250a9084906145b7565b9091555050604051600090612522908e908e90614652565b60405180910390209050856001600160401b0316826001600160401b031611801561257e57507f00000000000000000000000000000000000000000000000000000000000000006125738784614d67565b6001600160401b0316105b15612612576001600160a01b0383166000908152600b602052604081208054600192906125ac9084906145b7565b9250508190555080836001600160a01b03167fcba3a04efaf3c1bbbce1872018205175e331d4dd769a2c440d726719bc62f76e604051612609906020808252600990820152684d4f544f524953544160b81b604082015260600190565b60405180910390a35b807f4f9dc3134cccf334a26643ad74367ad5ee2fda26655d0dd61ca42bb737727cc18e8e604051612644929190614d86565b60405180910390a25050505050505050505b50505050565b6000600860008484604051612672929190614652565b6040805191829003909120825260208083019390935290810160009081205480825260079093522090915060038082015460ff1660068111156126b7576126b7614190565b036126c25750505050565b6002600382015460ff1660068111156126dd576126dd614190565b146126fa5760405162461bcd60e51b815260040161070090614c4b565b6005810154600160401b90046001600160401b031642101561275e5760405162461bcd60e51b815260206004820181905260248201527f76696167656e733a2076696167656d2061696e6461206e616f20636865676f756044820152606401610700565b600082815260096020526040808220905190919061277f9087908790614652565b6040518091039020905060005b82548110156128de578281815481106127a7576127a76148b9565b906000526020600020906005020160030154600460008584815481106127cf576127cf6148b9565b60009182526020808320600260059093020191909101546001600160a01b031683528201929092526040018120805490919061280c9084906145b7565b92505081905550828181548110612825576128256148b9565b906000526020600020906005020160020160009054906101000a90046001600160a01b03166001600160a01b0316827ff298bfc4e3d33f11204d56445148624a394fdc4678bc46167dd42c2ead6d80758989878681548110612889576128896148b9565b90600052602060002090600502016001018887815481106128ac576128ac6148b9565b9060005260206000209060050201600301546040516128ce9493929190614dc3565b60405180910390a360010161278c565b506003838101805460ff19166001830217905550807f3294e87996b2084c133fde5e4103267a346a3c65bb25ad3aa5cb4e0b8d1d5716878760405161292492919061477d565b60405180910390a2505050505050565b60006040518060400160405280600b81526020016a5641494a554e544f2d503360a81b81525046308585604051602001612972959493929190614e6f565b6040516020818303038152906040528051906020012090505b92915050565b6000600760006008600086866040516129ab929190614652565b6040518091039020815260200190815260200160002054815260200190815260200160002060030160009054906101000a900460ff16905092915050565b6129f1613601565b506001600160a01b03851660009081526001602052604090206002015460ff16612a685760405162461bcd60e51b815260206004820152602260248201527f6964656e7469646164653a207573756172696f206e616f207265676973747261604482015261646f60f01b6064820152608401610700565b6001600160a01b0385166000908152600360209081526040808320548151601f88018490048402810184019092528682529291612ac291908890889081908401838280828437600092019190915250869250612934915050565b90506000612b068286868080601f0160208091040260200160405190810160405280939291908181526020018383808284376000920191909152506136f392505050565b9050876001600160a01b0316816001600160a01b031614612b695760405162461bcd60e51b815260206004820152601f60248201527f6964656e7469646164653a20617373696e617475726120696e76616c696461006044820152606401610700565b612b748360016145b7565b6001600160a01b03891660009081526003602090815260408083209390935560019081905291902001612ba88789836148e5565b50876001600160a01b03167fefe97c16ef40aa1c1574ac32d4192c6f99ff2b4f4cf9f6903ff60f4cb67a6bee8888604051612be492919061477d565b60405180910390a25050505050505050565b600760205260009081526040902080546001820180546001600160a01b039092169291612c2290614567565b80601f0160208091040260200160405190810160405280929190818152602001828054612c4e90614567565b8015612c9b5780601f10612c7057610100808354040283529160200191612c9b565b820191906000526020600020905b815481529060010190602001808311612c7e57829003601f168201915b50505050600283015460038401546004850180549495929460ff909216935090612cc490614567565b80601f0160208091040260200160405190810160405280929190818152602001828054612cf090614567565b8015612d3d5780601f10612d1257610100808354040283529160200191612d3d565b820191906000526020600020905b815481529060010190602001808311612d2057829003601f168201915b505050600590930154919250506001600160401b0380821691600160401b90041687565b60008585604051612d73929190614652565b60408051918290039091206000818152600a60205291909120549091506001600160401b031615612de65760405162461bcd60e51b815260206004820152601c60248201527f76696167656e733a206361726f6e61206a612063616e63656c616461000000006044820152606401610700565b6000612e2787878080601f0160208091040260200160405190810160405280939291908181526020018383808284376000920191909152506135c592505050565b90506000612e6b8286868080601f0160208091040260200160405190810160405280939291908181526020018383808284376000920191909152506136f392505050565b9050856001600160a01b0316816001600160a01b031614612e9e5760405162461bcd60e51b815260040161070090614c14565b6000838152600a602052604090819020805467ffffffffffffffff1916426001600160401b0381169190911790915590516001600160a01b0388169085907fbfbbd07d7eaae681c1ac173bcbddd45adc4e9987ddbede9e6eb68989fa1abb3690612f0d908d908d908790614edc565b60405180910390a3505050505050505050565b606060096000838152602001908152602001600020805480602002602001604051908101604052809291908181526020016000905b828210156130f157838290600052602060002090600502016040518060c0016040529081600082018054612f8890614567565b80601f0160208091040260200160405190810160405280929190818152602001828054612fb490614567565b80156130015780601f10612fd657610100808354040283529160200191613001565b820191906000526020600020905b815481529060010190602001808311612fe457829003601f168201915b5050505050815260200160018201805461301a90614567565b80601f016020809104026020016040519081016040528092919081815260200182805461304690614567565b80156130935780601f1061306857610100808354040283529160200191613093565b820191906000526020600020905b81548152906001019060200180831161307657829003601f168201915b505050918352505060028201546001600160a01b0316602080830191909152600383015460408301526004909201546001600160401b038082166060840152600160401b909104166080909101529082526001929092019101612f55565b505050509050919050565b60006040518060400160405280600b81526020016a5641494a554e544f2d503360a81b8152504630868686604051602001610efe96959493929190614f09565b60006040518060400160405280600b81526020016a5641494a554e544f2d503360a81b8152504630868686604051602001610efe96959493929190614f7a565b60006040518060400160405280600b81526020016a5641494a554e544f2d503360a81b8152504630868686604051602001610efe96959493929190614fef565b6131ee6040518060a0016040528060008152602001600081526020016000815260200160008152602001600081525090565b506001600160a01b03166000818152600c6020908152604080832081516080808201845282548252600183015482860190815260028401548386019081526003909401546060808501918252865160a08101885294518552915184880152935183860152968652600b90945291909320549381019390935290519082015290565b60006040518060400160405280600b81526020016a5641494a554e544f2d503360a81b8152504630868686604051602001610efe9695949392919061507b565b6000818152600760205260409020600381015460ff1660058160068111156132d9576132d9614190565b14806132f6575060068160068111156132f4576132f4614190565b145b1561330057505050565b600081600681111561331457613314614190565b036133585760038201805460ff1916600617905560405183907f26d6a085e432bea8e97dad2460c9848f14a74d4c95bb847c70b331124298b68090600090a2505050565b600181600681111561336c5761336c614190565b146133b95760405162461bcd60e51b815260206004820152601b60248201527f76696167656e733a207472616e736963616f20696e76616c69646100000000006044820152606401610700565b60038201805460ff19166005179055600282015482546001600160a01b0316600090815260046020526040812080549091906133f69084906145b7565b9091555050815460028301546040519081526001600160a01b039091169084907fb09c3336825773071459dc411467562d65f55cce642ccabec28cf73db9dd67919060200161130c565b6000602081905290815260409020805461345990614567565b80601f016020809104026020016040519081016040528092919081815260200182805461348590614567565b80156134d25780601f106134a7576101008083540402835291602001916134d2565b820191906000526020600020905b8154815290600101906020018083116134b557829003601f168201915b505050505081565b60006040518060400160405280600b81526020016a5641494a554e544f2d503360a81b815250463085856040516020016129729594939291906150d8565b60016020819052600091825260409091208054918101805461353990614567565b80601f016020809104026020016040519081016040528092919081815260200182805461356590614567565b80156135b25780601f10613587576101008083540402835291602001916135b2565b820191906000526020600020905b81548152906001019060200180831161359557829003601f168201915b5050506002909301549192505060ff1683565b60006040518060400160405280600b81526020016a5641494a554e544f2d503360a81b815250463084604051602001611856949392919061514f565b33600090815260208190526040902080546060919061361f90614567565b80601f016020809104026020016040519081016040528092919081815260200182805461364b90614567565b80156136985780601f1061366d57610100808354040283529160200191613698565b820191906000526020600020905b81548152906001019060200180831161367b57829003601f168201915b5050505050905080516000036136f05760405162461bcd60e51b815260206004820152601b60248201527f6964656e7469646164653a206e616f2065206f70657261646f726100000000006044820152606401610700565b90565b600081516041146137465760405162461bcd60e51b815260206004820152601c60248201527f617373696e61747572613a2074616d616e686f20696e76616c69646f000000006044820152606401610700565b60208201516040830151606084015160001a7f7fffffffffffffffffffffffffffffff5d576e7357a4501ddfe92f46681b20a08211156137bd5760405162461bcd60e51b8152602060048201526012602482015271617373696e61747572613a207320616c746f60701b6044820152606401610700565b8060ff16601b14806137d257508060ff16601c145b6138175760405162461bcd60e51b8152602060048201526016602482015275617373696e61747572613a207620696e76616c69646f60501b6044820152606401610700565b6040517f19457468657265756d205369676e6564204d6573736167653a0a3332000000006020820152603c8101879052600090605c0160408051601f198184030181528282528051602091820120600080855291840180845281905260ff86169284019290925260608301879052608083018690529092509060019060a0016020604051602081039080840390855afa1580156138b8573d6000803e3d6000fd5b5050604051601f1901519150506001600160a01b0381166139125760405162461bcd60e51b8152602060048201526014602482015273617373696e61747572613a20696e76616c69646160601b6044820152606401610700565b979650505050505050565b600080600860008585604051613934929190614652565b604051809103902081526020019081526020016000205491506007600083815260200190815260200160002090506003600681111561397557613975614190565b600382015460ff16600681111561398e5761398e614190565b146139db5760405162461bcd60e51b815260206004820152601f60248201527f72657075746163616f3a2076696167656d206e616f20636f6e636c75696461006044820152606401610700565b9250929050565b82546000906001600160a01b0383811691161480613a055750613a058383613a0d565b949350505050565b6000828152600960205260408120815b8154811015613a7757836001600160a01b0316828281548110613a4257613a426148b9565b60009182526020909120600260059092020101546001600160a01b031603613a6f5760019250505061298b565b600101613a1d565b506000949350505050565b5080546000825560050290600052602060002090613aa09190613aa2565b565b60005b80821115613afd578083016000613abc8282613b02565b613aca600183016000613b02565b506002810180546001600160a01b03191690556000600382015560040180546001600160801b0319169055600501613aa5565b505050565b508054613b0e90614567565b6000825580601f10613b1e575050565b601f016020900490600052602060002090613aa0919060005b80821115613afd57600081840155600101613b37565b6001600160a01b0381168114613b6257600080fd5b50565b60008060408385031215613b7857600080fd5b8235613b8381613b4d565b946020939093013593505050565b60008083601f840112613ba357600080fd5b5081356001600160401b03811115613bba57600080fd5b6020830191508360208285010111156139db57600080fd5b600080600080600060808688031215613bea57600080fd5b8535613bf581613b4d565b94506020860135613c0581613b4d565b93506040860135925060608601356001600160401b03811115613c2757600080fd5b613c3388828901613b91565b969995985093965092949392505050565b803560ff81168114613c5557600080fd5b919050565b600080600080600080600060a0888a031215613c7557600080fd5b87356001600160401b03811115613c8b57600080fd5b613c978a828b01613b91565b9098509650506020880135613cab81613b4d565b94506040880135613cbb81613b4d565b9350613cc960608901613c44565b925060808801356001600160401b03811115613ce457600080fd5b613cf08a828b01613b91565b989b979a50959850939692959293505050565b634e487b7160e01b600052604160045260246000fd5b600082601f830112613d2a57600080fd5b81356001600160401b03811115613d4357613d43613d03565b604051601f8201601f19908116603f011681016001600160401b0381118282101715613d7157613d71613d03565b604052818152838201602001851015613d8957600080fd5b816020850160208301376000918101602001919091529392505050565b600080600060608486031215613dbb57600080fd5b83356001600160401b03811115613dd157600080fd5b613ddd86828701613d19565b9350506020840135613dee81613b4d565b9150613dfc60408501613c44565b90509250925092565b600080600080600060608688031215613e1d57600080fd5b85356001600160401b03811115613e3357600080fd5b613e3f88828901613b91565b9096509450506020860135613e5381613b4d565b925060408601356001600160401b03811115613c2757600080fd5b600080600080600060608688031215613e8657600080fd5b8535945060208601356001600160401b03811115613ea357600080fd5b613eaf88828901613b91565b90955093505060408601356001600160401b03811115613ece57600080fd5b8601601f81018813613edf57600080fd5b80356001600160401b03811115613ef557600080fd5b8860208260051b8401011115613f0a57600080fd5b959894975092955050506020019190565b600060208284031215613f2d57600080fd5b5035919050565b600060208284031215613f4657600080fd5b8135613f5181613b4d565b9392505050565b600060208284031215613f6a57600080fd5b81356001600160401b03811115613f8057600080fd5b613a0584828501613d19565b60008060008060008060808789031215613fa557600080fd5b86356001600160401b03811115613fbb57600080fd5b613fc789828a01613b91565b9097509550506020870135613fdb81613b4d565b9350613fe960408801613c44565b925060608701356001600160401b0381111561400457600080fd5b61401089828a01613b91565b979a9699509497509295939492505050565b600080600080600080600060a0888a03121561403d57600080fd5b87359650602088013561404f81613b4d565b95506040880135945060608801356001600160401b0381111561407157600080fd5b61407d8a828b01613b91565b90955093505060808801356001600160401b03811115613ce457600080fd5b600080600080604085870312156140b257600080fd5b84356001600160401b038111156140c857600080fd5b6140d487828801613b91565b90955093505060208501356001600160401b038111156140f357600080fd5b6140ff87828801613b91565b95989497509550505050565b6000806020838503121561411e57600080fd5b82356001600160401b0381111561413457600080fd5b61414085828601613b91565b90969095509350505050565b6000806040838503121561415f57600080fd5b82356001600160401b0381111561417557600080fd5b61418185828601613d19565b95602094909401359450505050565b634e487b7160e01b600052602160045260246000fd5b600781106141c457634e487b7160e01b600052602160045260246000fd5b9052565b6020810161298b82846141a6565b6000806000806000606086880312156141ee57600080fd5b85356141f981613b4d565b945060208601356001600160401b0381111561421457600080fd5b61422088828901613b91565b90955093505060408601356001600160401b03811115613c2757600080fd5b60005b8381101561425a578181015183820152602001614242565b50506000910152565b6000815180845261427b81602086016020860161423f565b601f01601f19169290920160200192915050565b6001600160a01b038816815260e0602082018190526000906142b390830189614263565b8760408401526142c660608401886141a6565b82810360808401526142d88187614263565b9150506001600160401b03841660a08301526001600160401b03831660c083015298975050505050505050565b6000602082016020835280845180835260408501915060408160051b86010192506020860160005b828110156143cd57603f198786030184528151805160c0875261435360c0880182614263565b90506020820151878203602089015261436c8282614263565b91505060018060a01b036040830151166040880152606082015160608801526001600160401b0360808301511660808801526001600160401b0360a08301511660a0880152809650505060208201915060208401935060018101905061432d565b50929695505050505050565b6000806000606084860312156143ee57600080fd5b83356143f981613b4d565b95602085013595506040909401359392505050565b60008060006060848603121561442357600080fd5b833592506020840135915060408401356001600160401b0381111561444757600080fd5b61445386828701613d19565b9150509250925092565b60008060006060848603121561447257600080fd5b83356001600160401b0381111561448857600080fd5b61449486828701613d19565b93505060208401356001600160401b038111156144b057600080fd5b6144bc86828701613d19565b92505060408401356144cd81613b4d565b809150509250925092565b602081526000613f516020830184614263565b600080604083850312156144fe57600080fd5b82356001600160401b0381111561451457600080fd5b61452085828601613d19565b925050602083013561453181613b4d565b809150509250929050565b8381526060602082015260006145556060830185614263565b90508215156040830152949350505050565b600181811c9082168061457b57607f821691505b60208210810361459b57634e487b7160e01b600052602260045260246000fd5b50919050565b634e487b7160e01b600052601160045260246000fd5b8082018082111561298b5761298b6145a1565b600082516145dc81846020870161423f565b9190910192915050565b6040815260006145f96040830185614263565b90508260208301529392505050565b8181038181111561298b5761298b6145a1565b6020808252601e908201527f72657075746163616f3a20617373696e617475726120696e76616c6964610000604082015260600190565b8183823760009101908152919050565b81835281816020850137506000828201602090810191909152601f909101601f19169091010190565b60408152600061469f604083018587614662565b905060ff83166020830152949350505050565b60e0815260006146c560e0830189614263565b87602084015260018060a01b0387166040840152828103806060850152600782526620ab20a624a0a960c91b60208301526040810160808501525061470d6040820187614263565b6001600160a01b039590951660a0840152505060ff9190911660c090910152949350505050565b60208082526029908201527f72657075746163616f3a206d6f746f7269737461206e616f206469726967697560408201526820612076696167656d60b81b606082015260800190565b602081526000613a05602083018486614662565b601f821115613afd5782821115613afd57806000526020600020601f840160051c60208510156147bf575060005b90810190601f840160051c0360005b818110156147e4576000838201556001016147ce565b505050505050565b600019600383901b1c191660019190911b1790565b81516001600160401b0381111561481a5761481a613d03565b61482e816148288454614567565b84614791565b6020601f82116001811461485c576000831561484a5750848201515b61485484826147ec565b855550611813565b600084815260208120601f198516915b8281101561488c578785015182556020948501946001909201910161486c565b50848210156148aa5786840151600019600387901b60f8161c191681555b50505050600190811b01905550565b634e487b7160e01b600052603260045260246000fd5b6000823560be198336030181126145dc57600080fd5b6001600160401b038311156148fc576148fc613d03565b6149108361490a8354614567565b83614791565b6000601f84116001811461493e576000851561492c5750838201355b61493686826147ec565b845550611813565b600083815260209020601f19861690835b8281101561496f578685013582556020948501946001909201910161494f565b508682101561498c5760001960f88860031b161c19848701351681555b505060018560011b0183555050505050565b6001600160401b0381168114613b6257600080fd5b6000602082840312156149c557600080fd5b8135613f518161499e565b6000808335601e198436030181126149e757600080fd5b8301803591506001600160401b03821115614a0157600080fd5b6020019150368190038213156139db57600080fd5b6000813561298b81613b4d565b6000813561298b8161499e565b614a3a82836149d0565b6001600160401b03811115614a5157614a51613d03565b614a6581614a5f8554614567565b85614791565b6000601f821160018114614a935760008315614a815750838201355b614a8b84826147ec565b865550614aed565b600085815260209020601f19841690835b82811015614ac45786850135825560209485019460019092019101614aa4565b5084821015614ae15760001960f88660031b161c19848701351681555b505060018360011b0185555b50505050614afe60208301836149d0565b614b0c8183600186016148e5565b5050614b41614b1d60408401614a16565b6002830180546001600160a01b0319166001600160a01b0392909216919091179055565b6060820135600382015560048101614b7c614b5e60808501614a23565b825467ffffffffffffffff19166001600160401b0391909116178255565b613afd614b8b60a08501614a23565b825467ffffffffffffffff60401b191660409190911b6fffffffffffffffff000000000000000016178255565b60a081526000614bcb60a0830187614263565b85602084015260018060a01b0385166040840152828103806060850152600882526721a0a721a2a620a960c11b6020830152604081016080850152506139126040820185614263565b6020808252601c908201527f76696167656e733a20617373696e617475726120696e76616c69646100000000604082015260600190565b6020808252601d908201527f76696167656e733a2070656469646f206e616f2076696e63756c61646f000000604082015260600190565b60208152600061298b60208301600a8152695041535341474549524f60b01b602082015260400190565b604081526000614cc0604083018486614662565b8281036020840152614ce981600a8152695041535341474549524f60b01b602082015260400190565b95945050505050565b6000808354614d0081614567565b600182168015614d175760018114614d2c57614d5c565b60ff1983168652811515820286019350614d5c565b86600052602060002060005b83811015614d5457815488820152600190910190602001614d38565b505081860193505b509195945050505050565b6001600160401b03828116828216039081111561298b5761298b6145a1565b604081526000614d9a604083018486614662565b828103602084015260068152654341524f4e4160d01b6020820152604081019150509392505050565b606081526000614dd7606083018688614662565b828103602084015260008554614dec81614567565b808452600182168015614e065760018114614e2257614e59565b60ff1983166020860152602082151560051b8601019350614e59565b88600052602060002060005b83811015614e5057815460208289010152600182019150602081019050614e2e565b86016020019450505b5050506040939093019390935250949350505050565b60c081526000614e8260c0830188614263565b86602084015260018060a01b0386166040840152828103806060850152600682526526a4a3a920a960d11b602083015260408101608085015250614ec96040820186614263565b9150508260a08301529695505050505050565b604081526000614ef0604083018587614662565b90506001600160401b0383166020830152949350505050565b60e081526000614f1c60e0830189614263565b6020838101989098526001600160a01b039687166040808501919091528382036060850152600a8252692a2920a729a322a924a960b11b9882019890985294909516608082015260a081019290925260c09091015290910192915050565b60e081526000614f8d60e0830189614263565b87602084015260018060a01b03871660408401528281038060608501526008825267212627a8aaa2a0a960c11b60208301528660808501528560a08501526040810160c085015250614fe26040820185614263565b9998505050505050505050565b60e08152600061500260e0830189614263565b87602084015260018060a01b03871660408401528281038060608501526008825267524547495354524f60c01b60208301526040810160808501525061504b6040820187614263565b905082810360a084015261505f8186614263565b91505060018060a01b03831660c0830152979650505050505050565b60e08152600061508e60e0830189614263565b87602084015260018060a01b038716604084015282810380606085015260098252682222a72aa721a4a0a960b91b60208301526040810160808501525061470d6040820187614263565b60c0815260006150eb60c0830188614263565b86602084015260018060a01b03861660408401528281038060608501526008825267415553454e43494160c01b6020830152604081016080850152506151346040820186614263565b91505060018060a01b03831660a08301529695505050505050565b60a08152600061516260a0830187614263565b85602084015260018060a01b0385166040840152828103806060850152600f82526e43414e43454c41525f4341524f4e4160881b602083015260408101608085015250613912604082018561426356fea2646970667358221220edfbe7ac7847a4444b4f6178530770b65c673a2652bb1359da6ea7d06dc2475764736f6c63430008270033",
}

// ConsorcioABI is the input ABI used to generate the binding from.
// Deprecated: Use ConsorcioMetaData.ABI instead.
var ConsorcioABI = ConsorcioMetaData.ABI

// ConsorcioBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use ConsorcioMetaData.Bin instead.
var ConsorcioBin = ConsorcioMetaData.Bin

// DeployConsorcio deploys a new Ethereum contract, binding an instance of Consorcio to it.
func DeployConsorcio(auth *bind.TransactOpts, backend bind.ContractBackend, empresas []string, operadores []common.Address, antecedenciaCancelamento_ *big.Int, janelaTardia_ *big.Int) (common.Address, *types.Transaction, *Consorcio, error) {
	parsed, err := ConsorcioMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(ConsorcioBin), backend, empresas, operadores, antecedenciaCancelamento_, janelaTardia_)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &Consorcio{ConsorcioCaller: ConsorcioCaller{contract: contract}, ConsorcioTransactor: ConsorcioTransactor{contract: contract}, ConsorcioFilterer: ConsorcioFilterer{contract: contract}}, nil
}

// Consorcio is an auto generated Go binding around an Ethereum contract.
type Consorcio struct {
	ConsorcioCaller     // Read-only binding to the contract
	ConsorcioTransactor // Write-only binding to the contract
	ConsorcioFilterer   // Log filterer for contract events
}

// ConsorcioCaller is an auto generated read-only Go binding around an Ethereum contract.
type ConsorcioCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ConsorcioTransactor is an auto generated write-only Go binding around an Ethereum contract.
type ConsorcioTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ConsorcioFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type ConsorcioFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ConsorcioSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type ConsorcioSession struct {
	Contract     *Consorcio        // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// ConsorcioCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type ConsorcioCallerSession struct {
	Contract *ConsorcioCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts    // Call options to use throughout this session
}

// ConsorcioTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type ConsorcioTransactorSession struct {
	Contract     *ConsorcioTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts    // Transaction auth options to use throughout this session
}

// ConsorcioRaw is an auto generated low-level Go binding around an Ethereum contract.
type ConsorcioRaw struct {
	Contract *Consorcio // Generic contract binding to access the raw methods on
}

// ConsorcioCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type ConsorcioCallerRaw struct {
	Contract *ConsorcioCaller // Generic read-only contract binding to access the raw methods on
}

// ConsorcioTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type ConsorcioTransactorRaw struct {
	Contract *ConsorcioTransactor // Generic write-only contract binding to access the raw methods on
}

// NewConsorcio creates a new instance of Consorcio, bound to a specific deployed contract.
func NewConsorcio(address common.Address, backend bind.ContractBackend) (*Consorcio, error) {
	contract, err := bindConsorcio(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Consorcio{ConsorcioCaller: ConsorcioCaller{contract: contract}, ConsorcioTransactor: ConsorcioTransactor{contract: contract}, ConsorcioFilterer: ConsorcioFilterer{contract: contract}}, nil
}

// NewConsorcioCaller creates a new read-only instance of Consorcio, bound to a specific deployed contract.
func NewConsorcioCaller(address common.Address, caller bind.ContractCaller) (*ConsorcioCaller, error) {
	contract, err := bindConsorcio(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &ConsorcioCaller{contract: contract}, nil
}

// NewConsorcioTransactor creates a new write-only instance of Consorcio, bound to a specific deployed contract.
func NewConsorcioTransactor(address common.Address, transactor bind.ContractTransactor) (*ConsorcioTransactor, error) {
	contract, err := bindConsorcio(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &ConsorcioTransactor{contract: contract}, nil
}

// NewConsorcioFilterer creates a new log filterer instance of Consorcio, bound to a specific deployed contract.
func NewConsorcioFilterer(address common.Address, filterer bind.ContractFilterer) (*ConsorcioFilterer, error) {
	contract, err := bindConsorcio(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &ConsorcioFilterer{contract: contract}, nil
}

// bindConsorcio binds a generic wrapper to an already deployed contract.
func bindConsorcio(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := ConsorcioMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Consorcio *ConsorcioRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Consorcio.Contract.ConsorcioCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Consorcio *ConsorcioRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Consorcio.Contract.ConsorcioTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Consorcio *ConsorcioRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Consorcio.Contract.ConsorcioTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Consorcio *ConsorcioCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Consorcio.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Consorcio *ConsorcioTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Consorcio.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Consorcio *ConsorcioTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Consorcio.Contract.contract.Transact(opts, method, params...)
}

// AntecedenciaCancelamento is a free data retrieval call binding the contract method 0xbe2b5c55.
//
// Solidity: function antecedenciaCancelamento() view returns(uint256)
func (_Consorcio *ConsorcioCaller) AntecedenciaCancelamento(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Consorcio.contract.Call(opts, &out, "antecedenciaCancelamento")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AntecedenciaCancelamento is a free data retrieval call binding the contract method 0xbe2b5c55.
//
// Solidity: function antecedenciaCancelamento() view returns(uint256)
func (_Consorcio *ConsorcioSession) AntecedenciaCancelamento() (*big.Int, error) {
	return _Consorcio.Contract.AntecedenciaCancelamento(&_Consorcio.CallOpts)
}

// AntecedenciaCancelamento is a free data retrieval call binding the contract method 0xbe2b5c55.
//
// Solidity: function antecedenciaCancelamento() view returns(uint256)
func (_Consorcio *ConsorcioCallerSession) AntecedenciaCancelamento() (*big.Int, error) {
	return _Consorcio.Contract.AntecedenciaCancelamento(&_Consorcio.CallOpts)
}

// CancelamentosTardiosDe is a free data retrieval call binding the contract method 0x6723a68f.
//
// Solidity: function cancelamentosTardiosDe(address ) view returns(uint256)
func (_Consorcio *ConsorcioCaller) CancelamentosTardiosDe(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Consorcio.contract.Call(opts, &out, "cancelamentosTardiosDe", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// CancelamentosTardiosDe is a free data retrieval call binding the contract method 0x6723a68f.
//
// Solidity: function cancelamentosTardiosDe(address ) view returns(uint256)
func (_Consorcio *ConsorcioSession) CancelamentosTardiosDe(arg0 common.Address) (*big.Int, error) {
	return _Consorcio.Contract.CancelamentosTardiosDe(&_Consorcio.CallOpts, arg0)
}

// CancelamentosTardiosDe is a free data retrieval call binding the contract method 0x6723a68f.
//
// Solidity: function cancelamentosTardiosDe(address ) view returns(uint256)
func (_Consorcio *ConsorcioCallerSession) CancelamentosTardiosDe(arg0 common.Address) (*big.Int, error) {
	return _Consorcio.Contract.CancelamentosTardiosDe(&_Consorcio.CallOpts, arg0)
}

// CaronaCanceladaEm is a free data retrieval call binding the contract method 0xe8278726.
//
// Solidity: function caronaCanceladaEm(bytes32 ) view returns(uint64)
func (_Consorcio *ConsorcioCaller) CaronaCanceladaEm(opts *bind.CallOpts, arg0 [32]byte) (uint64, error) {
	var out []interface{}
	err := _Consorcio.contract.Call(opts, &out, "caronaCanceladaEm", arg0)

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// CaronaCanceladaEm is a free data retrieval call binding the contract method 0xe8278726.
//
// Solidity: function caronaCanceladaEm(bytes32 ) view returns(uint64)
func (_Consorcio *ConsorcioSession) CaronaCanceladaEm(arg0 [32]byte) (uint64, error) {
	return _Consorcio.Contract.CaronaCanceladaEm(&_Consorcio.CallOpts, arg0)
}

// CaronaCanceladaEm is a free data retrieval call binding the contract method 0xe8278726.
//
// Solidity: function caronaCanceladaEm(bytes32 ) view returns(uint64)
func (_Consorcio *ConsorcioCallerSession) CaronaCanceladaEm(arg0 [32]byte) (uint64, error) {
	return _Consorcio.Contract.CaronaCanceladaEm(&_Consorcio.CallOpts, arg0)
}

// ContaDaIdentidade is a free data retrieval call binding the contract method 0x39d9378c.
//
// Solidity: function contaDaIdentidade(bytes32 ) view returns(address)
func (_Consorcio *ConsorcioCaller) ContaDaIdentidade(opts *bind.CallOpts, arg0 [32]byte) (common.Address, error) {
	var out []interface{}
	err := _Consorcio.contract.Call(opts, &out, "contaDaIdentidade", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ContaDaIdentidade is a free data retrieval call binding the contract method 0x39d9378c.
//
// Solidity: function contaDaIdentidade(bytes32 ) view returns(address)
func (_Consorcio *ConsorcioSession) ContaDaIdentidade(arg0 [32]byte) (common.Address, error) {
	return _Consorcio.Contract.ContaDaIdentidade(&_Consorcio.CallOpts, arg0)
}

// ContaDaIdentidade is a free data retrieval call binding the contract method 0x39d9378c.
//
// Solidity: function contaDaIdentidade(bytes32 ) view returns(address)
func (_Consorcio *ConsorcioCallerSession) ContaDaIdentidade(arg0 [32]byte) (common.Address, error) {
	return _Consorcio.Contract.ContaDaIdentidade(&_Consorcio.CallOpts, arg0)
}

// DigestAusencia is a free data retrieval call binding the contract method 0xec7258df.
//
// Solidity: function digestAusencia(string txID, address motorista) view returns(bytes32)
func (_Consorcio *ConsorcioCaller) DigestAusencia(opts *bind.CallOpts, txID string, motorista common.Address) ([32]byte, error) {
	var out []interface{}
	err := _Consorcio.contract.Call(opts, &out, "digestAusencia", txID, motorista)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DigestAusencia is a free data retrieval call binding the contract method 0xec7258df.
//
// Solidity: function digestAusencia(string txID, address motorista) view returns(bytes32)
func (_Consorcio *ConsorcioSession) DigestAusencia(txID string, motorista common.Address) ([32]byte, error) {
	return _Consorcio.Contract.DigestAusencia(&_Consorcio.CallOpts, txID, motorista)
}

// DigestAusencia is a free data retrieval call binding the contract method 0xec7258df.
//
// Solidity: function digestAusencia(string txID, address motorista) view returns(bytes32)
func (_Consorcio *ConsorcioCallerSession) DigestAusencia(txID string, motorista common.Address) ([32]byte, error) {
	return _Consorcio.Contract.DigestAusencia(&_Consorcio.CallOpts, txID, motorista)
}

// DigestAvaliar is a free data retrieval call binding the contract method 0x2fd4da48.
//
// Solidity: function digestAvaliar(string txID, address motorista, uint8 nota) view returns(bytes32)
func (_Consorcio *ConsorcioCaller) DigestAvaliar(opts *bind.CallOpts, txID string, motorista common.Address, nota uint8) ([32]byte, error) {
	var out []interface{}
	err := _Consorcio.contract.Call(opts, &out, "digestAvaliar", txID, motorista, nota)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DigestAvaliar is a free data retrieval call binding the contract method 0x2fd4da48.
//
// Solidity: function digestAvaliar(string txID, address motorista, uint8 nota) view returns(bytes32)
func (_Consorcio *ConsorcioSession) DigestAvaliar(txID string, motorista common.Address, nota uint8) ([32]byte, error) {
	return _Consorcio.Contract.DigestAvaliar(&_Consorcio.CallOpts, txID, motorista, nota)
}

// DigestAvaliar is a free data retrieval call binding the contract method 0x2fd4da48.
//
// Solidity: function digestAvaliar(string txID, address motorista, uint8 nota) view returns(bytes32)
func (_Consorcio *ConsorcioCallerSession) DigestAvaliar(txID string, motorista common.Address, nota uint8) ([32]byte, error) {
	return _Consorcio.Contract.DigestAvaliar(&_Consorcio.CallOpts, txID, motorista, nota)
}

// DigestBloquear is a free data retrieval call binding the contract method 0xc1cf04a0.
//
// Solidity: function digestBloquear(bytes32 pedidoID, uint256 valor, string coordenador) view returns(bytes32)
func (_Consorcio *ConsorcioCaller) DigestBloquear(opts *bind.CallOpts, pedidoID [32]byte, valor *big.Int, coordenador string) ([32]byte, error) {
	var out []interface{}
	err := _Consorcio.contract.Call(opts, &out, "digestBloquear", pedidoID, valor, coordenador)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DigestBloquear is a free data retrieval call binding the contract method 0xc1cf04a0.
//
// Solidity: function digestBloquear(bytes32 pedidoID, uint256 valor, string coordenador) view returns(bytes32)
func (_Consorcio *ConsorcioSession) DigestBloquear(pedidoID [32]byte, valor *big.Int, coordenador string) ([32]byte, error) {
	return _Consorcio.Contract.DigestBloquear(&_Consorcio.CallOpts, pedidoID, valor, coordenador)
}

// DigestBloquear is a free data retrieval call binding the contract method 0xc1cf04a0.
//
// Solidity: function digestBloquear(bytes32 pedidoID, uint256 valor, string coordenador) view returns(bytes32)
func (_Consorcio *ConsorcioCallerSession) DigestBloquear(pedidoID [32]byte, valor *big.Int, coordenador string) ([32]byte, error) {
	return _Consorcio.Contract.DigestBloquear(&_Consorcio.CallOpts, pedidoID, valor, coordenador)
}

// DigestCancelar is a free data retrieval call binding the contract method 0x478fdcc7.
//
// Solidity: function digestCancelar(string txID) view returns(bytes32)
func (_Consorcio *ConsorcioCaller) DigestCancelar(opts *bind.CallOpts, txID string) ([32]byte, error) {
	var out []interface{}
	err := _Consorcio.contract.Call(opts, &out, "digestCancelar", txID)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DigestCancelar is a free data retrieval call binding the contract method 0x478fdcc7.
//
// Solidity: function digestCancelar(string txID) view returns(bytes32)
func (_Consorcio *ConsorcioSession) DigestCancelar(txID string) ([32]byte, error) {
	return _Consorcio.Contract.DigestCancelar(&_Consorcio.CallOpts, txID)
}

// DigestCancelar is a free data retrieval call binding the contract method 0x478fdcc7.
//
// Solidity: function digestCancelar(string txID) view returns(bytes32)
func (_Consorcio *ConsorcioCallerSession) DigestCancelar(txID string) ([32]byte, error) {
	return _Consorcio.Contract.DigestCancelar(&_Consorcio.CallOpts, txID)
}

// DigestCancelarCarona is a free data retrieval call binding the contract method 0xf9c25b03.
//
// Solidity: function digestCancelarCarona(string caronaID) view returns(bytes32)
func (_Consorcio *ConsorcioCaller) DigestCancelarCarona(opts *bind.CallOpts, caronaID string) ([32]byte, error) {
	var out []interface{}
	err := _Consorcio.contract.Call(opts, &out, "digestCancelarCarona", caronaID)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DigestCancelarCarona is a free data retrieval call binding the contract method 0xf9c25b03.
//
// Solidity: function digestCancelarCarona(string caronaID) view returns(bytes32)
func (_Consorcio *ConsorcioSession) DigestCancelarCarona(caronaID string) ([32]byte, error) {
	return _Consorcio.Contract.DigestCancelarCarona(&_Consorcio.CallOpts, caronaID)
}

// DigestCancelarCarona is a free data retrieval call binding the contract method 0xf9c25b03.
//
// Solidity: function digestCancelarCarona(string caronaID) view returns(bytes32)
func (_Consorcio *ConsorcioCallerSession) DigestCancelarCarona(caronaID string) ([32]byte, error) {
	return _Consorcio.Contract.DigestCancelarCarona(&_Consorcio.CallOpts, caronaID)
}

// DigestDenunciar is a free data retrieval call binding the contract method 0xd0a8f1aa.
//
// Solidity: function digestDenunciar(string txID, address alvo, uint8 motivo) view returns(bytes32)
func (_Consorcio *ConsorcioCaller) DigestDenunciar(opts *bind.CallOpts, txID string, alvo common.Address, motivo uint8) ([32]byte, error) {
	var out []interface{}
	err := _Consorcio.contract.Call(opts, &out, "digestDenunciar", txID, alvo, motivo)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DigestDenunciar is a free data retrieval call binding the contract method 0xd0a8f1aa.
//
// Solidity: function digestDenunciar(string txID, address alvo, uint8 motivo) view returns(bytes32)
func (_Consorcio *ConsorcioSession) DigestDenunciar(txID string, alvo common.Address, motivo uint8) ([32]byte, error) {
	return _Consorcio.Contract.DigestDenunciar(&_Consorcio.CallOpts, txID, alvo, motivo)
}

// DigestDenunciar is a free data retrieval call binding the contract method 0xd0a8f1aa.
//
// Solidity: function digestDenunciar(string txID, address alvo, uint8 motivo) view returns(bytes32)
func (_Consorcio *ConsorcioCallerSession) DigestDenunciar(txID string, alvo common.Address, motivo uint8) ([32]byte, error) {
	return _Consorcio.Contract.DigestDenunciar(&_Consorcio.CallOpts, txID, alvo, motivo)
}

// DigestMigrar is a free data retrieval call binding the contract method 0x6e487bc1.
//
// Solidity: function digestMigrar(string novaEmpresa, uint256 nonce) view returns(bytes32)
func (_Consorcio *ConsorcioCaller) DigestMigrar(opts *bind.CallOpts, novaEmpresa string, nonce *big.Int) ([32]byte, error) {
	var out []interface{}
	err := _Consorcio.contract.Call(opts, &out, "digestMigrar", novaEmpresa, nonce)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DigestMigrar is a free data retrieval call binding the contract method 0x6e487bc1.
//
// Solidity: function digestMigrar(string novaEmpresa, uint256 nonce) view returns(bytes32)
func (_Consorcio *ConsorcioSession) DigestMigrar(novaEmpresa string, nonce *big.Int) ([32]byte, error) {
	return _Consorcio.Contract.DigestMigrar(&_Consorcio.CallOpts, novaEmpresa, nonce)
}

// DigestMigrar is a free data retrieval call binding the contract method 0x6e487bc1.
//
// Solidity: function digestMigrar(string novaEmpresa, uint256 nonce) view returns(bytes32)
func (_Consorcio *ConsorcioCallerSession) DigestMigrar(novaEmpresa string, nonce *big.Int) ([32]byte, error) {
	return _Consorcio.Contract.DigestMigrar(&_Consorcio.CallOpts, novaEmpresa, nonce)
}

// DigestRegistro is a free data retrieval call binding the contract method 0xc8615b84.
//
// Solidity: function digestRegistro(string empresa, string usuario, address endereco) view returns(bytes32)
func (_Consorcio *ConsorcioCaller) DigestRegistro(opts *bind.CallOpts, empresa string, usuario string, endereco common.Address) ([32]byte, error) {
	var out []interface{}
	err := _Consorcio.contract.Call(opts, &out, "digestRegistro", empresa, usuario, endereco)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DigestRegistro is a free data retrieval call binding the contract method 0xc8615b84.
//
// Solidity: function digestRegistro(string empresa, string usuario, address endereco) view returns(bytes32)
func (_Consorcio *ConsorcioSession) DigestRegistro(empresa string, usuario string, endereco common.Address) ([32]byte, error) {
	return _Consorcio.Contract.DigestRegistro(&_Consorcio.CallOpts, empresa, usuario, endereco)
}

// DigestRegistro is a free data retrieval call binding the contract method 0xc8615b84.
//
// Solidity: function digestRegistro(string empresa, string usuario, address endereco) view returns(bytes32)
func (_Consorcio *ConsorcioCallerSession) DigestRegistro(empresa string, usuario string, endereco common.Address) ([32]byte, error) {
	return _Consorcio.Contract.DigestRegistro(&_Consorcio.CallOpts, empresa, usuario, endereco)
}

// DigestTransferir is a free data retrieval call binding the contract method 0xbcd944aa.
//
// Solidity: function digestTransferir(address para, uint256 valor, uint256 nonce) view returns(bytes32)
func (_Consorcio *ConsorcioCaller) DigestTransferir(opts *bind.CallOpts, para common.Address, valor *big.Int, nonce *big.Int) ([32]byte, error) {
	var out []interface{}
	err := _Consorcio.contract.Call(opts, &out, "digestTransferir", para, valor, nonce)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DigestTransferir is a free data retrieval call binding the contract method 0xbcd944aa.
//
// Solidity: function digestTransferir(address para, uint256 valor, uint256 nonce) view returns(bytes32)
func (_Consorcio *ConsorcioSession) DigestTransferir(para common.Address, valor *big.Int, nonce *big.Int) ([32]byte, error) {
	return _Consorcio.Contract.DigestTransferir(&_Consorcio.CallOpts, para, valor, nonce)
}

// DigestTransferir is a free data retrieval call binding the contract method 0xbcd944aa.
//
// Solidity: function digestTransferir(address para, uint256 valor, uint256 nonce) view returns(bytes32)
func (_Consorcio *ConsorcioCallerSession) DigestTransferir(para common.Address, valor *big.Int, nonce *big.Int) ([32]byte, error) {
	return _Consorcio.Contract.DigestTransferir(&_Consorcio.CallOpts, para, valor, nonce)
}

// EmitidoPorEmpresa is a free data retrieval call binding the contract method 0xd4f08834.
//
// Solidity: function emitidoPorEmpresa(string ) view returns(uint256)
func (_Consorcio *ConsorcioCaller) EmitidoPorEmpresa(opts *bind.CallOpts, arg0 string) (*big.Int, error) {
	var out []interface{}
	err := _Consorcio.contract.Call(opts, &out, "emitidoPorEmpresa", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// EmitidoPorEmpresa is a free data retrieval call binding the contract method 0xd4f08834.
//
// Solidity: function emitidoPorEmpresa(string ) view returns(uint256)
func (_Consorcio *ConsorcioSession) EmitidoPorEmpresa(arg0 string) (*big.Int, error) {
	return _Consorcio.Contract.EmitidoPorEmpresa(&_Consorcio.CallOpts, arg0)
}

// EmitidoPorEmpresa is a free data retrieval call binding the contract method 0xd4f08834.
//
// Solidity: function emitidoPorEmpresa(string ) view returns(uint256)
func (_Consorcio *ConsorcioCallerSession) EmitidoPorEmpresa(arg0 string) (*big.Int, error) {
	return _Consorcio.Contract.EmitidoPorEmpresa(&_Consorcio.CallOpts, arg0)
}

// EmitidoTotal is a free data retrieval call binding the contract method 0x450ce0d3.
//
// Solidity: function emitidoTotal() view returns(uint256)
func (_Consorcio *ConsorcioCaller) EmitidoTotal(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Consorcio.contract.Call(opts, &out, "emitidoTotal")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// EmitidoTotal is a free data retrieval call binding the contract method 0x450ce0d3.
//
// Solidity: function emitidoTotal() view returns(uint256)
func (_Consorcio *ConsorcioSession) EmitidoTotal() (*big.Int, error) {
	return _Consorcio.Contract.EmitidoTotal(&_Consorcio.CallOpts)
}

// EmitidoTotal is a free data retrieval call binding the contract method 0x450ce0d3.
//
// Solidity: function emitidoTotal() view returns(uint256)
func (_Consorcio *ConsorcioCallerSession) EmitidoTotal() (*big.Int, error) {
	return _Consorcio.Contract.EmitidoTotal(&_Consorcio.CallOpts)
}

// EmpresaDoOperador is a free data retrieval call binding the contract method 0xe6b750de.
//
// Solidity: function empresaDoOperador(address ) view returns(string)
func (_Consorcio *ConsorcioCaller) EmpresaDoOperador(opts *bind.CallOpts, arg0 common.Address) (string, error) {
	var out []interface{}
	err := _Consorcio.contract.Call(opts, &out, "empresaDoOperador", arg0)

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// EmpresaDoOperador is a free data retrieval call binding the contract method 0xe6b750de.
//
// Solidity: function empresaDoOperador(address ) view returns(string)
func (_Consorcio *ConsorcioSession) EmpresaDoOperador(arg0 common.Address) (string, error) {
	return _Consorcio.Contract.EmpresaDoOperador(&_Consorcio.CallOpts, arg0)
}

// EmpresaDoOperador is a free data retrieval call binding the contract method 0xe6b750de.
//
// Solidity: function empresaDoOperador(address ) view returns(string)
func (_Consorcio *ConsorcioCallerSession) EmpresaDoOperador(arg0 common.Address) (string, error) {
	return _Consorcio.Contract.EmpresaDoOperador(&_Consorcio.CallOpts, arg0)
}

// JanelaTardia is a free data retrieval call binding the contract method 0xb4092bca.
//
// Solidity: function janelaTardia() view returns(uint256)
func (_Consorcio *ConsorcioCaller) JanelaTardia(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Consorcio.contract.Call(opts, &out, "janelaTardia")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// JanelaTardia is a free data retrieval call binding the contract method 0xb4092bca.
//
// Solidity: function janelaTardia() view returns(uint256)
func (_Consorcio *ConsorcioSession) JanelaTardia() (*big.Int, error) {
	return _Consorcio.Contract.JanelaTardia(&_Consorcio.CallOpts)
}

// JanelaTardia is a free data retrieval call binding the contract method 0xb4092bca.
//
// Solidity: function janelaTardia() view returns(uint256)
func (_Consorcio *ConsorcioCallerSession) JanelaTardia() (*big.Int, error) {
	return _Consorcio.Contract.JanelaTardia(&_Consorcio.CallOpts)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_Consorcio *ConsorcioCaller) Nonces(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Consorcio.contract.Call(opts, &out, "nonces", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_Consorcio *ConsorcioSession) Nonces(arg0 common.Address) (*big.Int, error) {
	return _Consorcio.Contract.Nonces(&_Consorcio.CallOpts, arg0)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address ) view returns(uint256)
func (_Consorcio *ConsorcioCallerSession) Nonces(arg0 common.Address) (*big.Int, error) {
	return _Consorcio.Contract.Nonces(&_Consorcio.CallOpts, arg0)
}

// PedidoDaViagem is a free data retrieval call binding the contract method 0x79f5e3ef.
//
// Solidity: function pedidoDaViagem(bytes32 ) view returns(bytes32)
func (_Consorcio *ConsorcioCaller) PedidoDaViagem(opts *bind.CallOpts, arg0 [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _Consorcio.contract.Call(opts, &out, "pedidoDaViagem", arg0)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// PedidoDaViagem is a free data retrieval call binding the contract method 0x79f5e3ef.
//
// Solidity: function pedidoDaViagem(bytes32 ) view returns(bytes32)
func (_Consorcio *ConsorcioSession) PedidoDaViagem(arg0 [32]byte) ([32]byte, error) {
	return _Consorcio.Contract.PedidoDaViagem(&_Consorcio.CallOpts, arg0)
}

// PedidoDaViagem is a free data retrieval call binding the contract method 0x79f5e3ef.
//
// Solidity: function pedidoDaViagem(bytes32 ) view returns(bytes32)
func (_Consorcio *ConsorcioCallerSession) PedidoDaViagem(arg0 [32]byte) ([32]byte, error) {
	return _Consorcio.Contract.PedidoDaViagem(&_Consorcio.CallOpts, arg0)
}

// Pedidos is a free data retrieval call binding the contract method 0xaa68d471.
//
// Solidity: function pedidos(bytes32 ) view returns(address passageiro, string coordenador, uint256 valor, uint8 situacao, string txID, uint64 partida, uint64 chegada)
func (_Consorcio *ConsorcioCaller) Pedidos(opts *bind.CallOpts, arg0 [32]byte) (struct {
	Passageiro  common.Address
	Coordenador string
	Valor       *big.Int
	Situacao    uint8
	TxID        string
	Partida     uint64
	Chegada     uint64
}, error) {
	var out []interface{}
	err := _Consorcio.contract.Call(opts, &out, "pedidos", arg0)

	outstruct := new(struct {
		Passageiro  common.Address
		Coordenador string
		Valor       *big.Int
		Situacao    uint8
		TxID        string
		Partida     uint64
		Chegada     uint64
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Passageiro = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.Coordenador = *abi.ConvertType(out[1], new(string)).(*string)
	outstruct.Valor = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.Situacao = *abi.ConvertType(out[3], new(uint8)).(*uint8)
	outstruct.TxID = *abi.ConvertType(out[4], new(string)).(*string)
	outstruct.Partida = *abi.ConvertType(out[5], new(uint64)).(*uint64)
	outstruct.Chegada = *abi.ConvertType(out[6], new(uint64)).(*uint64)

	return *outstruct, err

}

// Pedidos is a free data retrieval call binding the contract method 0xaa68d471.
//
// Solidity: function pedidos(bytes32 ) view returns(address passageiro, string coordenador, uint256 valor, uint8 situacao, string txID, uint64 partida, uint64 chegada)
func (_Consorcio *ConsorcioSession) Pedidos(arg0 [32]byte) (struct {
	Passageiro  common.Address
	Coordenador string
	Valor       *big.Int
	Situacao    uint8
	TxID        string
	Partida     uint64
	Chegada     uint64
}, error) {
	return _Consorcio.Contract.Pedidos(&_Consorcio.CallOpts, arg0)
}

// Pedidos is a free data retrieval call binding the contract method 0xaa68d471.
//
// Solidity: function pedidos(bytes32 ) view returns(address passageiro, string coordenador, uint256 valor, uint8 situacao, string txID, uint64 partida, uint64 chegada)
func (_Consorcio *ConsorcioCallerSession) Pedidos(arg0 [32]byte) (struct {
	Passageiro  common.Address
	Coordenador string
	Valor       *big.Int
	Situacao    uint8
	TxID        string
	Partida     uint64
	Chegada     uint64
}, error) {
	return _Consorcio.Contract.Pedidos(&_Consorcio.CallOpts, arg0)
}

// PernasDe is a free data retrieval call binding the contract method 0xb9a65b6c.
//
// Solidity: function pernasDe(bytes32 pedidoID) view returns((string,string,address,uint256,uint64,uint64)[])
func (_Consorcio *ConsorcioCaller) PernasDe(opts *bind.CallOpts, pedidoID [32]byte) ([]ViagensPerna, error) {
	var out []interface{}
	err := _Consorcio.contract.Call(opts, &out, "pernasDe", pedidoID)

	if err != nil {
		return *new([]ViagensPerna), err
	}

	out0 := *abi.ConvertType(out[0], new([]ViagensPerna)).(*[]ViagensPerna)

	return out0, err

}

// PernasDe is a free data retrieval call binding the contract method 0xb9a65b6c.
//
// Solidity: function pernasDe(bytes32 pedidoID) view returns((string,string,address,uint256,uint64,uint64)[])
func (_Consorcio *ConsorcioSession) PernasDe(pedidoID [32]byte) ([]ViagensPerna, error) {
	return _Consorcio.Contract.PernasDe(&_Consorcio.CallOpts, pedidoID)
}

// PernasDe is a free data retrieval call binding the contract method 0xb9a65b6c.
//
// Solidity: function pernasDe(bytes32 pedidoID) view returns((string,string,address,uint256,uint64,uint64)[])
func (_Consorcio *ConsorcioCallerSession) PernasDe(pedidoID [32]byte) ([]ViagensPerna, error) {
	return _Consorcio.Contract.PernasDe(&_Consorcio.CallOpts, pedidoID)
}

// ReputacaoDe is a free data retrieval call binding the contract method 0xcaf71805.
//
// Solidity: function reputacaoDe(address usuario) view returns((uint256,uint256,uint256,uint256,uint256))
func (_Consorcio *ConsorcioCaller) ReputacaoDe(opts *bind.CallOpts, usuario common.Address) (ReputacaoReputacaoDe, error) {
	var out []interface{}
	err := _Consorcio.contract.Call(opts, &out, "reputacaoDe", usuario)

	if err != nil {
		return *new(ReputacaoReputacaoDe), err
	}

	out0 := *abi.ConvertType(out[0], new(ReputacaoReputacaoDe)).(*ReputacaoReputacaoDe)

	return out0, err

}

// ReputacaoDe is a free data retrieval call binding the contract method 0xcaf71805.
//
// Solidity: function reputacaoDe(address usuario) view returns((uint256,uint256,uint256,uint256,uint256))
func (_Consorcio *ConsorcioSession) ReputacaoDe(usuario common.Address) (ReputacaoReputacaoDe, error) {
	return _Consorcio.Contract.ReputacaoDe(&_Consorcio.CallOpts, usuario)
}

// ReputacaoDe is a free data retrieval call binding the contract method 0xcaf71805.
//
// Solidity: function reputacaoDe(address usuario) view returns((uint256,uint256,uint256,uint256,uint256))
func (_Consorcio *ConsorcioCallerSession) ReputacaoDe(usuario common.Address) (ReputacaoReputacaoDe, error) {
	return _Consorcio.Contract.ReputacaoDe(&_Consorcio.CallOpts, usuario)
}

// Saldo is a free data retrieval call binding the contract method 0x422fb525.
//
// Solidity: function saldo(address ) view returns(uint256)
func (_Consorcio *ConsorcioCaller) Saldo(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Consorcio.contract.Call(opts, &out, "saldo", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Saldo is a free data retrieval call binding the contract method 0x422fb525.
//
// Solidity: function saldo(address ) view returns(uint256)
func (_Consorcio *ConsorcioSession) Saldo(arg0 common.Address) (*big.Int, error) {
	return _Consorcio.Contract.Saldo(&_Consorcio.CallOpts, arg0)
}

// Saldo is a free data retrieval call binding the contract method 0x422fb525.
//
// Solidity: function saldo(address ) view returns(uint256)
func (_Consorcio *ConsorcioCallerSession) Saldo(arg0 common.Address) (*big.Int, error) {
	return _Consorcio.Contract.Saldo(&_Consorcio.CallOpts, arg0)
}

// SituacaoDaViagem is a free data retrieval call binding the contract method 0x8533ea20.
//
// Solidity: function situacaoDaViagem(string txID) view returns(uint8)
func (_Consorcio *ConsorcioCaller) SituacaoDaViagem(opts *bind.CallOpts, txID string) (uint8, error) {
	var out []interface{}
	err := _Consorcio.contract.Call(opts, &out, "situacaoDaViagem", txID)

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// SituacaoDaViagem is a free data retrieval call binding the contract method 0x8533ea20.
//
// Solidity: function situacaoDaViagem(string txID) view returns(uint8)
func (_Consorcio *ConsorcioSession) SituacaoDaViagem(txID string) (uint8, error) {
	return _Consorcio.Contract.SituacaoDaViagem(&_Consorcio.CallOpts, txID)
}

// SituacaoDaViagem is a free data retrieval call binding the contract method 0x8533ea20.
//
// Solidity: function situacaoDaViagem(string txID) view returns(uint8)
func (_Consorcio *ConsorcioCallerSession) SituacaoDaViagem(txID string) (uint8, error) {
	return _Consorcio.Contract.SituacaoDaViagem(&_Consorcio.CallOpts, txID)
}

// Usuarios is a free data retrieval call binding the contract method 0xf6b91ea9.
//
// Solidity: function usuarios(address ) view returns(bytes32 hashIdentidade, string empresa, bool registrado)
func (_Consorcio *ConsorcioCaller) Usuarios(opts *bind.CallOpts, arg0 common.Address) (struct {
	HashIdentidade [32]byte
	Empresa        string
	Registrado     bool
}, error) {
	var out []interface{}
	err := _Consorcio.contract.Call(opts, &out, "usuarios", arg0)

	outstruct := new(struct {
		HashIdentidade [32]byte
		Empresa        string
		Registrado     bool
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.HashIdentidade = *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)
	outstruct.Empresa = *abi.ConvertType(out[1], new(string)).(*string)
	outstruct.Registrado = *abi.ConvertType(out[2], new(bool)).(*bool)

	return *outstruct, err

}

// Usuarios is a free data retrieval call binding the contract method 0xf6b91ea9.
//
// Solidity: function usuarios(address ) view returns(bytes32 hashIdentidade, string empresa, bool registrado)
func (_Consorcio *ConsorcioSession) Usuarios(arg0 common.Address) (struct {
	HashIdentidade [32]byte
	Empresa        string
	Registrado     bool
}, error) {
	return _Consorcio.Contract.Usuarios(&_Consorcio.CallOpts, arg0)
}

// Usuarios is a free data retrieval call binding the contract method 0xf6b91ea9.
//
// Solidity: function usuarios(address ) view returns(bytes32 hashIdentidade, string empresa, bool registrado)
func (_Consorcio *ConsorcioCallerSession) Usuarios(arg0 common.Address) (struct {
	HashIdentidade [32]byte
	Empresa        string
	Registrado     bool
}, error) {
	return _Consorcio.Contract.Usuarios(&_Consorcio.CallOpts, arg0)
}

// Avaliar is a paid mutator transaction binding the contract method 0x4947b3e5.
//
// Solidity: function avaliar(string txID, address motorista, uint8 nota, bytes assinatura) returns()
func (_Consorcio *ConsorcioTransactor) Avaliar(opts *bind.TransactOpts, txID string, motorista common.Address, nota uint8, assinatura []byte) (*types.Transaction, error) {
	return _Consorcio.contract.Transact(opts, "avaliar", txID, motorista, nota, assinatura)
}

// Avaliar is a paid mutator transaction binding the contract method 0x4947b3e5.
//
// Solidity: function avaliar(string txID, address motorista, uint8 nota, bytes assinatura) returns()
func (_Consorcio *ConsorcioSession) Avaliar(txID string, motorista common.Address, nota uint8, assinatura []byte) (*types.Transaction, error) {
	return _Consorcio.Contract.Avaliar(&_Consorcio.TransactOpts, txID, motorista, nota, assinatura)
}

// Avaliar is a paid mutator transaction binding the contract method 0x4947b3e5.
//
// Solidity: function avaliar(string txID, address motorista, uint8 nota, bytes assinatura) returns()
func (_Consorcio *ConsorcioTransactorSession) Avaliar(txID string, motorista common.Address, nota uint8, assinatura []byte) (*types.Transaction, error) {
	return _Consorcio.Contract.Avaliar(&_Consorcio.TransactOpts, txID, motorista, nota, assinatura)
}

// Bloquear is a paid mutator transaction binding the contract method 0x4c702103.
//
// Solidity: function bloquear(bytes32 pedidoID, address passageiro, uint256 valor, string coordenador, bytes assinatura) returns()
func (_Consorcio *ConsorcioTransactor) Bloquear(opts *bind.TransactOpts, pedidoID [32]byte, passageiro common.Address, valor *big.Int, coordenador string, assinatura []byte) (*types.Transaction, error) {
	return _Consorcio.contract.Transact(opts, "bloquear", pedidoID, passageiro, valor, coordenador, assinatura)
}

// Bloquear is a paid mutator transaction binding the contract method 0x4c702103.
//
// Solidity: function bloquear(bytes32 pedidoID, address passageiro, uint256 valor, string coordenador, bytes assinatura) returns()
func (_Consorcio *ConsorcioSession) Bloquear(pedidoID [32]byte, passageiro common.Address, valor *big.Int, coordenador string, assinatura []byte) (*types.Transaction, error) {
	return _Consorcio.Contract.Bloquear(&_Consorcio.TransactOpts, pedidoID, passageiro, valor, coordenador, assinatura)
}

// Bloquear is a paid mutator transaction binding the contract method 0x4c702103.
//
// Solidity: function bloquear(bytes32 pedidoID, address passageiro, uint256 valor, string coordenador, bytes assinatura) returns()
func (_Consorcio *ConsorcioTransactorSession) Bloquear(pedidoID [32]byte, passageiro common.Address, valor *big.Int, coordenador string, assinatura []byte) (*types.Transaction, error) {
	return _Consorcio.Contract.Bloquear(&_Consorcio.TransactOpts, pedidoID, passageiro, valor, coordenador, assinatura)
}

// Cancelar is a paid mutator transaction binding the contract method 0x5461a458.
//
// Solidity: function cancelar(string txID, bytes assinatura) returns()
func (_Consorcio *ConsorcioTransactor) Cancelar(opts *bind.TransactOpts, txID string, assinatura []byte) (*types.Transaction, error) {
	return _Consorcio.contract.Transact(opts, "cancelar", txID, assinatura)
}

// Cancelar is a paid mutator transaction binding the contract method 0x5461a458.
//
// Solidity: function cancelar(string txID, bytes assinatura) returns()
func (_Consorcio *ConsorcioSession) Cancelar(txID string, assinatura []byte) (*types.Transaction, error) {
	return _Consorcio.Contract.Cancelar(&_Consorcio.TransactOpts, txID, assinatura)
}

// Cancelar is a paid mutator transaction binding the contract method 0x5461a458.
//
// Solidity: function cancelar(string txID, bytes assinatura) returns()
func (_Consorcio *ConsorcioTransactorSession) Cancelar(txID string, assinatura []byte) (*types.Transaction, error) {
	return _Consorcio.Contract.Cancelar(&_Consorcio.TransactOpts, txID, assinatura)
}

// CancelarCarona is a paid mutator transaction binding the contract method 0xb94fd732.
//
// Solidity: function cancelarCarona(string caronaID, address motorista, bytes assinatura) returns()
func (_Consorcio *ConsorcioTransactor) CancelarCarona(opts *bind.TransactOpts, caronaID string, motorista common.Address, assinatura []byte) (*types.Transaction, error) {
	return _Consorcio.contract.Transact(opts, "cancelarCarona", caronaID, motorista, assinatura)
}

// CancelarCarona is a paid mutator transaction binding the contract method 0xb94fd732.
//
// Solidity: function cancelarCarona(string caronaID, address motorista, bytes assinatura) returns()
func (_Consorcio *ConsorcioSession) CancelarCarona(caronaID string, motorista common.Address, assinatura []byte) (*types.Transaction, error) {
	return _Consorcio.Contract.CancelarCarona(&_Consorcio.TransactOpts, caronaID, motorista, assinatura)
}

// CancelarCarona is a paid mutator transaction binding the contract method 0xb94fd732.
//
// Solidity: function cancelarCarona(string caronaID, address motorista, bytes assinatura) returns()
func (_Consorcio *ConsorcioTransactorSession) CancelarCarona(caronaID string, motorista common.Address, assinatura []byte) (*types.Transaction, error) {
	return _Consorcio.Contract.CancelarCarona(&_Consorcio.TransactOpts, caronaID, motorista, assinatura)
}

// CancelarPorCarona is a paid mutator transaction binding the contract method 0x5ae1f837.
//
// Solidity: function cancelarPorCarona(string txID, string caronaID) returns()
func (_Consorcio *ConsorcioTransactor) CancelarPorCarona(opts *bind.TransactOpts, txID string, caronaID string) (*types.Transaction, error) {
	return _Consorcio.contract.Transact(opts, "cancelarPorCarona", txID, caronaID)
}

// CancelarPorCarona is a paid mutator transaction binding the contract method 0x5ae1f837.
//
// Solidity: function cancelarPorCarona(string txID, string caronaID) returns()
func (_Consorcio *ConsorcioSession) CancelarPorCarona(txID string, caronaID string) (*types.Transaction, error) {
	return _Consorcio.Contract.CancelarPorCarona(&_Consorcio.TransactOpts, txID, caronaID)
}

// CancelarPorCarona is a paid mutator transaction binding the contract method 0x5ae1f837.
//
// Solidity: function cancelarPorCarona(string txID, string caronaID) returns()
func (_Consorcio *ConsorcioTransactorSession) CancelarPorCarona(txID string, caronaID string) (*types.Transaction, error) {
	return _Consorcio.Contract.CancelarPorCarona(&_Consorcio.TransactOpts, txID, caronaID)
}

// Concluir is a paid mutator transaction binding the contract method 0x68c3b5f1.
//
// Solidity: function concluir(string txID) returns()
func (_Consorcio *ConsorcioTransactor) Concluir(opts *bind.TransactOpts, txID string) (*types.Transaction, error) {
	return _Consorcio.contract.Transact(opts, "concluir", txID)
}

// Concluir is a paid mutator transaction binding the contract method 0x68c3b5f1.
//
// Solidity: function concluir(string txID) returns()
func (_Consorcio *ConsorcioSession) Concluir(txID string) (*types.Transaction, error) {
	return _Consorcio.Contract.Concluir(&_Consorcio.TransactOpts, txID)
}

// Concluir is a paid mutator transaction binding the contract method 0x68c3b5f1.
//
// Solidity: function concluir(string txID) returns()
func (_Consorcio *ConsorcioTransactorSession) Concluir(txID string) (*types.Transaction, error) {
	return _Consorcio.Contract.Concluir(&_Consorcio.TransactOpts, txID)
}

// Denunciar is a paid mutator transaction binding the contract method 0x2e2755a0.
//
// Solidity: function denunciar(string txID, address autor, address alvo, uint8 motivo, bytes assinatura) returns()
func (_Consorcio *ConsorcioTransactor) Denunciar(opts *bind.TransactOpts, txID string, autor common.Address, alvo common.Address, motivo uint8, assinatura []byte) (*types.Transaction, error) {
	return _Consorcio.contract.Transact(opts, "denunciar", txID, autor, alvo, motivo, assinatura)
}

// Denunciar is a paid mutator transaction binding the contract method 0x2e2755a0.
//
// Solidity: function denunciar(string txID, address autor, address alvo, uint8 motivo, bytes assinatura) returns()
func (_Consorcio *ConsorcioSession) Denunciar(txID string, autor common.Address, alvo common.Address, motivo uint8, assinatura []byte) (*types.Transaction, error) {
	return _Consorcio.Contract.Denunciar(&_Consorcio.TransactOpts, txID, autor, alvo, motivo, assinatura)
}

// Denunciar is a paid mutator transaction binding the contract method 0x2e2755a0.
//
// Solidity: function denunciar(string txID, address autor, address alvo, uint8 motivo, bytes assinatura) returns()
func (_Consorcio *ConsorcioTransactorSession) Denunciar(txID string, autor common.Address, alvo common.Address, motivo uint8, assinatura []byte) (*types.Transaction, error) {
	return _Consorcio.Contract.Denunciar(&_Consorcio.TransactOpts, txID, autor, alvo, motivo, assinatura)
}

// Emitir is a paid mutator transaction binding the contract method 0x00a9cbf3.
//
// Solidity: function emitir(address usuario, uint256 valor) returns()
func (_Consorcio *ConsorcioTransactor) Emitir(opts *bind.TransactOpts, usuario common.Address, valor *big.Int) (*types.Transaction, error) {
	return _Consorcio.contract.Transact(opts, "emitir", usuario, valor)
}

// Emitir is a paid mutator transaction binding the contract method 0x00a9cbf3.
//
// Solidity: function emitir(address usuario, uint256 valor) returns()
func (_Consorcio *ConsorcioSession) Emitir(usuario common.Address, valor *big.Int) (*types.Transaction, error) {
	return _Consorcio.Contract.Emitir(&_Consorcio.TransactOpts, usuario, valor)
}

// Emitir is a paid mutator transaction binding the contract method 0x00a9cbf3.
//
// Solidity: function emitir(address usuario, uint256 valor) returns()
func (_Consorcio *ConsorcioTransactorSession) Emitir(usuario common.Address, valor *big.Int) (*types.Transaction, error) {
	return _Consorcio.Contract.Emitir(&_Consorcio.TransactOpts, usuario, valor)
}

// Estornar is a paid mutator transaction binding the contract method 0xe6aa9e90.
//
// Solidity: function estornar(bytes32 pedidoID) returns()
func (_Consorcio *ConsorcioTransactor) Estornar(opts *bind.TransactOpts, pedidoID [32]byte) (*types.Transaction, error) {
	return _Consorcio.contract.Transact(opts, "estornar", pedidoID)
}

// Estornar is a paid mutator transaction binding the contract method 0xe6aa9e90.
//
// Solidity: function estornar(bytes32 pedidoID) returns()
func (_Consorcio *ConsorcioSession) Estornar(pedidoID [32]byte) (*types.Transaction, error) {
	return _Consorcio.Contract.Estornar(&_Consorcio.TransactOpts, pedidoID)
}

// Estornar is a paid mutator transaction binding the contract method 0xe6aa9e90.
//
// Solidity: function estornar(bytes32 pedidoID) returns()
func (_Consorcio *ConsorcioTransactorSession) Estornar(pedidoID [32]byte) (*types.Transaction, error) {
	return _Consorcio.Contract.Estornar(&_Consorcio.TransactOpts, pedidoID)
}

// Migrar is a paid mutator transaction binding the contract method 0x9d8e2319.
//
// Solidity: function migrar(address usuario, string novaEmpresa, bytes assinatura) returns()
func (_Consorcio *ConsorcioTransactor) Migrar(opts *bind.TransactOpts, usuario common.Address, novaEmpresa string, assinatura []byte) (*types.Transaction, error) {
	return _Consorcio.contract.Transact(opts, "migrar", usuario, novaEmpresa, assinatura)
}

// Migrar is a paid mutator transaction binding the contract method 0x9d8e2319.
//
// Solidity: function migrar(address usuario, string novaEmpresa, bytes assinatura) returns()
func (_Consorcio *ConsorcioSession) Migrar(usuario common.Address, novaEmpresa string, assinatura []byte) (*types.Transaction, error) {
	return _Consorcio.Contract.Migrar(&_Consorcio.TransactOpts, usuario, novaEmpresa, assinatura)
}

// Migrar is a paid mutator transaction binding the contract method 0x9d8e2319.
//
// Solidity: function migrar(address usuario, string novaEmpresa, bytes assinatura) returns()
func (_Consorcio *ConsorcioTransactorSession) Migrar(usuario common.Address, novaEmpresa string, assinatura []byte) (*types.Transaction, error) {
	return _Consorcio.Contract.Migrar(&_Consorcio.TransactOpts, usuario, novaEmpresa, assinatura)
}

// Registrar is a paid mutator transaction binding the contract method 0x33141df3.
//
// Solidity: function registrar(address usuario, bytes32 hashIdentidade) returns()
func (_Consorcio *ConsorcioTransactor) Registrar(opts *bind.TransactOpts, usuario common.Address, hashIdentidade [32]byte) (*types.Transaction, error) {
	return _Consorcio.contract.Transact(opts, "registrar", usuario, hashIdentidade)
}

// Registrar is a paid mutator transaction binding the contract method 0x33141df3.
//
// Solidity: function registrar(address usuario, bytes32 hashIdentidade) returns()
func (_Consorcio *ConsorcioSession) Registrar(usuario common.Address, hashIdentidade [32]byte) (*types.Transaction, error) {
	return _Consorcio.Contract.Registrar(&_Consorcio.TransactOpts, usuario, hashIdentidade)
}

// Registrar is a paid mutator transaction binding the contract method 0x33141df3.
//
// Solidity: function registrar(address usuario, bytes32 hashIdentidade) returns()
func (_Consorcio *ConsorcioTransactorSession) Registrar(usuario common.Address, hashIdentidade [32]byte) (*types.Transaction, error) {
	return _Consorcio.Contract.Registrar(&_Consorcio.TransactOpts, usuario, hashIdentidade)
}

// RegistrarAusencia is a paid mutator transaction binding the contract method 0x31df0f7a.
//
// Solidity: function registrarAusencia(string txID, address motorista, bytes assinatura) returns()
func (_Consorcio *ConsorcioTransactor) RegistrarAusencia(opts *bind.TransactOpts, txID string, motorista common.Address, assinatura []byte) (*types.Transaction, error) {
	return _Consorcio.contract.Transact(opts, "registrarAusencia", txID, motorista, assinatura)
}

// RegistrarAusencia is a paid mutator transaction binding the contract method 0x31df0f7a.
//
// Solidity: function registrarAusencia(string txID, address motorista, bytes assinatura) returns()
func (_Consorcio *ConsorcioSession) RegistrarAusencia(txID string, motorista common.Address, assinatura []byte) (*types.Transaction, error) {
	return _Consorcio.Contract.RegistrarAusencia(&_Consorcio.TransactOpts, txID, motorista, assinatura)
}

// RegistrarAusencia is a paid mutator transaction binding the contract method 0x31df0f7a.
//
// Solidity: function registrarAusencia(string txID, address motorista, bytes assinatura) returns()
func (_Consorcio *ConsorcioTransactorSession) RegistrarAusencia(txID string, motorista common.Address, assinatura []byte) (*types.Transaction, error) {
	return _Consorcio.Contract.RegistrarAusencia(&_Consorcio.TransactOpts, txID, motorista, assinatura)
}

// Transferir is a paid mutator transaction binding the contract method 0x0ce902a8.
//
// Solidity: function transferir(address de, address para, uint256 valor, bytes assinatura) returns()
func (_Consorcio *ConsorcioTransactor) Transferir(opts *bind.TransactOpts, de common.Address, para common.Address, valor *big.Int, assinatura []byte) (*types.Transaction, error) {
	return _Consorcio.contract.Transact(opts, "transferir", de, para, valor, assinatura)
}

// Transferir is a paid mutator transaction binding the contract method 0x0ce902a8.
//
// Solidity: function transferir(address de, address para, uint256 valor, bytes assinatura) returns()
func (_Consorcio *ConsorcioSession) Transferir(de common.Address, para common.Address, valor *big.Int, assinatura []byte) (*types.Transaction, error) {
	return _Consorcio.Contract.Transferir(&_Consorcio.TransactOpts, de, para, valor, assinatura)
}

// Transferir is a paid mutator transaction binding the contract method 0x0ce902a8.
//
// Solidity: function transferir(address de, address para, uint256 valor, bytes assinatura) returns()
func (_Consorcio *ConsorcioTransactorSession) Transferir(de common.Address, para common.Address, valor *big.Int, assinatura []byte) (*types.Transaction, error) {
	return _Consorcio.Contract.Transferir(&_Consorcio.TransactOpts, de, para, valor, assinatura)
}

// Vincular is a paid mutator transaction binding the contract method 0x38463659.
//
// Solidity: function vincular(bytes32 pedidoID, string txID, (string,string,address,uint256,uint64,uint64)[] pernasDoPedido) returns()
func (_Consorcio *ConsorcioTransactor) Vincular(opts *bind.TransactOpts, pedidoID [32]byte, txID string, pernasDoPedido []ViagensPerna) (*types.Transaction, error) {
	return _Consorcio.contract.Transact(opts, "vincular", pedidoID, txID, pernasDoPedido)
}

// Vincular is a paid mutator transaction binding the contract method 0x38463659.
//
// Solidity: function vincular(bytes32 pedidoID, string txID, (string,string,address,uint256,uint64,uint64)[] pernasDoPedido) returns()
func (_Consorcio *ConsorcioSession) Vincular(pedidoID [32]byte, txID string, pernasDoPedido []ViagensPerna) (*types.Transaction, error) {
	return _Consorcio.Contract.Vincular(&_Consorcio.TransactOpts, pedidoID, txID, pernasDoPedido)
}

// Vincular is a paid mutator transaction binding the contract method 0x38463659.
//
// Solidity: function vincular(bytes32 pedidoID, string txID, (string,string,address,uint256,uint64,uint64)[] pernasDoPedido) returns()
func (_Consorcio *ConsorcioTransactorSession) Vincular(pedidoID [32]byte, txID string, pernasDoPedido []ViagensPerna) (*types.Transaction, error) {
	return _Consorcio.Contract.Vincular(&_Consorcio.TransactOpts, pedidoID, txID, pernasDoPedido)
}

// ConsorcioAusenciaRegistradaIterator is returned from FilterAusenciaRegistrada and is used to iterate over the raw logs and unpacked data for AusenciaRegistrada events raised by the Consorcio contract.
type ConsorcioAusenciaRegistradaIterator struct {
	Event *ConsorcioAusenciaRegistrada // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ConsorcioAusenciaRegistradaIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ConsorcioAusenciaRegistrada)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ConsorcioAusenciaRegistrada)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ConsorcioAusenciaRegistradaIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ConsorcioAusenciaRegistradaIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ConsorcioAusenciaRegistrada represents a AusenciaRegistrada event raised by the Consorcio contract.
type ConsorcioAusenciaRegistrada struct {
	TxIDHash  [32]byte
	TxID      string
	Motorista common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterAusenciaRegistrada is a free log retrieval operation binding the contract event 0x3e8aa21f3eed855d6d60aa437155d830533b2c64c292f346b162b359be4b569d.
//
// Solidity: event AusenciaRegistrada(bytes32 indexed txIDHash, string txID, address indexed motorista)
func (_Consorcio *ConsorcioFilterer) FilterAusenciaRegistrada(opts *bind.FilterOpts, txIDHash [][32]byte, motorista []common.Address) (*ConsorcioAusenciaRegistradaIterator, error) {

	var txIDHashRule []interface{}
	for _, txIDHashItem := range txIDHash {
		txIDHashRule = append(txIDHashRule, txIDHashItem)
	}

	var motoristaRule []interface{}
	for _, motoristaItem := range motorista {
		motoristaRule = append(motoristaRule, motoristaItem)
	}

	logs, sub, err := _Consorcio.contract.FilterLogs(opts, "AusenciaRegistrada", txIDHashRule, motoristaRule)
	if err != nil {
		return nil, err
	}
	return &ConsorcioAusenciaRegistradaIterator{contract: _Consorcio.contract, event: "AusenciaRegistrada", logs: logs, sub: sub}, nil
}

// WatchAusenciaRegistrada is a free log subscription operation binding the contract event 0x3e8aa21f3eed855d6d60aa437155d830533b2c64c292f346b162b359be4b569d.
//
// Solidity: event AusenciaRegistrada(bytes32 indexed txIDHash, string txID, address indexed motorista)
func (_Consorcio *ConsorcioFilterer) WatchAusenciaRegistrada(opts *bind.WatchOpts, sink chan<- *ConsorcioAusenciaRegistrada, txIDHash [][32]byte, motorista []common.Address) (event.Subscription, error) {

	var txIDHashRule []interface{}
	for _, txIDHashItem := range txIDHash {
		txIDHashRule = append(txIDHashRule, txIDHashItem)
	}

	var motoristaRule []interface{}
	for _, motoristaItem := range motorista {
		motoristaRule = append(motoristaRule, motoristaItem)
	}

	logs, sub, err := _Consorcio.contract.WatchLogs(opts, "AusenciaRegistrada", txIDHashRule, motoristaRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ConsorcioAusenciaRegistrada)
				if err := _Consorcio.contract.UnpackLog(event, "AusenciaRegistrada", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseAusenciaRegistrada is a log parse operation binding the contract event 0x3e8aa21f3eed855d6d60aa437155d830533b2c64c292f346b162b359be4b569d.
//
// Solidity: event AusenciaRegistrada(bytes32 indexed txIDHash, string txID, address indexed motorista)
func (_Consorcio *ConsorcioFilterer) ParseAusenciaRegistrada(log types.Log) (*ConsorcioAusenciaRegistrada, error) {
	event := new(ConsorcioAusenciaRegistrada)
	if err := _Consorcio.contract.UnpackLog(event, "AusenciaRegistrada", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ConsorcioAvaliadoIterator is returned from FilterAvaliado and is used to iterate over the raw logs and unpacked data for Avaliado events raised by the Consorcio contract.
type ConsorcioAvaliadoIterator struct {
	Event *ConsorcioAvaliado // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ConsorcioAvaliadoIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ConsorcioAvaliado)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ConsorcioAvaliado)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ConsorcioAvaliadoIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ConsorcioAvaliadoIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ConsorcioAvaliado represents a Avaliado event raised by the Consorcio contract.
type ConsorcioAvaliado struct {
	TxIDHash   [32]byte
	TxID       string
	Passageiro common.Address
	Motorista  common.Address
	Nota       uint8
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterAvaliado is a free log retrieval operation binding the contract event 0x4b5dd02750c93de7d46578f6fbaad69c5084ce0dc0a9ec0f2d7a318c1b66084e.
//
// Solidity: event Avaliado(bytes32 indexed txIDHash, string txID, address indexed passageiro, address indexed motorista, uint8 nota)
func (_Consorcio *ConsorcioFilterer) FilterAvaliado(opts *bind.FilterOpts, txIDHash [][32]byte, passageiro []common.Address, motorista []common.Address) (*ConsorcioAvaliadoIterator, error) {

	var txIDHashRule []interface{}
	for _, txIDHashItem := range txIDHash {
		txIDHashRule = append(txIDHashRule, txIDHashItem)
	}

	var passageiroRule []interface{}
	for _, passageiroItem := range passageiro {
		passageiroRule = append(passageiroRule, passageiroItem)
	}
	var motoristaRule []interface{}
	for _, motoristaItem := range motorista {
		motoristaRule = append(motoristaRule, motoristaItem)
	}

	logs, sub, err := _Consorcio.contract.FilterLogs(opts, "Avaliado", txIDHashRule, passageiroRule, motoristaRule)
	if err != nil {
		return nil, err
	}
	return &ConsorcioAvaliadoIterator{contract: _Consorcio.contract, event: "Avaliado", logs: logs, sub: sub}, nil
}

// WatchAvaliado is a free log subscription operation binding the contract event 0x4b5dd02750c93de7d46578f6fbaad69c5084ce0dc0a9ec0f2d7a318c1b66084e.
//
// Solidity: event Avaliado(bytes32 indexed txIDHash, string txID, address indexed passageiro, address indexed motorista, uint8 nota)
func (_Consorcio *ConsorcioFilterer) WatchAvaliado(opts *bind.WatchOpts, sink chan<- *ConsorcioAvaliado, txIDHash [][32]byte, passageiro []common.Address, motorista []common.Address) (event.Subscription, error) {

	var txIDHashRule []interface{}
	for _, txIDHashItem := range txIDHash {
		txIDHashRule = append(txIDHashRule, txIDHashItem)
	}

	var passageiroRule []interface{}
	for _, passageiroItem := range passageiro {
		passageiroRule = append(passageiroRule, passageiroItem)
	}
	var motoristaRule []interface{}
	for _, motoristaItem := range motorista {
		motoristaRule = append(motoristaRule, motoristaItem)
	}

	logs, sub, err := _Consorcio.contract.WatchLogs(opts, "Avaliado", txIDHashRule, passageiroRule, motoristaRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ConsorcioAvaliado)
				if err := _Consorcio.contract.UnpackLog(event, "Avaliado", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseAvaliado is a log parse operation binding the contract event 0x4b5dd02750c93de7d46578f6fbaad69c5084ce0dc0a9ec0f2d7a318c1b66084e.
//
// Solidity: event Avaliado(bytes32 indexed txIDHash, string txID, address indexed passageiro, address indexed motorista, uint8 nota)
func (_Consorcio *ConsorcioFilterer) ParseAvaliado(log types.Log) (*ConsorcioAvaliado, error) {
	event := new(ConsorcioAvaliado)
	if err := _Consorcio.contract.UnpackLog(event, "Avaliado", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ConsorcioBloqueadoIterator is returned from FilterBloqueado and is used to iterate over the raw logs and unpacked data for Bloqueado events raised by the Consorcio contract.
type ConsorcioBloqueadoIterator struct {
	Event *ConsorcioBloqueado // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ConsorcioBloqueadoIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ConsorcioBloqueado)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ConsorcioBloqueado)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ConsorcioBloqueadoIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ConsorcioBloqueadoIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ConsorcioBloqueado represents a Bloqueado event raised by the Consorcio contract.
type ConsorcioBloqueado struct {
	PedidoID   [32]byte
	Passageiro common.Address
	Valor      *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterBloqueado is a free log retrieval operation binding the contract event 0x211218186b566ad2211eb71020bae1a646ec9ec89efca59fc3ef38d4388baf84.
//
// Solidity: event Bloqueado(bytes32 indexed pedidoID, address indexed passageiro, uint256 valor)
func (_Consorcio *ConsorcioFilterer) FilterBloqueado(opts *bind.FilterOpts, pedidoID [][32]byte, passageiro []common.Address) (*ConsorcioBloqueadoIterator, error) {

	var pedidoIDRule []interface{}
	for _, pedidoIDItem := range pedidoID {
		pedidoIDRule = append(pedidoIDRule, pedidoIDItem)
	}
	var passageiroRule []interface{}
	for _, passageiroItem := range passageiro {
		passageiroRule = append(passageiroRule, passageiroItem)
	}

	logs, sub, err := _Consorcio.contract.FilterLogs(opts, "Bloqueado", pedidoIDRule, passageiroRule)
	if err != nil {
		return nil, err
	}
	return &ConsorcioBloqueadoIterator{contract: _Consorcio.contract, event: "Bloqueado", logs: logs, sub: sub}, nil
}

// WatchBloqueado is a free log subscription operation binding the contract event 0x211218186b566ad2211eb71020bae1a646ec9ec89efca59fc3ef38d4388baf84.
//
// Solidity: event Bloqueado(bytes32 indexed pedidoID, address indexed passageiro, uint256 valor)
func (_Consorcio *ConsorcioFilterer) WatchBloqueado(opts *bind.WatchOpts, sink chan<- *ConsorcioBloqueado, pedidoID [][32]byte, passageiro []common.Address) (event.Subscription, error) {

	var pedidoIDRule []interface{}
	for _, pedidoIDItem := range pedidoID {
		pedidoIDRule = append(pedidoIDRule, pedidoIDItem)
	}
	var passageiroRule []interface{}
	for _, passageiroItem := range passageiro {
		passageiroRule = append(passageiroRule, passageiroItem)
	}

	logs, sub, err := _Consorcio.contract.WatchLogs(opts, "Bloqueado", pedidoIDRule, passageiroRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ConsorcioBloqueado)
				if err := _Consorcio.contract.UnpackLog(event, "Bloqueado", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseBloqueado is a log parse operation binding the contract event 0x211218186b566ad2211eb71020bae1a646ec9ec89efca59fc3ef38d4388baf84.
//
// Solidity: event Bloqueado(bytes32 indexed pedidoID, address indexed passageiro, uint256 valor)
func (_Consorcio *ConsorcioFilterer) ParseBloqueado(log types.Log) (*ConsorcioBloqueado, error) {
	event := new(ConsorcioBloqueado)
	if err := _Consorcio.contract.UnpackLog(event, "Bloqueado", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ConsorcioCancelamentoTardioIterator is returned from FilterCancelamentoTardio and is used to iterate over the raw logs and unpacked data for CancelamentoTardio events raised by the Consorcio contract.
type ConsorcioCancelamentoTardioIterator struct {
	Event *ConsorcioCancelamentoTardio // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ConsorcioCancelamentoTardioIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ConsorcioCancelamentoTardio)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ConsorcioCancelamentoTardio)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ConsorcioCancelamentoTardioIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ConsorcioCancelamentoTardioIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ConsorcioCancelamentoTardio represents a CancelamentoTardio event raised by the Consorcio contract.
type ConsorcioCancelamentoTardio struct {
	Quem     common.Address
	TxIDHash [32]byte
	Motivo   string
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterCancelamentoTardio is a free log retrieval operation binding the contract event 0xcba3a04efaf3c1bbbce1872018205175e331d4dd769a2c440d726719bc62f76e.
//
// Solidity: event CancelamentoTardio(address indexed quem, bytes32 indexed txIDHash, string motivo)
func (_Consorcio *ConsorcioFilterer) FilterCancelamentoTardio(opts *bind.FilterOpts, quem []common.Address, txIDHash [][32]byte) (*ConsorcioCancelamentoTardioIterator, error) {

	var quemRule []interface{}
	for _, quemItem := range quem {
		quemRule = append(quemRule, quemItem)
	}
	var txIDHashRule []interface{}
	for _, txIDHashItem := range txIDHash {
		txIDHashRule = append(txIDHashRule, txIDHashItem)
	}

	logs, sub, err := _Consorcio.contract.FilterLogs(opts, "CancelamentoTardio", quemRule, txIDHashRule)
	if err != nil {
		return nil, err
	}
	return &ConsorcioCancelamentoTardioIterator{contract: _Consorcio.contract, event: "CancelamentoTardio", logs: logs, sub: sub}, nil
}

// WatchCancelamentoTardio is a free log subscription operation binding the contract event 0xcba3a04efaf3c1bbbce1872018205175e331d4dd769a2c440d726719bc62f76e.
//
// Solidity: event CancelamentoTardio(address indexed quem, bytes32 indexed txIDHash, string motivo)
func (_Consorcio *ConsorcioFilterer) WatchCancelamentoTardio(opts *bind.WatchOpts, sink chan<- *ConsorcioCancelamentoTardio, quem []common.Address, txIDHash [][32]byte) (event.Subscription, error) {

	var quemRule []interface{}
	for _, quemItem := range quem {
		quemRule = append(quemRule, quemItem)
	}
	var txIDHashRule []interface{}
	for _, txIDHashItem := range txIDHash {
		txIDHashRule = append(txIDHashRule, txIDHashItem)
	}

	logs, sub, err := _Consorcio.contract.WatchLogs(opts, "CancelamentoTardio", quemRule, txIDHashRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ConsorcioCancelamentoTardio)
				if err := _Consorcio.contract.UnpackLog(event, "CancelamentoTardio", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseCancelamentoTardio is a log parse operation binding the contract event 0xcba3a04efaf3c1bbbce1872018205175e331d4dd769a2c440d726719bc62f76e.
//
// Solidity: event CancelamentoTardio(address indexed quem, bytes32 indexed txIDHash, string motivo)
func (_Consorcio *ConsorcioFilterer) ParseCancelamentoTardio(log types.Log) (*ConsorcioCancelamentoTardio, error) {
	event := new(ConsorcioCancelamentoTardio)
	if err := _Consorcio.contract.UnpackLog(event, "CancelamentoTardio", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ConsorcioCaronaCanceladaIterator is returned from FilterCaronaCancelada and is used to iterate over the raw logs and unpacked data for CaronaCancelada events raised by the Consorcio contract.
type ConsorcioCaronaCanceladaIterator struct {
	Event *ConsorcioCaronaCancelada // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ConsorcioCaronaCanceladaIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ConsorcioCaronaCancelada)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ConsorcioCaronaCancelada)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ConsorcioCaronaCanceladaIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ConsorcioCaronaCanceladaIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ConsorcioCaronaCancelada represents a CaronaCancelada event raised by the Consorcio contract.
type ConsorcioCaronaCancelada struct {
	CaronaIDHash [32]byte
	CaronaID     string
	Motorista    common.Address
	Quando       uint64
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterCaronaCancelada is a free log retrieval operation binding the contract event 0xbfbbd07d7eaae681c1ac173bcbddd45adc4e9987ddbede9e6eb68989fa1abb36.
//
// Solidity: event CaronaCancelada(bytes32 indexed caronaIDHash, string caronaID, address indexed motorista, uint64 quando)
func (_Consorcio *ConsorcioFilterer) FilterCaronaCancelada(opts *bind.FilterOpts, caronaIDHash [][32]byte, motorista []common.Address) (*ConsorcioCaronaCanceladaIterator, error) {

	var caronaIDHashRule []interface{}
	for _, caronaIDHashItem := range caronaIDHash {
		caronaIDHashRule = append(caronaIDHashRule, caronaIDHashItem)
	}

	var motoristaRule []interface{}
	for _, motoristaItem := range motorista {
		motoristaRule = append(motoristaRule, motoristaItem)
	}

	logs, sub, err := _Consorcio.contract.FilterLogs(opts, "CaronaCancelada", caronaIDHashRule, motoristaRule)
	if err != nil {
		return nil, err
	}
	return &ConsorcioCaronaCanceladaIterator{contract: _Consorcio.contract, event: "CaronaCancelada", logs: logs, sub: sub}, nil
}

// WatchCaronaCancelada is a free log subscription operation binding the contract event 0xbfbbd07d7eaae681c1ac173bcbddd45adc4e9987ddbede9e6eb68989fa1abb36.
//
// Solidity: event CaronaCancelada(bytes32 indexed caronaIDHash, string caronaID, address indexed motorista, uint64 quando)
func (_Consorcio *ConsorcioFilterer) WatchCaronaCancelada(opts *bind.WatchOpts, sink chan<- *ConsorcioCaronaCancelada, caronaIDHash [][32]byte, motorista []common.Address) (event.Subscription, error) {

	var caronaIDHashRule []interface{}
	for _, caronaIDHashItem := range caronaIDHash {
		caronaIDHashRule = append(caronaIDHashRule, caronaIDHashItem)
	}

	var motoristaRule []interface{}
	for _, motoristaItem := range motorista {
		motoristaRule = append(motoristaRule, motoristaItem)
	}

	logs, sub, err := _Consorcio.contract.WatchLogs(opts, "CaronaCancelada", caronaIDHashRule, motoristaRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ConsorcioCaronaCancelada)
				if err := _Consorcio.contract.UnpackLog(event, "CaronaCancelada", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseCaronaCancelada is a log parse operation binding the contract event 0xbfbbd07d7eaae681c1ac173bcbddd45adc4e9987ddbede9e6eb68989fa1abb36.
//
// Solidity: event CaronaCancelada(bytes32 indexed caronaIDHash, string caronaID, address indexed motorista, uint64 quando)
func (_Consorcio *ConsorcioFilterer) ParseCaronaCancelada(log types.Log) (*ConsorcioCaronaCancelada, error) {
	event := new(ConsorcioCaronaCancelada)
	if err := _Consorcio.contract.UnpackLog(event, "CaronaCancelada", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ConsorcioConcluidoIterator is returned from FilterConcluido and is used to iterate over the raw logs and unpacked data for Concluido events raised by the Consorcio contract.
type ConsorcioConcluidoIterator struct {
	Event *ConsorcioConcluido // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ConsorcioConcluidoIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ConsorcioConcluido)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ConsorcioConcluido)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ConsorcioConcluidoIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ConsorcioConcluidoIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ConsorcioConcluido represents a Concluido event raised by the Consorcio contract.
type ConsorcioConcluido struct {
	TxIDHash [32]byte
	TxID     string
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterConcluido is a free log retrieval operation binding the contract event 0x3294e87996b2084c133fde5e4103267a346a3c65bb25ad3aa5cb4e0b8d1d5716.
//
// Solidity: event Concluido(bytes32 indexed txIDHash, string txID)
func (_Consorcio *ConsorcioFilterer) FilterConcluido(opts *bind.FilterOpts, txIDHash [][32]byte) (*ConsorcioConcluidoIterator, error) {

	var txIDHashRule []interface{}
	for _, txIDHashItem := range txIDHash {
		txIDHashRule = append(txIDHashRule, txIDHashItem)
	}

	logs, sub, err := _Consorcio.contract.FilterLogs(opts, "Concluido", txIDHashRule)
	if err != nil {
		return nil, err
	}
	return &ConsorcioConcluidoIterator{contract: _Consorcio.contract, event: "Concluido", logs: logs, sub: sub}, nil
}

// WatchConcluido is a free log subscription operation binding the contract event 0x3294e87996b2084c133fde5e4103267a346a3c65bb25ad3aa5cb4e0b8d1d5716.
//
// Solidity: event Concluido(bytes32 indexed txIDHash, string txID)
func (_Consorcio *ConsorcioFilterer) WatchConcluido(opts *bind.WatchOpts, sink chan<- *ConsorcioConcluido, txIDHash [][32]byte) (event.Subscription, error) {

	var txIDHashRule []interface{}
	for _, txIDHashItem := range txIDHash {
		txIDHashRule = append(txIDHashRule, txIDHashItem)
	}

	logs, sub, err := _Consorcio.contract.WatchLogs(opts, "Concluido", txIDHashRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ConsorcioConcluido)
				if err := _Consorcio.contract.UnpackLog(event, "Concluido", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseConcluido is a log parse operation binding the contract event 0x3294e87996b2084c133fde5e4103267a346a3c65bb25ad3aa5cb4e0b8d1d5716.
//
// Solidity: event Concluido(bytes32 indexed txIDHash, string txID)
func (_Consorcio *ConsorcioFilterer) ParseConcluido(log types.Log) (*ConsorcioConcluido, error) {
	event := new(ConsorcioConcluido)
	if err := _Consorcio.contract.UnpackLog(event, "Concluido", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ConsorcioDenunciadoIterator is returned from FilterDenunciado and is used to iterate over the raw logs and unpacked data for Denunciado events raised by the Consorcio contract.
type ConsorcioDenunciadoIterator struct {
	Event *ConsorcioDenunciado // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ConsorcioDenunciadoIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ConsorcioDenunciado)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ConsorcioDenunciado)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ConsorcioDenunciadoIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ConsorcioDenunciadoIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ConsorcioDenunciado represents a Denunciado event raised by the Consorcio contract.
type ConsorcioDenunciado struct {
	TxIDHash [32]byte
	TxID     string
	Autor    common.Address
	Alvo     common.Address
	Motivo   uint8
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterDenunciado is a free log retrieval operation binding the contract event 0xd53abe7c40ab441eb62dd4ea6fac47810433740067810fdf95b9220cfb5d9e75.
//
// Solidity: event Denunciado(bytes32 indexed txIDHash, string txID, address indexed autor, address indexed alvo, uint8 motivo)
func (_Consorcio *ConsorcioFilterer) FilterDenunciado(opts *bind.FilterOpts, txIDHash [][32]byte, autor []common.Address, alvo []common.Address) (*ConsorcioDenunciadoIterator, error) {

	var txIDHashRule []interface{}
	for _, txIDHashItem := range txIDHash {
		txIDHashRule = append(txIDHashRule, txIDHashItem)
	}

	var autorRule []interface{}
	for _, autorItem := range autor {
		autorRule = append(autorRule, autorItem)
	}
	var alvoRule []interface{}
	for _, alvoItem := range alvo {
		alvoRule = append(alvoRule, alvoItem)
	}

	logs, sub, err := _Consorcio.contract.FilterLogs(opts, "Denunciado", txIDHashRule, autorRule, alvoRule)
	if err != nil {
		return nil, err
	}
	return &ConsorcioDenunciadoIterator{contract: _Consorcio.contract, event: "Denunciado", logs: logs, sub: sub}, nil
}

// WatchDenunciado is a free log subscription operation binding the contract event 0xd53abe7c40ab441eb62dd4ea6fac47810433740067810fdf95b9220cfb5d9e75.
//
// Solidity: event Denunciado(bytes32 indexed txIDHash, string txID, address indexed autor, address indexed alvo, uint8 motivo)
func (_Consorcio *ConsorcioFilterer) WatchDenunciado(opts *bind.WatchOpts, sink chan<- *ConsorcioDenunciado, txIDHash [][32]byte, autor []common.Address, alvo []common.Address) (event.Subscription, error) {

	var txIDHashRule []interface{}
	for _, txIDHashItem := range txIDHash {
		txIDHashRule = append(txIDHashRule, txIDHashItem)
	}

	var autorRule []interface{}
	for _, autorItem := range autor {
		autorRule = append(autorRule, autorItem)
	}
	var alvoRule []interface{}
	for _, alvoItem := range alvo {
		alvoRule = append(alvoRule, alvoItem)
	}

	logs, sub, err := _Consorcio.contract.WatchLogs(opts, "Denunciado", txIDHashRule, autorRule, alvoRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ConsorcioDenunciado)
				if err := _Consorcio.contract.UnpackLog(event, "Denunciado", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseDenunciado is a log parse operation binding the contract event 0xd53abe7c40ab441eb62dd4ea6fac47810433740067810fdf95b9220cfb5d9e75.
//
// Solidity: event Denunciado(bytes32 indexed txIDHash, string txID, address indexed autor, address indexed alvo, uint8 motivo)
func (_Consorcio *ConsorcioFilterer) ParseDenunciado(log types.Log) (*ConsorcioDenunciado, error) {
	event := new(ConsorcioDenunciado)
	if err := _Consorcio.contract.UnpackLog(event, "Denunciado", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ConsorcioEmitidoIterator is returned from FilterEmitido and is used to iterate over the raw logs and unpacked data for Emitido events raised by the Consorcio contract.
type ConsorcioEmitidoIterator struct {
	Event *ConsorcioEmitido // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ConsorcioEmitidoIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ConsorcioEmitido)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ConsorcioEmitido)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ConsorcioEmitidoIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ConsorcioEmitidoIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ConsorcioEmitido represents a Emitido event raised by the Consorcio contract.
type ConsorcioEmitido struct {
	Usuario common.Address
	Empresa string
	Valor   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterEmitido is a free log retrieval operation binding the contract event 0x37343920d371d89c6848c919c6d012621c0a016286a95213e5247e8391543d86.
//
// Solidity: event Emitido(address indexed usuario, string empresa, uint256 valor)
func (_Consorcio *ConsorcioFilterer) FilterEmitido(opts *bind.FilterOpts, usuario []common.Address) (*ConsorcioEmitidoIterator, error) {

	var usuarioRule []interface{}
	for _, usuarioItem := range usuario {
		usuarioRule = append(usuarioRule, usuarioItem)
	}

	logs, sub, err := _Consorcio.contract.FilterLogs(opts, "Emitido", usuarioRule)
	if err != nil {
		return nil, err
	}
	return &ConsorcioEmitidoIterator{contract: _Consorcio.contract, event: "Emitido", logs: logs, sub: sub}, nil
}

// WatchEmitido is a free log subscription operation binding the contract event 0x37343920d371d89c6848c919c6d012621c0a016286a95213e5247e8391543d86.
//
// Solidity: event Emitido(address indexed usuario, string empresa, uint256 valor)
func (_Consorcio *ConsorcioFilterer) WatchEmitido(opts *bind.WatchOpts, sink chan<- *ConsorcioEmitido, usuario []common.Address) (event.Subscription, error) {

	var usuarioRule []interface{}
	for _, usuarioItem := range usuario {
		usuarioRule = append(usuarioRule, usuarioItem)
	}

	logs, sub, err := _Consorcio.contract.WatchLogs(opts, "Emitido", usuarioRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ConsorcioEmitido)
				if err := _Consorcio.contract.UnpackLog(event, "Emitido", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseEmitido is a log parse operation binding the contract event 0x37343920d371d89c6848c919c6d012621c0a016286a95213e5247e8391543d86.
//
// Solidity: event Emitido(address indexed usuario, string empresa, uint256 valor)
func (_Consorcio *ConsorcioFilterer) ParseEmitido(log types.Log) (*ConsorcioEmitido, error) {
	event := new(ConsorcioEmitido)
	if err := _Consorcio.contract.UnpackLog(event, "Emitido", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ConsorcioEstornadoIterator is returned from FilterEstornado and is used to iterate over the raw logs and unpacked data for Estornado events raised by the Consorcio contract.
type ConsorcioEstornadoIterator struct {
	Event *ConsorcioEstornado // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ConsorcioEstornadoIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ConsorcioEstornado)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ConsorcioEstornado)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ConsorcioEstornadoIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ConsorcioEstornadoIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ConsorcioEstornado represents a Estornado event raised by the Consorcio contract.
type ConsorcioEstornado struct {
	PedidoID   [32]byte
	Passageiro common.Address
	Valor      *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterEstornado is a free log retrieval operation binding the contract event 0xb09c3336825773071459dc411467562d65f55cce642ccabec28cf73db9dd6791.
//
// Solidity: event Estornado(bytes32 indexed pedidoID, address indexed passageiro, uint256 valor)
func (_Consorcio *ConsorcioFilterer) FilterEstornado(opts *bind.FilterOpts, pedidoID [][32]byte, passageiro []common.Address) (*ConsorcioEstornadoIterator, error) {

	var pedidoIDRule []interface{}
	for _, pedidoIDItem := range pedidoID {
		pedidoIDRule = append(pedidoIDRule, pedidoIDItem)
	}
	var passageiroRule []interface{}
	for _, passageiroItem := range passageiro {
		passageiroRule = append(passageiroRule, passageiroItem)
	}

	logs, sub, err := _Consorcio.contract.FilterLogs(opts, "Estornado", pedidoIDRule, passageiroRule)
	if err != nil {
		return nil, err
	}
	return &ConsorcioEstornadoIterator{contract: _Consorcio.contract, event: "Estornado", logs: logs, sub: sub}, nil
}

// WatchEstornado is a free log subscription operation binding the contract event 0xb09c3336825773071459dc411467562d65f55cce642ccabec28cf73db9dd6791.
//
// Solidity: event Estornado(bytes32 indexed pedidoID, address indexed passageiro, uint256 valor)
func (_Consorcio *ConsorcioFilterer) WatchEstornado(opts *bind.WatchOpts, sink chan<- *ConsorcioEstornado, pedidoID [][32]byte, passageiro []common.Address) (event.Subscription, error) {

	var pedidoIDRule []interface{}
	for _, pedidoIDItem := range pedidoID {
		pedidoIDRule = append(pedidoIDRule, pedidoIDItem)
	}
	var passageiroRule []interface{}
	for _, passageiroItem := range passageiro {
		passageiroRule = append(passageiroRule, passageiroItem)
	}

	logs, sub, err := _Consorcio.contract.WatchLogs(opts, "Estornado", pedidoIDRule, passageiroRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ConsorcioEstornado)
				if err := _Consorcio.contract.UnpackLog(event, "Estornado", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseEstornado is a log parse operation binding the contract event 0xb09c3336825773071459dc411467562d65f55cce642ccabec28cf73db9dd6791.
//
// Solidity: event Estornado(bytes32 indexed pedidoID, address indexed passageiro, uint256 valor)
func (_Consorcio *ConsorcioFilterer) ParseEstornado(log types.Log) (*ConsorcioEstornado, error) {
	event := new(ConsorcioEstornado)
	if err := _Consorcio.contract.UnpackLog(event, "Estornado", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ConsorcioPagoIterator is returned from FilterPago and is used to iterate over the raw logs and unpacked data for Pago events raised by the Consorcio contract.
type ConsorcioPagoIterator struct {
	Event *ConsorcioPago // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ConsorcioPagoIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ConsorcioPago)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ConsorcioPago)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ConsorcioPagoIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ConsorcioPagoIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ConsorcioPago represents a Pago event raised by the Consorcio contract.
type ConsorcioPago struct {
	TxIDHash  [32]byte
	TxID      string
	Motorista common.Address
	Empresa   string
	Valor     *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterPago is a free log retrieval operation binding the contract event 0xf298bfc4e3d33f11204d56445148624a394fdc4678bc46167dd42c2ead6d8075.
//
// Solidity: event Pago(bytes32 indexed txIDHash, string txID, address indexed motorista, string empresa, uint256 valor)
func (_Consorcio *ConsorcioFilterer) FilterPago(opts *bind.FilterOpts, txIDHash [][32]byte, motorista []common.Address) (*ConsorcioPagoIterator, error) {

	var txIDHashRule []interface{}
	for _, txIDHashItem := range txIDHash {
		txIDHashRule = append(txIDHashRule, txIDHashItem)
	}

	var motoristaRule []interface{}
	for _, motoristaItem := range motorista {
		motoristaRule = append(motoristaRule, motoristaItem)
	}

	logs, sub, err := _Consorcio.contract.FilterLogs(opts, "Pago", txIDHashRule, motoristaRule)
	if err != nil {
		return nil, err
	}
	return &ConsorcioPagoIterator{contract: _Consorcio.contract, event: "Pago", logs: logs, sub: sub}, nil
}

// WatchPago is a free log subscription operation binding the contract event 0xf298bfc4e3d33f11204d56445148624a394fdc4678bc46167dd42c2ead6d8075.
//
// Solidity: event Pago(bytes32 indexed txIDHash, string txID, address indexed motorista, string empresa, uint256 valor)
func (_Consorcio *ConsorcioFilterer) WatchPago(opts *bind.WatchOpts, sink chan<- *ConsorcioPago, txIDHash [][32]byte, motorista []common.Address) (event.Subscription, error) {

	var txIDHashRule []interface{}
	for _, txIDHashItem := range txIDHash {
		txIDHashRule = append(txIDHashRule, txIDHashItem)
	}

	var motoristaRule []interface{}
	for _, motoristaItem := range motorista {
		motoristaRule = append(motoristaRule, motoristaItem)
	}

	logs, sub, err := _Consorcio.contract.WatchLogs(opts, "Pago", txIDHashRule, motoristaRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ConsorcioPago)
				if err := _Consorcio.contract.UnpackLog(event, "Pago", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParsePago is a log parse operation binding the contract event 0xf298bfc4e3d33f11204d56445148624a394fdc4678bc46167dd42c2ead6d8075.
//
// Solidity: event Pago(bytes32 indexed txIDHash, string txID, address indexed motorista, string empresa, uint256 valor)
func (_Consorcio *ConsorcioFilterer) ParsePago(log types.Log) (*ConsorcioPago, error) {
	event := new(ConsorcioPago)
	if err := _Consorcio.contract.UnpackLog(event, "Pago", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ConsorcioTransferidoIterator is returned from FilterTransferido and is used to iterate over the raw logs and unpacked data for Transferido events raised by the Consorcio contract.
type ConsorcioTransferidoIterator struct {
	Event *ConsorcioTransferido // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ConsorcioTransferidoIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ConsorcioTransferido)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ConsorcioTransferido)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ConsorcioTransferidoIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ConsorcioTransferidoIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ConsorcioTransferido represents a Transferido event raised by the Consorcio contract.
type ConsorcioTransferido struct {
	De    common.Address
	Para  common.Address
	Valor *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransferido is a free log retrieval operation binding the contract event 0x3f2cb24dbe0b1e81bc6b43eea88561d8d23fac7cacfe5974c187d9902d693f7a.
//
// Solidity: event Transferido(address indexed de, address indexed para, uint256 valor)
func (_Consorcio *ConsorcioFilterer) FilterTransferido(opts *bind.FilterOpts, de []common.Address, para []common.Address) (*ConsorcioTransferidoIterator, error) {

	var deRule []interface{}
	for _, deItem := range de {
		deRule = append(deRule, deItem)
	}
	var paraRule []interface{}
	for _, paraItem := range para {
		paraRule = append(paraRule, paraItem)
	}

	logs, sub, err := _Consorcio.contract.FilterLogs(opts, "Transferido", deRule, paraRule)
	if err != nil {
		return nil, err
	}
	return &ConsorcioTransferidoIterator{contract: _Consorcio.contract, event: "Transferido", logs: logs, sub: sub}, nil
}

// WatchTransferido is a free log subscription operation binding the contract event 0x3f2cb24dbe0b1e81bc6b43eea88561d8d23fac7cacfe5974c187d9902d693f7a.
//
// Solidity: event Transferido(address indexed de, address indexed para, uint256 valor)
func (_Consorcio *ConsorcioFilterer) WatchTransferido(opts *bind.WatchOpts, sink chan<- *ConsorcioTransferido, de []common.Address, para []common.Address) (event.Subscription, error) {

	var deRule []interface{}
	for _, deItem := range de {
		deRule = append(deRule, deItem)
	}
	var paraRule []interface{}
	for _, paraItem := range para {
		paraRule = append(paraRule, paraItem)
	}

	logs, sub, err := _Consorcio.contract.WatchLogs(opts, "Transferido", deRule, paraRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ConsorcioTransferido)
				if err := _Consorcio.contract.UnpackLog(event, "Transferido", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseTransferido is a log parse operation binding the contract event 0x3f2cb24dbe0b1e81bc6b43eea88561d8d23fac7cacfe5974c187d9902d693f7a.
//
// Solidity: event Transferido(address indexed de, address indexed para, uint256 valor)
func (_Consorcio *ConsorcioFilterer) ParseTransferido(log types.Log) (*ConsorcioTransferido, error) {
	event := new(ConsorcioTransferido)
	if err := _Consorcio.contract.UnpackLog(event, "Transferido", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ConsorcioUsuarioMigradoIterator is returned from FilterUsuarioMigrado and is used to iterate over the raw logs and unpacked data for UsuarioMigrado events raised by the Consorcio contract.
type ConsorcioUsuarioMigradoIterator struct {
	Event *ConsorcioUsuarioMigrado // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ConsorcioUsuarioMigradoIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ConsorcioUsuarioMigrado)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ConsorcioUsuarioMigrado)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ConsorcioUsuarioMigradoIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ConsorcioUsuarioMigradoIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ConsorcioUsuarioMigrado represents a UsuarioMigrado event raised by the Consorcio contract.
type ConsorcioUsuarioMigrado struct {
	Usuario     common.Address
	NovaEmpresa string
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterUsuarioMigrado is a free log retrieval operation binding the contract event 0xefe97c16ef40aa1c1574ac32d4192c6f99ff2b4f4cf9f6903ff60f4cb67a6bee.
//
// Solidity: event UsuarioMigrado(address indexed usuario, string novaEmpresa)
func (_Consorcio *ConsorcioFilterer) FilterUsuarioMigrado(opts *bind.FilterOpts, usuario []common.Address) (*ConsorcioUsuarioMigradoIterator, error) {

	var usuarioRule []interface{}
	for _, usuarioItem := range usuario {
		usuarioRule = append(usuarioRule, usuarioItem)
	}

	logs, sub, err := _Consorcio.contract.FilterLogs(opts, "UsuarioMigrado", usuarioRule)
	if err != nil {
		return nil, err
	}
	return &ConsorcioUsuarioMigradoIterator{contract: _Consorcio.contract, event: "UsuarioMigrado", logs: logs, sub: sub}, nil
}

// WatchUsuarioMigrado is a free log subscription operation binding the contract event 0xefe97c16ef40aa1c1574ac32d4192c6f99ff2b4f4cf9f6903ff60f4cb67a6bee.
//
// Solidity: event UsuarioMigrado(address indexed usuario, string novaEmpresa)
func (_Consorcio *ConsorcioFilterer) WatchUsuarioMigrado(opts *bind.WatchOpts, sink chan<- *ConsorcioUsuarioMigrado, usuario []common.Address) (event.Subscription, error) {

	var usuarioRule []interface{}
	for _, usuarioItem := range usuario {
		usuarioRule = append(usuarioRule, usuarioItem)
	}

	logs, sub, err := _Consorcio.contract.WatchLogs(opts, "UsuarioMigrado", usuarioRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ConsorcioUsuarioMigrado)
				if err := _Consorcio.contract.UnpackLog(event, "UsuarioMigrado", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUsuarioMigrado is a log parse operation binding the contract event 0xefe97c16ef40aa1c1574ac32d4192c6f99ff2b4f4cf9f6903ff60f4cb67a6bee.
//
// Solidity: event UsuarioMigrado(address indexed usuario, string novaEmpresa)
func (_Consorcio *ConsorcioFilterer) ParseUsuarioMigrado(log types.Log) (*ConsorcioUsuarioMigrado, error) {
	event := new(ConsorcioUsuarioMigrado)
	if err := _Consorcio.contract.UnpackLog(event, "UsuarioMigrado", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ConsorcioUsuarioRegistradoIterator is returned from FilterUsuarioRegistrado and is used to iterate over the raw logs and unpacked data for UsuarioRegistrado events raised by the Consorcio contract.
type ConsorcioUsuarioRegistradoIterator struct {
	Event *ConsorcioUsuarioRegistrado // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ConsorcioUsuarioRegistradoIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ConsorcioUsuarioRegistrado)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ConsorcioUsuarioRegistrado)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ConsorcioUsuarioRegistradoIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ConsorcioUsuarioRegistradoIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ConsorcioUsuarioRegistrado represents a UsuarioRegistrado event raised by the Consorcio contract.
type ConsorcioUsuarioRegistrado struct {
	Usuario        common.Address
	Empresa        string
	HashIdentidade [32]byte
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterUsuarioRegistrado is a free log retrieval operation binding the contract event 0x6f7b675e3c1dbd7c261d71b38bdb82cf6e76f9880d24fa25ce5d08c6569865e7.
//
// Solidity: event UsuarioRegistrado(address indexed usuario, string empresa, bytes32 indexed hashIdentidade)
func (_Consorcio *ConsorcioFilterer) FilterUsuarioRegistrado(opts *bind.FilterOpts, usuario []common.Address, hashIdentidade [][32]byte) (*ConsorcioUsuarioRegistradoIterator, error) {

	var usuarioRule []interface{}
	for _, usuarioItem := range usuario {
		usuarioRule = append(usuarioRule, usuarioItem)
	}

	var hashIdentidadeRule []interface{}
	for _, hashIdentidadeItem := range hashIdentidade {
		hashIdentidadeRule = append(hashIdentidadeRule, hashIdentidadeItem)
	}

	logs, sub, err := _Consorcio.contract.FilterLogs(opts, "UsuarioRegistrado", usuarioRule, hashIdentidadeRule)
	if err != nil {
		return nil, err
	}
	return &ConsorcioUsuarioRegistradoIterator{contract: _Consorcio.contract, event: "UsuarioRegistrado", logs: logs, sub: sub}, nil
}

// WatchUsuarioRegistrado is a free log subscription operation binding the contract event 0x6f7b675e3c1dbd7c261d71b38bdb82cf6e76f9880d24fa25ce5d08c6569865e7.
//
// Solidity: event UsuarioRegistrado(address indexed usuario, string empresa, bytes32 indexed hashIdentidade)
func (_Consorcio *ConsorcioFilterer) WatchUsuarioRegistrado(opts *bind.WatchOpts, sink chan<- *ConsorcioUsuarioRegistrado, usuario []common.Address, hashIdentidade [][32]byte) (event.Subscription, error) {

	var usuarioRule []interface{}
	for _, usuarioItem := range usuario {
		usuarioRule = append(usuarioRule, usuarioItem)
	}

	var hashIdentidadeRule []interface{}
	for _, hashIdentidadeItem := range hashIdentidade {
		hashIdentidadeRule = append(hashIdentidadeRule, hashIdentidadeItem)
	}

	logs, sub, err := _Consorcio.contract.WatchLogs(opts, "UsuarioRegistrado", usuarioRule, hashIdentidadeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ConsorcioUsuarioRegistrado)
				if err := _Consorcio.contract.UnpackLog(event, "UsuarioRegistrado", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUsuarioRegistrado is a log parse operation binding the contract event 0x6f7b675e3c1dbd7c261d71b38bdb82cf6e76f9880d24fa25ce5d08c6569865e7.
//
// Solidity: event UsuarioRegistrado(address indexed usuario, string empresa, bytes32 indexed hashIdentidade)
func (_Consorcio *ConsorcioFilterer) ParseUsuarioRegistrado(log types.Log) (*ConsorcioUsuarioRegistrado, error) {
	event := new(ConsorcioUsuarioRegistrado)
	if err := _Consorcio.contract.UnpackLog(event, "UsuarioRegistrado", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ConsorcioVetadoIterator is returned from FilterVetado and is used to iterate over the raw logs and unpacked data for Vetado events raised by the Consorcio contract.
type ConsorcioVetadoIterator struct {
	Event *ConsorcioVetado // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ConsorcioVetadoIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ConsorcioVetado)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ConsorcioVetado)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ConsorcioVetadoIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ConsorcioVetadoIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ConsorcioVetado represents a Vetado event raised by the Consorcio contract.
type ConsorcioVetado struct {
	PedidoID [32]byte
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterVetado is a free log retrieval operation binding the contract event 0x26d6a085e432bea8e97dad2460c9848f14a74d4c95bb847c70b331124298b680.
//
// Solidity: event Vetado(bytes32 indexed pedidoID)
func (_Consorcio *ConsorcioFilterer) FilterVetado(opts *bind.FilterOpts, pedidoID [][32]byte) (*ConsorcioVetadoIterator, error) {

	var pedidoIDRule []interface{}
	for _, pedidoIDItem := range pedidoID {
		pedidoIDRule = append(pedidoIDRule, pedidoIDItem)
	}

	logs, sub, err := _Consorcio.contract.FilterLogs(opts, "Vetado", pedidoIDRule)
	if err != nil {
		return nil, err
	}
	return &ConsorcioVetadoIterator{contract: _Consorcio.contract, event: "Vetado", logs: logs, sub: sub}, nil
}

// WatchVetado is a free log subscription operation binding the contract event 0x26d6a085e432bea8e97dad2460c9848f14a74d4c95bb847c70b331124298b680.
//
// Solidity: event Vetado(bytes32 indexed pedidoID)
func (_Consorcio *ConsorcioFilterer) WatchVetado(opts *bind.WatchOpts, sink chan<- *ConsorcioVetado, pedidoID [][32]byte) (event.Subscription, error) {

	var pedidoIDRule []interface{}
	for _, pedidoIDItem := range pedidoID {
		pedidoIDRule = append(pedidoIDRule, pedidoIDItem)
	}

	logs, sub, err := _Consorcio.contract.WatchLogs(opts, "Vetado", pedidoIDRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ConsorcioVetado)
				if err := _Consorcio.contract.UnpackLog(event, "Vetado", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseVetado is a log parse operation binding the contract event 0x26d6a085e432bea8e97dad2460c9848f14a74d4c95bb847c70b331124298b680.
//
// Solidity: event Vetado(bytes32 indexed pedidoID)
func (_Consorcio *ConsorcioFilterer) ParseVetado(log types.Log) (*ConsorcioVetado, error) {
	event := new(ConsorcioVetado)
	if err := _Consorcio.contract.UnpackLog(event, "Vetado", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ConsorcioViagemCanceladaIterator is returned from FilterViagemCancelada and is used to iterate over the raw logs and unpacked data for ViagemCancelada events raised by the Consorcio contract.
type ConsorcioViagemCanceladaIterator struct {
	Event *ConsorcioViagemCancelada // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ConsorcioViagemCanceladaIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ConsorcioViagemCancelada)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ConsorcioViagemCancelada)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ConsorcioViagemCanceladaIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ConsorcioViagemCanceladaIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ConsorcioViagemCancelada represents a ViagemCancelada event raised by the Consorcio contract.
type ConsorcioViagemCancelada struct {
	TxIDHash [32]byte
	TxID     string
	Motivo   string
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterViagemCancelada is a free log retrieval operation binding the contract event 0x4f9dc3134cccf334a26643ad74367ad5ee2fda26655d0dd61ca42bb737727cc1.
//
// Solidity: event ViagemCancelada(bytes32 indexed txIDHash, string txID, string motivo)
func (_Consorcio *ConsorcioFilterer) FilterViagemCancelada(opts *bind.FilterOpts, txIDHash [][32]byte) (*ConsorcioViagemCanceladaIterator, error) {

	var txIDHashRule []interface{}
	for _, txIDHashItem := range txIDHash {
		txIDHashRule = append(txIDHashRule, txIDHashItem)
	}

	logs, sub, err := _Consorcio.contract.FilterLogs(opts, "ViagemCancelada", txIDHashRule)
	if err != nil {
		return nil, err
	}
	return &ConsorcioViagemCanceladaIterator{contract: _Consorcio.contract, event: "ViagemCancelada", logs: logs, sub: sub}, nil
}

// WatchViagemCancelada is a free log subscription operation binding the contract event 0x4f9dc3134cccf334a26643ad74367ad5ee2fda26655d0dd61ca42bb737727cc1.
//
// Solidity: event ViagemCancelada(bytes32 indexed txIDHash, string txID, string motivo)
func (_Consorcio *ConsorcioFilterer) WatchViagemCancelada(opts *bind.WatchOpts, sink chan<- *ConsorcioViagemCancelada, txIDHash [][32]byte) (event.Subscription, error) {

	var txIDHashRule []interface{}
	for _, txIDHashItem := range txIDHash {
		txIDHashRule = append(txIDHashRule, txIDHashItem)
	}

	logs, sub, err := _Consorcio.contract.WatchLogs(opts, "ViagemCancelada", txIDHashRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ConsorcioViagemCancelada)
				if err := _Consorcio.contract.UnpackLog(event, "ViagemCancelada", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseViagemCancelada is a log parse operation binding the contract event 0x4f9dc3134cccf334a26643ad74367ad5ee2fda26655d0dd61ca42bb737727cc1.
//
// Solidity: event ViagemCancelada(bytes32 indexed txIDHash, string txID, string motivo)
func (_Consorcio *ConsorcioFilterer) ParseViagemCancelada(log types.Log) (*ConsorcioViagemCancelada, error) {
	event := new(ConsorcioViagemCancelada)
	if err := _Consorcio.contract.UnpackLog(event, "ViagemCancelada", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ConsorcioVinculadoIterator is returned from FilterVinculado and is used to iterate over the raw logs and unpacked data for Vinculado events raised by the Consorcio contract.
type ConsorcioVinculadoIterator struct {
	Event *ConsorcioVinculado // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ConsorcioVinculadoIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ConsorcioVinculado)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ConsorcioVinculado)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ConsorcioVinculadoIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ConsorcioVinculadoIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ConsorcioVinculado represents a Vinculado event raised by the Consorcio contract.
type ConsorcioVinculado struct {
	PedidoID [32]byte
	TxIDHash [32]byte
	TxID     string
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterVinculado is a free log retrieval operation binding the contract event 0x919c567a40ffc8f6b209604f0b36e975296179a4c31a34b84f35fd7cfef11df7.
//
// Solidity: event Vinculado(bytes32 indexed pedidoID, bytes32 indexed txIDHash, string txID)
func (_Consorcio *ConsorcioFilterer) FilterVinculado(opts *bind.FilterOpts, pedidoID [][32]byte, txIDHash [][32]byte) (*ConsorcioVinculadoIterator, error) {

	var pedidoIDRule []interface{}
	for _, pedidoIDItem := range pedidoID {
		pedidoIDRule = append(pedidoIDRule, pedidoIDItem)
	}
	var txIDHashRule []interface{}
	for _, txIDHashItem := range txIDHash {
		txIDHashRule = append(txIDHashRule, txIDHashItem)
	}

	logs, sub, err := _Consorcio.contract.FilterLogs(opts, "Vinculado", pedidoIDRule, txIDHashRule)
	if err != nil {
		return nil, err
	}
	return &ConsorcioVinculadoIterator{contract: _Consorcio.contract, event: "Vinculado", logs: logs, sub: sub}, nil
}

// WatchVinculado is a free log subscription operation binding the contract event 0x919c567a40ffc8f6b209604f0b36e975296179a4c31a34b84f35fd7cfef11df7.
//
// Solidity: event Vinculado(bytes32 indexed pedidoID, bytes32 indexed txIDHash, string txID)
func (_Consorcio *ConsorcioFilterer) WatchVinculado(opts *bind.WatchOpts, sink chan<- *ConsorcioVinculado, pedidoID [][32]byte, txIDHash [][32]byte) (event.Subscription, error) {

	var pedidoIDRule []interface{}
	for _, pedidoIDItem := range pedidoID {
		pedidoIDRule = append(pedidoIDRule, pedidoIDItem)
	}
	var txIDHashRule []interface{}
	for _, txIDHashItem := range txIDHash {
		txIDHashRule = append(txIDHashRule, txIDHashItem)
	}

	logs, sub, err := _Consorcio.contract.WatchLogs(opts, "Vinculado", pedidoIDRule, txIDHashRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ConsorcioVinculado)
				if err := _Consorcio.contract.UnpackLog(event, "Vinculado", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseVinculado is a log parse operation binding the contract event 0x919c567a40ffc8f6b209604f0b36e975296179a4c31a34b84f35fd7cfef11df7.
//
// Solidity: event Vinculado(bytes32 indexed pedidoID, bytes32 indexed txIDHash, string txID)
func (_Consorcio *ConsorcioFilterer) ParseVinculado(log types.Log) (*ConsorcioVinculado, error) {
	event := new(ConsorcioVinculado)
	if err := _Consorcio.contract.UnpackLog(event, "Vinculado", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
