package servidor

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/ethereum/go-ethereum/common"

	"vaijunto/internal/carteira"
	"vaijunto/internal/dominio"
	"vaijunto/internal/protocolo"
)

// Handlers das operações novas do protocolo v3 (PROJETO_P3.md, seção 11.2),
// todas exclusivas do modo ledger (D54). Mesma divisão de trabalho dos
// demais handlers: aqui só se decodifica o payload, se verifica a assinatura
// quando ela prova posse de uma chave (regra 9 do CLAUDE.md — o servidor
// nunca tem a chave do usuário, só confere o que ele assinou) e se
// retransmite ao ledger, fora de qualquer lock do domínio (regra 2).

// limiteCompraCreditos é o teto de COMPRAR_CREDITOS (seção 11.2 do
// PROJETO_P3.md): simula o pagamento externo, então o limite é só para a
// demonstração não digitar um valor absurdo por engano.
const limiteCompraCreditos = 100_000

// exigirLedger recusa a operação com OPERACAO_INDISPONIVEL fora do modo
// ledger (D54, seção 11.3 do PROJETO_P3.md). Devolve nil quando a operação
// pode prosseguir.
func exigirLedger(req protocolo.Requisicao, n *nucleo) *protocolo.Resposta {
	if n.ledger == nil {
		resp := respostaErro(req.ID, protocolo.CodigoOperacaoIndisponivel, "Esta operação exige o modo ledger, que este servidor não tem ligado.")
		return &resp
	}
	return nil
}

// tratarRegistrarCarteira executa o ciclo de vida da seção 8.1 do
// PROJETO_P3.md: verifica a prova de posse (REGISTRO), decide entre
// registrar e migrar lendo o estado atual no contrato, e só então grava
// CARTEIRA_REGISTRADA localmente.
func tratarRegistrarCarteira(req protocolo.Requisicao, n *nucleo, s *sessao) protocolo.Resposta {
	if recusa := exigirLedger(req, n); recusa != nil {
		return *recusa
	}

	var pedido protocolo.RegistrarCarteiraRequisicao
	if err := json.Unmarshal(req.Dados, &pedido); err != nil {
		return respostaErro(req.ID, protocolo.CodigoCampoInvalido, "Algum campo veio com o tipo errado.")
	}
	if pedido.Endereco == "" || pedido.Assinatura == "" {
		return respostaErro(req.ID, protocolo.CodigoCampoInvalido, "Informe endereco e assinatura.")
	}
	endereco, err := carteira.DecodificarEndereco(pedido.Endereco)
	if err != nil {
		return respostaErro(req.ID, protocolo.CodigoCampoInvalido, "O campo endereco precisa ser um endereço hex válido.")
	}
	assinatura, err := carteira.DecodificarAssinatura(pedido.Assinatura)
	if err != nil {
		return respostaErro(req.ID, protocolo.CodigoCampoInvalido, "O campo assinatura precisa ser uma assinatura hex válida.")
	}

	// Prova de posse (D47): o digest cobre domínio, chainid, contrato,
	// empresa, usuario e endereco, e é só o servidor que confere esta
	// mensagem — o contrato nunca a recebe (seção 5.5).
	digest, err := carteira.DigestRegistro(n.ledger.ChainID(), n.ledger.Contrato(), n.estado.Empresa(), s.usuario.Usuario, endereco)
	if err != nil {
		return respostaErro(req.ID, protocolo.CodigoErroInterno, "Falha interna ao calcular o digest de registro.")
	}
	signatario, err := carteira.Verificar(digest, assinatura)
	if err != nil || signatario != endereco {
		return respostaErro(req.ID, protocolo.CodigoAssinaturaInvalida, "Assinatura inválida: não comprova a posse do endereço informado.")
	}

	ctx, cancelar := context.WithTimeout(context.Background(), n.prazoLedger)
	defer cancelar()

	info, err := n.ledger.Usuario(ctx, endereco)
	if err != nil {
		return respostaDeErroDeDominio(req.ID, err)
	}

	switch {
	case !info.Registrado:
		// Primeiro registro deste endereço em qualquer empresa (seção 8.1,
		// passo 3): hashIdentidade nasce do CPF que esta empresa tem dele.
		hash := carteira.HashIdentidade(s.usuario.CPF)
		if _, err := n.ledger.Registrar(ctx, endereco, hash); err != nil {
			return respostaDeErroDeDominio(req.ID, err)
		}
	case info.Empresa == n.estado.Empresa():
		// Já registrado nesta mesma empresa (reconexão, ou LOGIN repetido
		// depois de um REGISTRAR_CARTEIRA anterior): idempotente.
	default:
		// Registrado em OUTRA empresa com o mesmo endereço: migração
		// (seção 8.1, passo 3, segundo caso). Sem a assinatura ainda, o
		// servidor devolve o nonce para o CLI assinar MIGRAR.
		if pedido.AssinaturaMigracao == "" {
			nonce, err := n.ledger.Nonce(ctx, endereco)
			if err != nil {
				return respostaDeErroDeDominio(req.ID, err)
			}
			dados, _ := json.Marshal(protocolo.MigracaoNecessariaDados{EmpresaAtual: info.Empresa, Nonce: int64(nonce)})
			resp := respostaErro(req.ID, protocolo.CodigoMigracaoNecessaria,
				fmt.Sprintf("Este endereço já está registrado em %q. Assine MIGRAR com o nonce informado e reenvie REGISTRAR_CARTEIRA com assinatura_migracao.", info.Empresa))
			resp.Dados = dados
			return resp
		}
		assinaturaMigracao, err := carteira.DecodificarAssinatura(pedido.AssinaturaMigracao)
		if err != nil {
			return respostaErro(req.ID, protocolo.CodigoCampoInvalido, "O campo assinatura_migracao precisa ser uma assinatura hex válida.")
		}
		if _, err := n.ledger.Migrar(ctx, endereco, n.estado.Empresa(), assinaturaMigracao); err != nil {
			return respostaDeErroDeDominio(req.ID, err)
		}
	}

	if err := n.estado.RegistrarCarteira(s.usuario.Usuario, endereco.Hex()); err != nil {
		return respostaDeErroDeDominio(req.ID, err)
	}
	// A sessão guarda uma cópia do Usuario (D08); sem esta linha, uma
	// operação que precise do endereço na mesma conexão (RESERVAR, por
	// exemplo) não o veria até um novo LOGIN.
	s.usuario.Endereco = endereco.Hex()

	return respostaOK(req.ID, protocolo.RegistrarCarteiraResposta{Endereco: endereco.Hex()})
}

// tratarConsultarSaldo lê o saldo do usuário autenticado no ledger.
func tratarConsultarSaldo(req protocolo.Requisicao, n *nucleo, s *sessao) protocolo.Resposta {
	if recusa := exigirLedger(req, n); recusa != nil {
		return *recusa
	}
	if s.usuario.Endereco == "" {
		return respostaDeErroDeDominio(req.ID, dominio.ErrCarteiraNaoRegistrada)
	}

	ctx, cancelar := context.WithTimeout(context.Background(), n.prazoLedger)
	defer cancelar()
	saldo, err := n.ledger.Saldo(ctx, common.HexToAddress(s.usuario.Endereco))
	if err != nil {
		return respostaDeErroDeDominio(req.ID, err)
	}
	return respostaOK(req.ID, protocolo.ConsultarSaldoResposta{SaldoCentavos: saldo})
}

// tratarComprarCreditos simula o pagamento externo e emite créditos para o
// próprio passageiro autenticado (seção 11.2 do PROJETO_P3.md).
func tratarComprarCreditos(req protocolo.Requisicao, n *nucleo, s *sessao) protocolo.Resposta {
	if recusa := exigirLedger(req, n); recusa != nil {
		return *recusa
	}
	if s.usuario.Endereco == "" {
		return respostaDeErroDeDominio(req.ID, dominio.ErrCarteiraNaoRegistrada)
	}

	var pedido protocolo.ComprarCreditosRequisicao
	if err := json.Unmarshal(req.Dados, &pedido); err != nil {
		return respostaErro(req.ID, protocolo.CodigoCampoInvalido, "O campo valor_centavos precisa ser um inteiro.")
	}
	if pedido.ValorCentavos <= 0 || pedido.ValorCentavos > limiteCompraCreditos {
		return respostaErro(req.ID, protocolo.CodigoCampoInvalido, fmt.Sprintf("valor_centavos precisa estar entre 1 e %d.", limiteCompraCreditos))
	}

	ctx, cancelar := context.WithTimeout(context.Background(), n.prazoLedger)
	defer cancelar()
	endereco := common.HexToAddress(s.usuario.Endereco)
	if _, err := n.ledger.Emitir(ctx, endereco, pedido.ValorCentavos); err != nil {
		return respostaDeErroDeDominio(req.ID, err)
	}
	saldo, err := n.ledger.Saldo(ctx, endereco)
	if err != nil {
		return respostaDeErroDeDominio(req.ID, err)
	}
	return respostaOK(req.ID, protocolo.ComprarCreditosResposta{SaldoCentavos: saldo})
}

// tratarAvaliar registra a nota do passageiro para o motorista de um trecho
// de uma viagem (D53). O endereço do motorista vem da cópia da perna que a
// própria reserva guarda (D42) — nenhuma ida extra à rede.
func tratarAvaliar(req protocolo.Requisicao, n *nucleo, s *sessao) protocolo.Resposta {
	if recusa := exigirLedger(req, n); recusa != nil {
		return *recusa
	}

	var pedido protocolo.AvaliarRequisicao
	if err := json.Unmarshal(req.Dados, &pedido); err != nil {
		return respostaErro(req.ID, protocolo.CodigoCampoInvalido, "Algum campo veio com o tipo errado.")
	}
	if pedido.ReservaID == "" || pedido.CaronaID == "" || pedido.Assinatura == "" {
		return respostaErro(req.ID, protocolo.CodigoCampoInvalido, "Informe reserva_id, carona_id e assinatura.")
	}
	if pedido.Nota < 1 || pedido.Nota > 5 {
		return respostaErro(req.ID, protocolo.CodigoCampoInvalido, "O campo nota precisa estar entre 1 e 5.")
	}

	r, ok := n.estado.Reserva(pedido.ReservaID)
	if !ok {
		return respostaDeErroDeDominio(req.ID, dominio.ErrReservaNaoEncontrada)
	}
	if r.PassageiroID != s.usuario.Usuario {
		return respostaDeErroDeDominio(req.ID, dominio.ErrNaoEDono)
	}

	var motoristaTexto string
	for _, perna := range r.Pernas {
		if perna.CaronaID == pedido.CaronaID {
			motoristaTexto = perna.MotoristaEndereco
			break
		}
	}
	if motoristaTexto == "" {
		return respostaErro(req.ID, protocolo.CodigoCampoInvalido, "Esta reserva não tem o carona_id informado, ou o motorista não tinha carteira registrada.")
	}

	assinatura, err := carteira.DecodificarAssinatura(pedido.Assinatura)
	if err != nil {
		return respostaErro(req.ID, protocolo.CodigoCampoInvalido, "O campo assinatura precisa ser uma assinatura hex válida.")
	}

	ctx, cancelar := context.WithTimeout(context.Background(), n.prazoLedger)
	defer cancelar()
	if _, err := n.ledger.Avaliar(ctx, pedido.ReservaID, common.HexToAddress(motoristaTexto), uint8(pedido.Nota), assinatura); err != nil {
		return respostaDeErroDeDominio(req.ID, err)
	}
	return respostaOK(req.ID, protocolo.AvaliarResposta{})
}

// tratarRegistrarAusencia registra que um passageiro não embarcou, assinado
// pelo motorista de uma perna da viagem (D53). O servidor confere que o
// motorista autenticado é dono de alguma carona da transação antes de
// retransmitir — o contrato confere o resto (partida já passada, uma vez por
// viagem e motorista).
func tratarRegistrarAusencia(req protocolo.Requisicao, n *nucleo, s *sessao) protocolo.Resposta {
	if recusa := exigirLedger(req, n); recusa != nil {
		return *recusa
	}
	if s.usuario.Endereco == "" {
		return respostaDeErroDeDominio(req.ID, dominio.ErrCarteiraNaoRegistrada)
	}

	var pedido protocolo.RegistrarAusenciaRequisicao
	if err := json.Unmarshal(req.Dados, &pedido); err != nil {
		return respostaErro(req.ID, protocolo.CodigoCampoInvalido, "Algum campo veio com o tipo errado.")
	}
	if pedido.ReservaID == "" || pedido.Assinatura == "" {
		return respostaErro(req.ID, protocolo.CodigoCampoInvalido, "Informe reserva_id e assinatura.")
	}

	participacao, ok := n.estado.Participacao(pedido.ReservaID)
	if !ok {
		return respostaDeErroDeDominio(req.ID, dominio.ErrReservaNaoEncontrada)
	}
	if !motoristaParticipaDaTransacao(n.estado, participacao, s.usuario.Usuario) {
		return respostaDeErroDeDominio(req.ID, dominio.ErrNaoEDono)
	}

	assinatura, err := carteira.DecodificarAssinatura(pedido.Assinatura)
	if err != nil {
		return respostaErro(req.ID, protocolo.CodigoCampoInvalido, "O campo assinatura precisa ser uma assinatura hex válida.")
	}

	ctx, cancelar := context.WithTimeout(context.Background(), n.prazoLedger)
	defer cancelar()
	motoristaEndereco := common.HexToAddress(s.usuario.Endereco)
	if _, err := n.ledger.RegistrarAusencia(ctx, pedido.ReservaID, motoristaEndereco, assinatura); err != nil {
		return respostaDeErroDeDominio(req.ID, err)
	}
	return respostaOK(req.ID, protocolo.RegistrarAusenciaResposta{})
}

// motoristaParticipaDaTransacao confere que motoristaID é dono de ao menos
// uma carona entre os itens da participação desta empresa em p — a mesma
// checagem de posse que DetalharCarona já faz, aqui sobre uma transação em
// vez de uma carona só.
func motoristaParticipaDaTransacao(estado *dominio.Estado, p dominio.Participacao, motoristaID string) bool {
	caronas := estado.CaronasDoMotorista(motoristaID, true)
	donos := make(map[string]bool, len(caronas))
	for _, c := range caronas {
		donos[c.ID] = true
	}
	for _, item := range p.Itens {
		if donos[item.CaronaID] {
			return true
		}
	}
	return false
}

// tratarDenunciar registra uma denúncia entre dois participantes da mesma
// viagem (D53). "alvo" chega como endereço porque é um dado que o
// denunciante já tem (de uma listagem anterior); o contrato confere que os
// dois participaram da viagem e que autor ≠ alvo.
func tratarDenunciar(req protocolo.Requisicao, n *nucleo, s *sessao) protocolo.Resposta {
	if recusa := exigirLedger(req, n); recusa != nil {
		return *recusa
	}
	if s.usuario.Endereco == "" {
		return respostaDeErroDeDominio(req.ID, dominio.ErrCarteiraNaoRegistrada)
	}

	var pedido protocolo.DenunciarRequisicao
	if err := json.Unmarshal(req.Dados, &pedido); err != nil {
		return respostaErro(req.ID, protocolo.CodigoCampoInvalido, "Algum campo veio com o tipo errado.")
	}
	if pedido.ReservaID == "" || pedido.Alvo == "" || pedido.Assinatura == "" {
		return respostaErro(req.ID, protocolo.CodigoCampoInvalido, "Informe reserva_id, alvo e assinatura.")
	}
	if pedido.Motivo < 0 || pedido.Motivo > 255 {
		return respostaErro(req.ID, protocolo.CodigoCampoInvalido, "O campo motivo precisa estar entre 0 e 255.")
	}
	alvo, err := carteira.DecodificarEndereco(pedido.Alvo)
	if err != nil {
		return respostaErro(req.ID, protocolo.CodigoCampoInvalido, "O campo alvo precisa ser um endereço hex válido.")
	}
	assinatura, err := carteira.DecodificarAssinatura(pedido.Assinatura)
	if err != nil {
		return respostaErro(req.ID, protocolo.CodigoCampoInvalido, "O campo assinatura precisa ser uma assinatura hex válida.")
	}

	ctx, cancelar := context.WithTimeout(context.Background(), n.prazoLedger)
	defer cancelar()
	autor := common.HexToAddress(s.usuario.Endereco)
	if _, err := n.ledger.Denunciar(ctx, pedido.ReservaID, autor, alvo, uint8(pedido.Motivo), assinatura); err != nil {
		return respostaDeErroDeDominio(req.ID, err)
	}
	return respostaOK(req.ID, protocolo.DenunciarResposta{})
}

// tratarConsultarReputacao lê os contadores públicos de reputação de um
// endereço qualquer (D53) — não precisa ser o do usuário autenticado.
func tratarConsultarReputacao(req protocolo.Requisicao, n *nucleo, s *sessao) protocolo.Resposta {
	if recusa := exigirLedger(req, n); recusa != nil {
		return *recusa
	}

	var pedido protocolo.ConsultarReputacaoRequisicao
	if err := json.Unmarshal(req.Dados, &pedido); err != nil {
		return respostaErro(req.ID, protocolo.CodigoCampoInvalido, "O campo endereco precisa ser string.")
	}
	endereco, err := carteira.DecodificarEndereco(pedido.Endereco)
	if err != nil {
		return respostaErro(req.ID, protocolo.CodigoCampoInvalido, "O campo endereco precisa ser um endereço hex válido.")
	}

	ctx, cancelar := context.WithTimeout(context.Background(), n.prazoLedger)
	defer cancelar()
	rep, err := n.ledger.Reputacao(ctx, endereco)
	if err != nil {
		return respostaDeErroDeDominio(req.ID, err)
	}

	var media float64
	if rep.Avaliacoes > 0 {
		media = float64(rep.SomaNotas) / float64(rep.Avaliacoes)
	}
	// Nome vem vazio quando o endereço é de usuário de outra empresa
	// (D32) — o cliente mostra o próprio endereço nesse caso.
	nome, _ := n.estado.NomePorEndereco(endereco.Hex())
	return respostaOK(req.ID, protocolo.ConsultarReputacaoResposta{
		Nome:                 nome,
		Avaliacoes:           rep.Avaliacoes,
		MediaNotas:           media,
		Ausencias:            rep.Ausencias,
		CancelamentosTardios: rep.CancelamentosTardios,
		Denuncias:            rep.Denuncias,
	})
}
