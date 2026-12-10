// Comando vjdemodenuncia registra uma denúncia (DENUNCIAR, seção 11.2 do
// PROJETO_P3.md) sem passar pelo CLI interativo. DENUNCIAR não tem item de
// menu em cmd/passageiro nem cmd/motorista — corte de escopo documentado na
// seção 14 do PROJETO_P3.md — mas internal/cliente.Conexao.Denunciar e
// internal/carteira.DigestDenunciar já existem por inteiro, porque o
// servidor os usa (internal/servidor/carteira.go). Este comando só liga os
// dois, para a preparação de um roteiro de demonstração poder deixar o
// contador "Denúncias" preenchido antes da plateia chegar, sem reabrir a
// decisão de cortar a operação do CLI.
//
// Fala com o servidor de verdade, pela mesma conexão TCP e com a mesma
// carteira que o autor já usa no CLI (D47: a chave nunca sai do cliente) —
// nunca gera chave nova e nunca fala direto com o ledger.
package main

import (
	"flag"
	"fmt"
	"log"
	"math/big"

	"github.com/ethereum/go-ethereum/common"

	"vaijunto/internal/carteira"
	"vaijunto/internal/cliente"
)

func main() {
	empresa := flag.String("empresa", "", "empresa do autor (para o digest de assinatura)")
	usuario := flag.String("usuario", "", "usuário de sessão do autor")
	senha := flag.String("senha", "", "senha de sessão do autor")
	caminhoCarteira := flag.String("carteira", "", "caminho do keystore do autor; vazio usa ~/.vaijunto/carteiras/<empresa>-<usuario>.json")
	senhaCarteira := flag.String("senha-carteira", "", "senha do keystore do autor")
	reservaID := flag.String("reserva", "", "reserva (txID) da viagem já concluída que liga autor e alvo")
	alvoTexto := flag.String("alvo", "", "endereço (0x...) do participante denunciado")
	motivo := flag.Int("motivo", 1, "código do motivo, livre (seção 11.2 do PROJETO_P3.md não define uma enumeração)")
	flag.Parse()

	if *empresa == "" || *usuario == "" || *senha == "" || *senhaCarteira == "" || *reservaID == "" || *alvoTexto == "" {
		log.Fatal("vjdemodenuncia: --empresa, --usuario, --senha, --senha-carteira, --reserva e --alvo são obrigatórias")
	}
	if *motivo < 0 || *motivo > 255 {
		log.Fatalf("vjdemodenuncia: --motivo precisa estar entre 0 e 255")
	}
	alvo, err := carteira.DecodificarEndereco(*alvoTexto)
	if err != nil {
		log.Fatalf("vjdemodenuncia: --alvo %q não é um endereço válido: %v", *alvoTexto, err)
	}

	conexao, err := cliente.Conectar(cliente.EnderecoDoServidor())
	if err != nil {
		log.Fatalf("vjdemodenuncia: conectar: %v", err)
	}
	defer conexao.Fechar()

	login, err := conexao.Login(*usuario, *senha)
	if err != nil {
		log.Fatalf("vjdemodenuncia: login de %s: %v", *usuario, err)
	}
	if login.Ledger == nil {
		log.Fatal("vjdemodenuncia: servidor sem --ledger ligado")
	}

	caminho := *caminhoCarteira
	if caminho == "" {
		caminho, err = cliente.CaminhoCarteiraPadrao(*empresa, login.Usuario)
		if err != nil {
			log.Fatalf("vjdemodenuncia: caminho padrão da carteira: %v", err)
		}
	}
	chave, err := carteira.Abrir(caminho, *senhaCarteira)
	if err != nil {
		log.Fatalf("vjdemodenuncia: abrir carteira em %s: %v", caminho, err)
	}

	chainID := big.NewInt(login.Ledger.ChainID)
	contrato := common.HexToAddress(login.Ledger.Contrato)
	digest, err := carteira.DigestDenunciar(chainID, contrato, *reservaID, alvo, uint8(*motivo))
	if err != nil {
		log.Fatalf("vjdemodenuncia: DigestDenunciar: %v", err)
	}
	assinatura, err := carteira.Assinar(chave, digest)
	if err != nil {
		log.Fatalf("vjdemodenuncia: assinar: %v", err)
	}

	if err := conexao.Denunciar(*reservaID, alvo.Hex(), *motivo, carteira.CodificarAssinatura(assinatura)); err != nil {
		log.Fatalf("vjdemodenuncia: Denunciar: %v", err)
	}
	fmt.Printf("denuncia registrada: reserva=%s autor=%s alvo=%s motivo=%d\n", *reservaID, login.Endereco, alvo.Hex(), *motivo)
}
