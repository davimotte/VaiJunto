package transacao

import (
	"context"
	"time"

	"github.com/ethereum/go-ethereum/common"

	"vaijunto/internal/dominio"
)

// Participante é o lado dono dos assentos do 2PC (PROJETO_P2.md, seção 7.2).
//
// Ele não decide nada: a decisão de preparar, confirmar ou abortar é tomada
// dentro da seção crítica do domínio, que é o único lugar capaz de olhar os
// contadores e gravar no log sem que ninguém entre no meio (D05, D22). O que
// esta camada acrescenta é o que o domínio não pode ter:
//
//   - o relógio local, que arma o prazo de dúvida da participação;
//   - um ponto único chamado pelos **dois** caminhos de entrada — os handlers
//     REST, quando o coordenador é outra empresa, e o coordenador local, quando
//     a empresa do passageiro também é dona de algum trecho (seção 7.1, passo
//     5). Participante de si mesma passa pelo mesmo código, sem rede;
//   - o lugar por onde a terminação cooperativa e o wait-die passam, sem que a
//     borda REST precise saber que existem.
//
// Não recebe context: aqui não há prazo a respeitar nem rede a esperar. O
// trabalho é tomar o mutex, gravar com fsync e devolver — a espera do 2PC é do
// coordenador, e a do wait-die vira resposta AGUARDE (seção 8.2), nunca um
// handler pendurado.
type Participante struct {
	estado      *dominio.Estado
	falha       *Injetor
	ledger      Ledger        // nil no modo P2 (D54)
	prazoLedger time.Duration // D41 estendida
}

// NovoParticipante liga o participante ao estado da empresa.
//
// falha é o injetor de pontos de falha desta instância (D31); nil desliga todos
// os pontos, que é o caso de toda execução normal.
func NovoParticipante(estado *dominio.Estado, falha *Injetor) *Participante {
	return &Participante{estado: estado, falha: falha}
}

// UsarLedger liga o participante ao contrato (D54): chamado só pelo boot que
// sobe com --ledger, depois de NovoParticipante. Um Participante sem esta
// chamada continua se comportando exatamente como no P2 — CancelarCarona
// comum nunca olha p.ledger —, e é por isso que ela não entra no
// construtor: a assinatura de NovoParticipante não muda, e nenhum teste ou
// chamador existente precisa saber que o modo ledger existe.
func (p *Participante) UsarLedger(l Ledger, prazoLedger time.Duration) {
	p.ledger = l
	p.prazoLedger = prazoLedger
}

// Preparar avalia um PREPARAR e, quando o voto é SIM, devolve os dados
// autoritativos das pernas locais (D34).
//
// O erro devolvido é um sentinela do domínio. Quem o traduz em voto NÃO com
// motivo, ou em erro HTTP, é a borda (seção 5.5): a mesma tabela serve ao
// caminho HTTP e à rede em memória, e por isso nenhuma das duas inventa um
// código seu.
func (p *Participante) Preparar(pedido dominio.PedidoPreparacao) ([]dominio.Perna, error) {
	// D31: ponto part-antes-de-gravar (TF4). Antes de qualquer coisa, portanto
	// antes do fsync: nada foi gravado e nada foi prometido a ninguém, e a
	// instância que volta não tem o que recuperar. Para o coordenador, é só uma
	// empresa que não respondeu (D30).
	p.falha.Em(PontoPartAntesDeGravar)

	// time.Now() cru, sem .In(FusoDasCidades()): este instante nunca é exibido,
	// só comparado com um prazo (D41), e In() descarta a leitura monotônica do
	// relógio. Com ela, o prazo de dúvida da fase 6A fica imune a ajuste de
	// relógio de parede. É o oposto do que a borda TCP faz, onde o instante vai
	// para a tela e o fuso importa.
	pernas, err := p.estado.Preparar(pedido, time.Now())
	if err != nil {
		return pernas, err
	}

	// D31: ponto part-apos-gravar (TF5). O PREPARADO está no log com fsync e o
	// assento está descontado, mas o voto SIM nunca saiu — o coordenador aborta
	// por prazo e não grava nada. É a assimetria que a terminação cooperativa
	// existe para resolver: na volta, a consulta descobre o abort presumido e
	// devolve o assento (seção 9.4).
	p.falha.Em(PontoPartAposGravar)
	return pernas, nil
}

// Confirmar aplica a decisão de confirmar e devolve a situação resultante
// (seção 4.4 da API).
func (p *Participante) Confirmar(txID string) (dominio.Situacao, error) {
	situacao, err := p.estado.Confirmar(txID)
	if err == nil {
		// D31: ponto part-apos-confirmar (TF7). O CONFIRMADO está no log e a
		// resposta não saiu, então o coordenador segue repetindo o CONFIRMAR
		// para quem já confirmou. A repetição é inofensiva pela idempotência do
		// txID (D28, regra 6), e é ela que destrava o CONCLUIDA.
		p.falha.Em(PontoPartAposConfirmar)
	}
	return situacao, err
}

// Abortar aplica a decisão de abortar, liberando os assentos em espera, e grava
// o veto da D38 quando a transação é desconhecida (seção 4.5 da API).
func (p *Participante) Abortar(txID string) (dominio.Situacao, error) {
	return p.estado.Abortar(txID)
}

// Cancelar aplica a decisão de cancelar (D39; seção 10 do PROJETO_P2.md;
// seção 4.7 da API), devolvendo os assentos em espera ou confirmados.
//
// Sem ponto de falha: TF8 (aviso-apos-registrar) é do lado de quem **envia**
// o aviso — o Entregador —, não deste lado, que só aplica e responde.
func (p *Participante) Cancelar(txID string) (dominio.Situacao, error) {
	return p.estado.CancelarParticipacao(txID)
}

// CancelarCaronaLedger é o CancelarCarona do motorista no modo ledger (D54;
// seção 7.2 do PROJETO_P3.md): retransmite `cancelarCarona` fora do lock e
// esperando o recibo, e só então aplica a cascata local (CancelarCaronaLedger
// do Estado), nos mesmos moldes do RESERVAR com ledger. Falha na chamada ao
// ledger não muda nada: nenhum assento foi tocado.
//
// motoristaEndereco é o endereço já associado ao usuário autenticado
// (CARTEIRA_REGISTRADA, D47); o TCP v3 (fase P3-4) o lê de
// dominio.Usuario.Endereco. assinatura é a CANCELAR_CARONA do cliente —
// nasce lá, nunca aqui (regra 9 do CLAUDE.md).
//
// Devolve os mesmos dois valores de dominio.Estado.CancelarCaronaLedger:
// quantas pernas locais foram canceladas nesta chamada e os avisos
// recém-criados — inclusive o LEDGER_CANCELAR_POR_CARONA de cada reserva
// decidida aqui —, para quem chamou entregá-los (regra 2).
func (p *Participante) CancelarCaronaLedger(ctx context.Context, caronaID, motoristaID string, motoristaEndereco common.Address, assinatura []byte, agora time.Time) (int, []dominio.Aviso, error) {
	ctxLedger, cancelar := context.WithTimeout(ctx, p.prazoLedger)
	_, err := p.ledger.CancelarCarona(ctxLedger, caronaID, motoristaEndereco, assinatura)
	cancelar()
	if err != nil {
		return 0, nil, err
	}
	return p.estado.CancelarCaronaLedger(caronaID, motoristaID, agora)
}

// Consultar responde a consulta da terminação cooperativa (seção 4.6 da API;
// seção 9.4), no papel que o prefixo do txID dá a esta empresa.
//
// Está no Participante, apesar de uma das respostas ser a do coordenador,
// porque esta é a porta única dos recursos de transação: a borda REST e a rede
// em memória entregam aqui, e nenhuma das duas precisa saber de que lado da
// transação esta empresa está. Quem decide o papel é o identificador, não quem
// chamou — a seção 4.6 é explícita em que a empresa do prefixo responde sempre
// como coordenadora, mesmo sendo também dona de algum trecho.
//
// Os dois lados são leituras diferentes do **mesmo** estado travado, e é por
// isso que nenhum dos dois precisa consultar o Coordenador: a decisão de uma
// transação é a reserva no log mais a marca de votação em memória, e as duas
// moram no Estado (seção 4.6).
//
// O erro é sentinela do domínio, como nos outros três recursos: só o caminho
// do participante pode falhar, e só porque o veto é uma **escrita** — se o
// fsync não acontece, a resposta DESCONHECIDA não pode sair (D22, regra 3).
func (p *Participante) Consultar(txID string) (RespostaConsulta, error) {
	empresaDoTx, err := dominio.EmpresaDoID(txID)
	if err != nil {
		return RespostaConsulta{}, err
	}

	if empresaDoTx == p.estado.Empresa() {
		// Somente leitura: o abort presumido não grava nada (D23).
		return RespostaConsulta{
			Papel:   PapelCoordenador,
			Decisao: p.estado.DecisaoDaTransacao(txID),
		}, nil
	}

	situacao, conhecida, err := p.estado.ConsultarParticipacao(txID)
	if err != nil {
		return RespostaConsulta{}, err
	}
	if !conhecida {
		// O veto já está no log: quando ConsultarParticipacao retorna, o fsync
		// aconteceu, e só então a resposta sai.
		return RespostaConsulta{Papel: PapelParticipante, Situacao: SituacaoDesconhecida}, nil
	}
	return RespostaConsulta{Papel: PapelParticipante, Situacao: string(situacao)}, nil
}
