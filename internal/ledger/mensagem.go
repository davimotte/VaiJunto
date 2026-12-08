package ledger

import (
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// ethereumCallMsg reconstrói a chamada `eth_call` equivalente a uma
// transação já assinada, para o replay de motivoDaReversao.
func ethereumCallMsg(de common.Address, tx *types.Transaction) ethereum.CallMsg {
	return ethereum.CallMsg{
		From:  de,
		To:    tx.To(),
		Gas:   tx.Gas(),
		Value: tx.Value(),
		Data:  tx.Data(),
	}
}
