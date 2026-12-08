package servidor

import (
	"fmt"

	"github.com/ethereum/go-ethereum/common"
)

// hexParaBytes32 decodifica um hash hex ("0x" + 64 algarismos) do protocolo
// para o formato que o ledger espera (pedidoID, D50). common.HexToHash nunca
// falha por si só — ela aceita qualquer string e preenche com zeros à
// esquerda —, e é por isso que o tamanho é conferido antes: um texto maior
// ou menor que 66 caracteres seria silenciosamente truncado ou preenchido,
// virando um pedido_id diferente do que o cliente quis dizer.
func hexParaBytes32(texto string) ([32]byte, error) {
	if len(texto) != 66 || texto[:2] != "0x" {
		return [32]byte{}, fmt.Errorf("servidor: hash malformado: %q", texto)
	}
	return [32]byte(common.HexToHash(texto)), nil
}
