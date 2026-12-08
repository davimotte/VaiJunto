// Package carteira guarda a chave privada do usuário num keystore cifrado e
// calcula o hash (digest) de cada mensagem assinada da seção 5.5 do
// PROJETO_P3.md. É a única implementação Go desses digests (regra 11 do
// CLAUDE.md); o teste TL-1, em internal/ledger, confere que ela produz o
// mesmo hash que o contrato.
//
// D47: a chave privada do usuário nunca sai deste pacote para a rede — quem
// o usa (os CLIs e o servidor, só para a verificação de posse) fica com o
// dever de não transmiti-la.
package carteira

import "errors"

// Erros de domínio deste pacote. A tradução para código de protocolo fica na
// borda (regra de convenções do P2), nunca aqui.
var (
	// ErrSenhaInvalida: a senha informada não abre o keystore.
	ErrSenhaInvalida = errors.New("carteira: senha invalida")
	// ErrAssinaturaMalformada: a assinatura não tem os 65 bytes esperados,
	// ou o byte de recuperação (v) não é 27 nem 28.
	ErrAssinaturaMalformada = errors.New("carteira: assinatura malformada")
)
