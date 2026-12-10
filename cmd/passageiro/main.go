// Comando passageiro é o cliente de terminal do perfil PASSAGEIRO.
//
// É um menu numérico, e não um CLI de subcomandos (D15): a execução inteira
// vive sobre uma única conexão TCP, aberta antes do LOGIN e fechada depois do
// LOGOUT. Um processo por operação abriria uma conexão por comando e obrigaria
// a autenticar toda vez, esvaziando o argumento de D08 — que é justamente a
// conexão persistente tornar o token de sessão desnecessário.
//
// Desde a fase P3-4 (seção 8.1 do PROJETO_P3.md), com ledger ligado no
// servidor, o cliente também cria ou abre a carteira local e assina as
// mensagens de BLOQUEAR, CANCELAR, AVALIAR etc. (D47, D48): a chave privada
// nunca sai deste processo.
package main

import (
	"errors"
	"flag"
	"fmt"
	"math/big"
	"os"
	"time"

	_ "time/tzdata" // fusos embutidos no binário: a imagem Alpine do cliente não traz tzdata, e sem eles dominio.FusoDasCidades cairia no deslocamento fixo.

	"github.com/ethereum/go-ethereum/common"

	"vaijunto/internal/carteira"
	"vaijunto/internal/cliente"
	"vaijunto/internal/protocolo"
)

func main() {
	empresa := flag.String("empresa", "", "empresa a que este cliente se conecta; obrigatória com ledger ligado, para nomear a carteira e assinar as mensagens (seção 5.5 do PROJETO_P3.md)")
	caminhoCarteira := flag.String("carteira", "", "caminho do keystore da carteira; vazio usa ~/.vaijunto/carteiras/<empresa>-<usuario>.json")
	flag.Parse()

	term := cliente.TerminalPadrao()
	endereco := cliente.EnderecoDoServidor()

	conexao, err := cliente.Conectar(endereco)
	if err != nil {
		fmt.Fprintf(os.Stderr, "vaijunto: não foi possível conectar em %s: %v\n", endereco, err)
		fmt.Fprintf(os.Stderr, "vaijunto: defina %s com o endereço do servidor.\n", cliente.VariavelServidor)
		os.Exit(1)
	}
	defer func() { _ = conexao.Fechar() }()

	term.Imprimir("=== VAIJUNTO — Passageiro ===\nServidor: %s\n\n", endereco)

	login, err := cliente.Entrar(term, conexao, protocolo.PerfilPassageiro)
	if err != nil {
		encerrar(term, err)
		return
	}
	term.Imprimir("\nConectado a %s como %s.\n", endereco, login.Nome)

	var carteiraUsuario cliente.Carteira
	if login.Ledger != nil {
		carteiraUsuario, err = cliente.PrepararCarteira(term, conexao, login, *empresa, *caminhoCarteira)
		if err != nil {
			encerrar(term, err)
			return
		}
	}

	if err := menu(term, conexao, login, *empresa, carteiraUsuario); err != nil {
		encerrar(term, err)
		return
	}

	// LOGOUT antes de fechar: é o encerramento previsto no fluxo da seção 4
	// do PROTOCOL.md. Fechar direto também seria correto — a seção 4 trata o
	// fechamento como desconexão normal —, mas o LOGOUT explícito deixa a
	// sessão terminar pelo caminho documentado.
	if err := conexao.Logout(); err != nil {
		encerrar(term, err)
		return
	}
	term.Imprimir("Até logo.\n")
}

// encerrar termina o processo diante de um erro que o menu não conseguiu
// tratar.
//
// Fim de entrada não é falha: acontece quando o terminal fecha ou a entrada
// redirecionada acaba, e o cliente sai com status zero. Qualquer outro erro
// aqui é de transporte ou de dessincronização — a conexão já não serve, e
// insistir nela produziria respostas pareadas com a requisição errada.
func encerrar(term *cliente.Terminal, err error) {
	if errors.Is(err, cliente.ErrEntradaEncerrada) {
		term.Imprimir("Até logo.\n")
		return
	}
	fmt.Fprintf(os.Stderr, "\nvaijunto: sessão encerrada: %v\n", err)
	os.Exit(1)
}

// item é uma entrada do menu principal: rótulo e o que fazer quando
// escolhida. Uma lista montada em menu(), em vez de um switch sobre índices
// fixos, porque o número de opções varia com o modo (ledger ligado ou não).
type item struct {
	rotulo string
	fn     func() error
}

// menu é o laço principal. Devolve nil quando o usuário escolhe sair, e o
// erro que encerra a sessão nos demais casos.
func menu(term *cliente.Terminal, conexao *cliente.Conexao, login protocolo.LoginResposta, empresa string, w cliente.Carteira) error {
	itens := []item{
		{"Buscar itinerários", func() error { return buscarEReservar(term, conexao, login, empresa, w) }},
		{"Minhas reservas", func() error { return listarReservas(term, conexao) }},
		{"Cancelar reserva", func() error { return cancelarReserva(term, conexao, login, w) }},
	}
	// As operações da seção 11.2 do PROJETO_P3.md só aparecem com ledger
	// ligado (D54): sem ele, o servidor responderia OPERACAO_INDISPONIVEL a
	// todas.
	if login.Ledger != nil {
		itens = append(itens,
			item{"Ver saldo", func() error { return verSaldo(term, conexao) }},
			item{"Comprar créditos", func() error { return comprarCreditos(term, conexao) }},
			item{"Avaliar viagem concluída", func() error { return avaliarViagem(term, conexao, login, w) }},
			item{"Consultar reputação de um motorista", func() error { return consultarReputacao(term, conexao) }},
		)
	}
	itens = append(itens, item{"Sair", nil})

	rotulos := make([]string, len(itens))
	for i, it := range itens {
		rotulos[i] = it.rotulo
	}

	for {
		escolha, err := term.LerOpcao("O que você quer fazer?", rotulos)
		if err != nil {
			return err
		}
		if itens[escolha].fn == nil {
			return nil
		}
		if err := cliente.TratarErro(term, itens[escolha].fn()); err != nil {
			return err
		}
	}
}

// buscarEReservar faz a busca da seção 5.8 e, se o passageiro escolher um
// resultado, a reserva da seção 5.9.
//
// As duas operações são independentes do lado do servidor: entre uma e outra
// nada fica reservado nem bloqueado (D07). Por isso o cliente não guarda
// estado de "reserva em andamento" — se outro passageiro levar o último
// assento nesse intervalo, a confirmação volta como SEM_ASSENTO e a mensagem
// do protocolo explica qual trecho esgotou.
func buscarEReservar(term *cliente.Terminal, conexao *cliente.Conexao, login protocolo.LoginResposta, empresa string, w cliente.Carteira) error {
	origem, destino, err := cliente.EscolherOrigemEDestino(term)
	if err != nil {
		return err
	}
	data, err := term.LerDataISO("\nData (AAAA-MM-DD): ")
	if err != nil {
		return err
	}

	resposta, err := conexao.BuscarItinerarios(origem, destino, data)
	if err != nil {
		return err
	}

	// O aviso vem antes do caso de lista vazia: uma empresa fora do ar pode
	// zerar os itinerários (D-4), e é justamente aí que o aviso mais importa.
	if resposta.Parcial {
		term.Imprimir("\n%s\n", cliente.FormatarAvisoParcial(resposta.EmpresasIndisponiveis))
	}
	// Lista vazia é resposta OK, e não erro (seção 5.8): não há nada a
	// oferecer, e isso não é uma falha da consulta.
	if len(resposta.Itinerarios) == 0 {
		term.Imprimir("\nNenhum itinerário de %s para %s em %s.\n", origem, destino, data)
		return nil
	}

	term.Imprimir("\n%s:\n\n", cliente.Plural(len(resposta.Itinerarios), "itinerário encontrado", "itinerários encontrados"))
	var tabela cliente.Tabela
	for i, itinerario := range resposta.Itinerarios {
		// A linha em branco separa um bloco do seguinte, e por isso vem antes
		// de cada bloco menos o primeiro: depois do último ela só empurraria
		// a pergunta seguinte para baixo.
		if i > 0 {
			tabela.LinhaSolta("")
		}
		acrescentarItinerario(&tabela, i+1, itinerario)
	}
	tabela.Escrever(term)
	term.Imprimir("\n")

	escolha, err := term.LerEscolhaOuVoltar("Reservar qual? (0 para voltar): ", len(resposta.Itinerarios))
	if err != nil {
		return err
	}
	if escolha == cliente.VoltarAoMenu {
		return nil
	}

	escolhido := resposta.Itinerarios[escolha]

	// O núcleo de D15: o passageiro escolheu um número, e o cliente devolve
	// ao servidor os campos carona_id, de e ate que ele mesmo recebeu na
	// busca. Nenhum identificador foi digitado, e nenhum apareceu na tela.
	itens := make([]protocolo.ItemReserva, len(escolhido.Trechos))
	for i, trecho := range escolhido.Trechos {
		itens[i] = protocolo.ItemReserva{CaronaID: trecho.CaronaID, De: trecho.De, Ate: trecho.Ate}
	}

	var confirmada protocolo.ReservarResposta
	if login.Ledger != nil {
		confirmada, err = reservarComPagamento(conexao, login, empresa, w, itens, escolhido.PrecoTotalCentavos)
	} else {
		confirmada, err = conexao.Reservar(itens)
	}
	if err != nil {
		return err
	}
	term.Imprimir("\nReserva %s confirmada. Total: %s\n",
		confirmada.ReservaID, cliente.FormatarCentavos(confirmada.PrecoTotalCentavos))
	return nil
}

// reservarComPagamento monta e assina a mensagem BLOQUEAR (seção 5.5 do
// PROJETO_P3.md) com um pedido_id novo, e envia RESERVAR com ela (D50).
func reservarComPagamento(conexao *cliente.Conexao, login protocolo.LoginResposta, empresa string, w cliente.Carteira, itens []protocolo.ItemReserva, valorCentavos int) (protocolo.ReservarResposta, error) {
	pedidoIDBrutos, pedidoIDTexto, err := carteira.GerarPedidoID()
	if err != nil {
		return protocolo.ReservarResposta{}, err
	}

	chainID := big.NewInt(login.Ledger.ChainID)
	contrato := common.HexToAddress(login.Ledger.Contrato)
	digest, err := carteira.DigestBloquear(chainID, contrato, pedidoIDBrutos, big.NewInt(int64(valorCentavos)), empresa)
	if err != nil {
		return protocolo.ReservarResposta{}, err
	}
	assinatura, err := w.Assinar(digest)
	if err != nil {
		return protocolo.ReservarResposta{}, err
	}

	return conexao.ReservarComPagamento(itens, protocolo.PedidoLedger{
		PedidoID:      pedidoIDTexto,
		ValorCentavos: valorCentavos,
		Assinatura:    assinatura,
	})
}

// listarReservas mostra as reservas do passageiro (seção 5.10).
func listarReservas(term *cliente.Terminal, conexao *cliente.Conexao) error {
	incluirCanceladas, err := term.LerSimNao("Incluir as reservas canceladas?", false)
	if err != nil {
		return err
	}

	resposta, err := conexao.ListarMinhasReservas(incluirCanceladas)
	if err != nil {
		return err
	}
	if len(resposta.Reservas) == 0 {
		term.Imprimir("\nVocê não tem reservas.\n")
		return nil
	}

	// Mesmo cabeçalho das demais listagens dos menus: a contagem, e uma linha
	// em branco separando a lista da pergunta que veio antes.
	term.Imprimir("\n%s:\n\n", cliente.Plural(len(resposta.Reservas), "reserva", "reservas"))
	exibirReservas(term, resposta.Reservas)
	return nil
}

// cancelarReserva cancela uma reserva escolhida por número (seção 5.11).
//
// A listagem pede só as ativas: oferecer uma reserva já cancelada levaria a
// uma ida à rede que só poderia voltar como RESERVA_JA_CANCELADA.
func cancelarReserva(term *cliente.Terminal, conexao *cliente.Conexao, login protocolo.LoginResposta, w cliente.Carteira) error {
	resposta, err := conexao.ListarMinhasReservas(false)
	if err != nil {
		return err
	}
	if len(resposta.Reservas) == 0 {
		term.Imprimir("\nVocê não tem reserva ativa para cancelar.\n")
		return nil
	}

	term.Imprimir("\n%s:\n\n", cliente.Plural(len(resposta.Reservas), "reserva ativa", "reservas ativas"))
	exibirReservas(term, resposta.Reservas)
	term.Imprimir("\n")

	escolha, err := term.LerEscolhaOuVoltar("Cancelar qual? (0 para voltar): ", len(resposta.Reservas))
	if err != nil {
		return err
	}
	if escolha == cliente.VoltarAoMenu {
		return nil
	}
	alvo := resposta.Reservas[escolha]

	confirmado, err := term.LerSimNao(
		fmt.Sprintf("Cancelar a viagem de %s?", cliente.FormatarInstante(alvo.Partida)), false)
	if err != nil {
		return err
	}
	if !confirmado {
		return nil
	}

	// O reserva_id vem da listagem que o servidor acabou de mandar, e não do
	// teclado (D15).
	var cancelada protocolo.CancelarReservaResposta
	if login.Ledger != nil {
		chainID := big.NewInt(login.Ledger.ChainID)
		contrato := common.HexToAddress(login.Ledger.Contrato)
		digest, errDigest := carteira.DigestCancelar(chainID, contrato, alvo.ReservaID)
		if errDigest != nil {
			return errDigest
		}
		assinatura, errAssin := w.Assinar(digest)
		if errAssin != nil {
			return errAssin
		}
		cancelada, err = conexao.CancelarReservaComAssinatura(alvo.ReservaID, assinatura)
	} else {
		cancelada, err = conexao.CancelarReserva(alvo.ReservaID)
	}
	if err != nil {
		return err
	}
	term.Imprimir("\nReserva %s cancelada. Os assentos voltaram para os trechos.\n", cancelada.ReservaID)
	return nil
}

// verSaldo mostra o saldo do passageiro no ledger (seção 11.2 do
// PROJETO_P3.md).
func verSaldo(term *cliente.Terminal, conexao *cliente.Conexao) error {
	resposta, err := conexao.ConsultarSaldo()
	if err != nil {
		return err
	}
	term.Imprimir("\nSaldo: %s\n", cliente.FormatarCentavos(resposta.SaldoCentavos))
	return nil
}

// comprarCreditos simula o pagamento externo e emite créditos (seção 11.2).
func comprarCreditos(term *cliente.Terminal, conexao *cliente.Conexao) error {
	valor, err := term.LerCentavos("\nValor a comprar (R$): ")
	if err != nil {
		return err
	}
	resposta, err := conexao.ComprarCreditos(valor)
	if err != nil {
		return err
	}
	term.Imprimir("\nCréditos emitidos. Saldo atual: %s\n", cliente.FormatarCentavos(resposta.SaldoCentavos))
	return nil
}

// avaliarViagem avalia o motorista de um trecho de uma reserva concluída
// (D53): o passageiro escolhe a reserva e, dentro dela, o trecho.
func avaliarViagem(term *cliente.Terminal, conexao *cliente.Conexao, login protocolo.LoginResposta, w cliente.Carteira) error {
	resposta, err := conexao.ListarMinhasReservas(true)
	if err != nil {
		return err
	}
	if len(resposta.Reservas) == 0 {
		term.Imprimir("\nVocê não tem reservas.\n")
		return nil
	}

	term.Imprimir("\n%s:\n\n", cliente.Plural(len(resposta.Reservas), "reserva", "reservas"))
	exibirReservas(term, resposta.Reservas)
	term.Imprimir("\n")

	escolha, err := term.LerEscolhaOuVoltar("Avaliar qual reserva? (0 para voltar): ", len(resposta.Reservas))
	if err != nil {
		return err
	}
	if escolha == cliente.VoltarAoMenu {
		return nil
	}
	reserva := resposta.Reservas[escolha]

	rotulos := make([]string, len(reserva.Trechos))
	for i, t := range reserva.Trechos {
		rotulos[i] = fmt.Sprintf("%s → %s (%s)", t.Origem, t.Destino, cliente.FormatarMotoristaEEmpresa(t.Motorista, t.Empresa))
	}
	escolhaTrecho, err := term.LerOpcao("Avaliar qual motorista?", rotulos)
	if err != nil {
		return err
	}
	trecho := reserva.Trechos[escolhaTrecho]

	nota, err := term.LerInteiro("Nota (1 a 5): ", 1, 5)
	if err != nil {
		return err
	}

	if trecho.Endereco == "" {
		return fmt.Errorf("vaijunto: o motorista deste trecho não tem carteira registrada, então a viagem não teve pagamento a avaliar")
	}
	motoristaEndereco := common.HexToAddress(trecho.Endereco)

	chainID := big.NewInt(login.Ledger.ChainID)
	contrato := common.HexToAddress(login.Ledger.Contrato)
	digest, err := carteira.DigestAvaliar(chainID, contrato, reserva.ReservaID, motoristaEndereco, uint8(nota))
	if err != nil {
		return err
	}
	assinatura, err := w.Assinar(digest)
	if err != nil {
		return err
	}

	if err := conexao.Avaliar(reserva.ReservaID, trecho.CaronaID, nota, assinatura); err != nil {
		return err
	}
	term.Imprimir("\nAvaliação registrada.\n")
	return nil
}

// consultarReputacao pede um endereço e mostra os contadores públicos (D53).
func consultarReputacao(term *cliente.Terminal, conexao *cliente.Conexao) error {
	endereco, err := term.LerTexto("Endereço do motorista (0x...): ")
	if err != nil {
		return err
	}
	resposta, err := conexao.ConsultarReputacao(endereco)
	if err != nil {
		return err
	}
	if resposta.Nome != "" {
		term.Imprimir("\nMotorista: %s\n", resposta.Nome)
	}
	term.Imprimir("Avaliações: %d (média %.1f)\nAusências: %d\nCancelamentos tardios: %d\nDenúncias: %d\n",
		resposta.Avaliacoes, resposta.MediaNotas, resposta.Ausencias, resposta.CancelamentosTardios, resposta.Denuncias)
	return nil
}

// acrescentarItinerario escreve um resultado da busca na tabela.
//
// Nem carona_id, nem "de", nem "ate" aparecem: o passageiro decide por preço,
// horário e motorista, que é o que ele tem como julgar.
func acrescentarItinerario(tabela *cliente.Tabela, numero int, itinerario protocolo.Itinerario) {
	tabela.LinhaSolta("[%d] %s — %s → %s (%s)",
		numero,
		cliente.FormatarCentavos(itinerario.PrecoTotalCentavos),
		cliente.FormatarInstante(itinerario.Partida),
		cliente.FormatarHoraRelativa(itinerario.Chegada, itinerario.Partida),
		cliente.DescreverBaldeacoes(itinerario.Baldeacoes))

	for _, trecho := range itinerario.Trechos {
		acrescentarPerna(tabela, trecho.Origem, trecho.Destino,
			trecho.Partida, trecho.Chegada, itinerario.Partida,
			trecho.Motorista, trecho.Empresa, trecho.PrecoCentavos)
	}
}

// exibirReservas imprime a listagem de reservas do passageiro.
//
// Uma única tabela para a listagem inteira, e não uma por reserva: as colunas
// só ficam alinhadas entre si se a largura for medida sobre todas as linhas.
func exibirReservas(term *cliente.Terminal, reservas []protocolo.ReservaResumo) {
	var tabela cliente.Tabela
	for i, reserva := range reservas {
		if i > 0 {
			tabela.LinhaSolta("")
		}
		acrescentarReserva(&tabela, i+1, reserva)
	}
	tabela.Escrever(term)
}

// acrescentarReserva escreve uma reserva do passageiro na tabela.
func acrescentarReserva(tabela *cliente.Tabela, numero int, reserva protocolo.ReservaResumo) {
	situacao := "ativa"
	if !reserva.Ativa {
		situacao = "cancelada"
	}

	// Uma reserva sempre tem ao menos um trecho; a contagem de baldeações é
	// protegida contra uma lista vazia para que "-1 baldeações" nunca chegue
	// à tela.
	baldeacoes := max(len(reserva.Trechos)-1, 0)

	tabela.LinhaSolta("[%d] %s — %s", numero, reserva.ReservaID, situacao)
	tabela.LinhaSolta("    %s → %s  •  %s  •  %s",
		cliente.FormatarInstante(reserva.Partida),
		cliente.FormatarHoraRelativa(reserva.Chegada, reserva.Partida),
		cliente.FormatarCentavos(reserva.PrecoTotalCentavos),
		cliente.DescreverBaldeacoes(baldeacoes))
	// Pagamento é a situação do pedido no ledger (seção 11.1 do
	// PROJETO_P3.md); vazio no modo P2, e por isso a linha não aparece.
	if reserva.Pagamento != "" {
		tabela.LinhaSolta("    Pagamento: %s", reserva.Pagamento)
	}

	for _, trecho := range reserva.Trechos {
		acrescentarPerna(tabela, trecho.Origem, trecho.Destino,
			trecho.Partida, trecho.Chegada, reserva.Partida,
			trecho.Motorista, trecho.Empresa, trecho.PrecoCentavos)
	}
}

// acrescentarPerna escreve uma perna de viagem, no mesmo formato para
// itinerário e para reserva.
//
// referencia é a partida do itinerário inteiro: horas do mesmo dia saem só
// como "06:00", e uma perna que caiu no dia seguinte sai com a data junto.
func acrescentarPerna(tabela *cliente.Tabela, origem, destino string, partida, chegada, referencia time.Time, motorista, empresa string, precoCentavos int) {
	tabela.Linha(
		"    "+origem+" → "+destino,
		cliente.FormatarIntervalo(partida, chegada, referencia),
		cliente.FormatarMotoristaEEmpresa(motorista, empresa),
		cliente.FormatarCentavos(precoCentavos))
}
