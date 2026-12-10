package protocolo

import "time"

// Structs do campo "dados" de cada operação (PROTOCOL.md, seção 5).
//
// Convenções de tipo (seção 3): instantes são time.Time (serializados em
// RFC 3339 pelo encoding/json), a data da busca é string "AAAA-MM-DD", e
// dinheiro é sempre int em centavos.

// PingResposta — seção 5.1.
type PingResposta struct {
	ServidorEm time.Time `json:"servidor_em"`
}

// LoginRequisicao e LoginResposta — seção 5.2.
type LoginRequisicao struct {
	Usuario string `json:"usuario"`
	Senha   string `json:"senha"`
}

type LoginResposta struct {
	Usuario string `json:"usuario"`
	Nome    string `json:"nome"`
	Perfil  string `json:"perfil"`

	// Endereco e Ledger são do protocolo v3 (seção 11.1 do PROJETO_P3.md):
	// vazio/nil no modo P2 (D54) ou enquanto o usuário não registrou a
	// carteira. É com chain_id e contrato que o cliente monta os mesmos
	// digests do servidor (seção 5.5) sem precisar de configuração própria.
	Endereco string      `json:"endereco,omitempty"`
	Ledger   *LedgerInfo `json:"ledger,omitempty"`
}

// LedgerInfo — seção 11.1 do PROJETO_P3.md.
type LedgerInfo struct {
	ChainID  int64  `json:"chain_id"`
	Contrato string `json:"contrato"`
}

// Parada é um ponto da rota de PUBLICAR_CARONA: a cidade e o instante em que
// o carro passa por ela. Há um único horário por parada, sem espera no local
// (D09).
//
// Cidade e horário andam juntos num objeto, e não em duas listas paralelas,
// para que "mais cidades que horários" nem seja representável na requisição.
type Parada struct {
	Cidade  string    `json:"cidade"`
	Horario time.Time `json:"horario"`
}

// PublicarCaronaRequisicao e PublicarCaronaResposta — seção 5.4.
//
// PrecosCentavos[t] é o preço do trecho entre Paradas[t] e Paradas[t+1].
type PublicarCaronaRequisicao struct {
	Paradas        []Parada `json:"paradas"`
	Assentos       int      `json:"assentos"`
	PrecosCentavos []int    `json:"precos_centavos"`
}

type PublicarCaronaResposta struct {
	CaronaID string      `json:"carona_id"`
	Rota     []string    `json:"rota"`
	Horarios []time.Time `json:"horarios"`
}

// ListarMinhasCaronasRequisicao e ListarMinhasCaronasResposta — seção 5.5.
type ListarMinhasCaronasRequisicao struct {
	IncluirCanceladas bool `json:"incluir_canceladas"`
}

type TrechoResumo struct {
	Indice        int    `json:"indice"`
	Origem        string `json:"origem"`
	Destino       string `json:"destino"`
	PrecoCentavos int    `json:"preco_centavos"`
	Livres        int    `json:"livres"`
}

type CaronaResumo struct {
	CaronaID  string         `json:"carona_id"`
	Rota      []string       `json:"rota"`
	Horarios  []time.Time    `json:"horarios"`
	Assentos  int            `json:"assentos"`
	Cancelada bool           `json:"cancelada"`
	Trechos   []TrechoResumo `json:"trechos"`
}

type ListarMinhasCaronasResposta struct {
	Caronas []CaronaResumo `json:"caronas"`
}

// DetalharCaronaRequisicao e DetalharCaronaResposta — seção 5.6.
type DetalharCaronaRequisicao struct {
	CaronaID string `json:"carona_id"`
}

type PassageiroTrecho struct {
	ReservaID string `json:"reserva_id"`
	Usuario   string `json:"usuario"`
	Nome      string `json:"nome"`

	// Endereco é do protocolo v3 (seção 11.1 do PROJETO_P3.md): o endereço
	// do passageiro no ledger, vazio sem carteira registrada. É dele que o
	// motorista lê quem denunciar ou cuja ausência registrar.
	Endereco string `json:"endereco,omitempty"`
}

type TrechoDetalhado struct {
	Indice      int                `json:"indice"`
	Origem      string             `json:"origem"`
	Destino     string             `json:"destino"`
	Livres      int                `json:"livres"`
	Passageiros []PassageiroTrecho `json:"passageiros"`
}

type DetalharCaronaResposta struct {
	CaronaID string            `json:"carona_id"`
	Trechos  []TrechoDetalhado `json:"trechos"`
}

// CancelarCaronaRequisicao e CancelarCaronaResposta — seção 5.7.
type CancelarCaronaRequisicao struct {
	CaronaID string `json:"carona_id"`

	// Assinatura é a mensagem CANCELAR_CARONA (seção 11.1 do PROJETO_P3.md),
	// obrigatória com ledger e ignorada sem.
	Assinatura string `json:"assinatura,omitempty"`
}

type CancelarCaronaResposta struct {
	CaronaID           string `json:"carona_id"`
	ReservasCanceladas int    `json:"reservas_canceladas"`
}

// BuscarItinerariosRequisicao e BuscarItinerariosResposta — seção 5.8.
type BuscarItinerariosRequisicao struct {
	Origem  string `json:"origem"`
	Destino string `json:"destino"`
	Data    string `json:"data"`
}

type TrechoItinerario struct {
	CaronaID      string    `json:"carona_id"`
	Empresa       string    `json:"empresa"`
	Motorista     string    `json:"motorista"`
	De            int       `json:"de"`
	Ate           int       `json:"ate"`
	Origem        string    `json:"origem"`
	Destino       string    `json:"destino"`
	Partida       time.Time `json:"partida"`
	Chegada       time.Time `json:"chegada"`
	PrecoCentavos int       `json:"preco_centavos"`
}

type Itinerario struct {
	PrecoTotalCentavos int                `json:"preco_total_centavos"`
	Partida            time.Time          `json:"partida"`
	Chegada            time.Time          `json:"chegada"`
	Baldeacoes         int                `json:"baldeacoes"`
	Trechos            []TrechoItinerario `json:"trechos"`
}

type BuscarItinerariosResposta struct {
	Itinerarios []Itinerario `json:"itinerarios"`

	// Parcial diz que a busca não ouviu todas as empresas do consórcio, e
	// EmpresasIndisponiveis nomeia as que faltaram (PROJETO_P2.md, seção 6,
	// passo 7; D26). Resultado parcial é resposta OK, não erro: os itinerários
	// que vieram são válidos, e o passageiro precisa saber que podem existir
	// outros.
	//
	// A lista nunca sai como null: o cliente que a percorre não deve precisar
	// de um if antes do laço. Quem monta a resposta a cria vazia.
	Parcial               bool     `json:"parcial"`
	EmpresasIndisponiveis []string `json:"empresas_indisponiveis"`
}

// ReservarRequisicao e ReservarResposta — seção 5.9.
type ItemReserva struct {
	CaronaID string `json:"carona_id"`
	De       int    `json:"de"`
	Ate      int    `json:"ate"`
}

type ReservarRequisicao struct {
	Trechos []ItemReserva `json:"trechos"`

	// Pedido é obrigatório com ledger e ignorado sem (seção 11.1 do
	// PROJETO_P3.md; D50).
	Pedido *PedidoLedger `json:"pedido,omitempty"`
}

// PedidoLedger é o bloqueio assinado pelo passageiro (seção 5.5 do
// PROJETO_P3.md, mensagem BLOQUEAR). Assinatura vem em hex ("0x" + 130
// algarismos, os 65 bytes de carteira.Assinar).
type PedidoLedger struct {
	PedidoID      string `json:"pedido_id"`
	ValorCentavos int    `json:"valor_centavos"`
	Assinatura    string `json:"assinatura"`
}

type ReservarResposta struct {
	ReservaID          string `json:"reserva_id"`
	PrecoTotalCentavos int    `json:"preco_total_centavos"`
}

// SemAssentoDados é o "dados" da resposta de erro CodigoSemAssento.
type SemAssentoDados struct {
	CaronaID     string `json:"carona_id"`
	IndiceTrecho int    `json:"indice_trecho"`
}

// ConflitoHorarioDados é o "dados" da resposta de erro CodigoConflitoHorario.
type ConflitoHorarioDados struct {
	ReservaID string `json:"reserva_id"`
}

// ListarMinhasReservasRequisicao e ListarMinhasReservasResposta — seção 5.10.
type ListarMinhasReservasRequisicao struct {
	IncluirCanceladas bool `json:"incluir_canceladas"`
}

type TrechoReserva struct {
	CaronaID string `json:"carona_id"`
	// Empresa é a dona da carona desta perna (seção 5.6 do PROJETO_P2.md).
	//
	// Vem da cópia que a reserva guarda (D42), e não de uma consulta ao dono:
	// é justamente o que permite listar as reservas com um par fora do ar.
	Empresa   string `json:"empresa"`
	Motorista string `json:"motorista"`
	// Endereco é do protocolo v3 (seção 11.1 do PROJETO_P3.md): o endereço
	// do motorista no ledger, vazio sem carteira registrada. É dele que o
	// passageiro assina AVALIAR (D53) — o único jeito de ele saber esse
	// endereço sem perguntar ao motorista.
	Endereco      string    `json:"endereco,omitempty"`
	Origem        string    `json:"origem"`
	Destino       string    `json:"destino"`
	Partida       time.Time `json:"partida"`
	Chegada       time.Time `json:"chegada"`
	PrecoCentavos int       `json:"preco_centavos"`
}

type ReservaResumo struct {
	ReservaID          string          `json:"reserva_id"`
	Ativa              bool            `json:"ativa"`
	CriadaEm           time.Time       `json:"criada_em"`
	PrecoTotalCentavos int             `json:"preco_total_centavos"`
	Partida            time.Time       `json:"partida"`
	Chegada            time.Time       `json:"chegada"`
	Trechos            []TrechoReserva `json:"trechos"`

	// Pagamento é a situação do pedido no ledger (seção 11.1 do
	// PROJETO_P3.md), vazio no modo P2.
	Pagamento string `json:"pagamento,omitempty"`
}

type ListarMinhasReservasResposta struct {
	Reservas []ReservaResumo `json:"reservas"`
}

// CancelarReservaRequisicao e CancelarReservaResposta — seção 5.11.
type CancelarReservaRequisicao struct {
	ReservaID string `json:"reserva_id"`

	// Assinatura é a mensagem CANCELAR (seção 11.1 do PROJETO_P3.md),
	// obrigatória com ledger e ignorada sem.
	Assinatura string `json:"assinatura,omitempty"`
}

type CancelarReservaResposta struct {
	ReservaID string `json:"reserva_id"`
}

// PrazoCancelamentoExpiradoDados é o "dados" da resposta de erro
// CodigoPrazoCancelamentoExpirado.
type PrazoCancelamentoExpiradoDados struct {
	Partida time.Time `json:"partida"`
}

// Operações novas do protocolo v3 (seção 11.2 do PROJETO_P3.md).

// RegistrarCarteiraRequisicao e RegistrarCarteiraResposta — seção 8.1.
//
// AssinaturaMigracao vem vazia na primeira tentativa; se o servidor
// responder MIGRACAO_NECESSARIA (com o nonce em MigracaoNecessariaDados), o
// CLI assina MIGRAR com esse nonce e reenvia com o campo preenchido.
type RegistrarCarteiraRequisicao struct {
	Endereco           string `json:"endereco"`
	Assinatura         string `json:"assinatura"`
	AssinaturaMigracao string `json:"assinatura_migracao,omitempty"`
}

type RegistrarCarteiraResposta struct {
	Endereco string `json:"endereco"`
}

// MigracaoNecessariaDados é o "dados" da resposta de erro
// CodigoMigracaoNecessaria.
type MigracaoNecessariaDados struct {
	EmpresaAtual string `json:"empresa_atual"`
	Nonce        int64  `json:"nonce"`
}

// ConsultarSaldoResposta.
type ConsultarSaldoResposta struct {
	SaldoCentavos int `json:"saldo_centavos"`
}

// ComprarCreditosRequisicao e ComprarCreditosResposta: simula o pagamento
// externo (seção 11.2 do PROJETO_P3.md) e emite créditos para o próprio
// passageiro autenticado.
type ComprarCreditosRequisicao struct {
	ValorCentavos int `json:"valor_centavos"`
}

type ComprarCreditosResposta struct {
	SaldoCentavos int `json:"saldo_centavos"`
}

// AvaliarRequisicao e AvaliarResposta: avaliação do motorista de um trecho de
// uma viagem concluída (D53, mensagem AVALIAR).
type AvaliarRequisicao struct {
	ReservaID  string `json:"reserva_id"`
	CaronaID   string `json:"carona_id"`
	Nota       int    `json:"nota"`
	Assinatura string `json:"assinatura"`
}

type AvaliarResposta struct{}

// RegistrarAusenciaRequisicao e RegistrarAusenciaResposta: o motorista
// registra a ausência de um passageiro (D53, mensagem AUSENCIA).
type RegistrarAusenciaRequisicao struct {
	ReservaID  string `json:"reserva_id"`
	Assinatura string `json:"assinatura"`
}

type RegistrarAusenciaResposta struct{}

// DenunciarRequisicao e DenunciarResposta (D53, mensagem DENUNCIAR).
type DenunciarRequisicao struct {
	ReservaID  string `json:"reserva_id"`
	Alvo       string `json:"alvo"`
	Motivo     int    `json:"motivo"`
	Assinatura string `json:"assinatura"`
}

type DenunciarResposta struct{}

// ConsultarReputacaoRequisicao e ConsultarReputacaoResposta — contadores
// públicos de reputação (D53).
type ConsultarReputacaoRequisicao struct {
	Endereco string `json:"endereco"`
}

type ConsultarReputacaoResposta struct {
	// Nome vem vazio quando o endereço não é de nenhum usuário desta
	// empresa (D32): é o caso comum de consultar o motorista de outra
	// empresa da federação, cujo cadastro este servidor não tem.
	Nome                 string  `json:"nome"`
	Avaliacoes           int     `json:"avaliacoes"`
	MediaNotas           float64 `json:"media_notas"`
	Ausencias            int     `json:"ausencias"`
	CancelamentosTardios int     `json:"cancelamentos_tardios"`
	Denuncias            int     `json:"denuncias"`
}
