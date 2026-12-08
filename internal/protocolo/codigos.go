package protocolo

// Códigos de erro do campo "codigo" da Resposta (PROTOCOL.md, seção 6).
const (
	CodigoJSONInvalido              = "JSON_INVALIDO"
	CodigoEnvelopeInvalido          = "ENVELOPE_INVALIDO"
	CodigoTipoDesconhecido          = "TIPO_DESCONHECIDO"
	CodigoCampoInvalido             = "CAMPO_INVALIDO"
	CodigoNaoAutenticado            = "NAO_AUTENTICADO"
	CodigoJaAutenticado             = "JA_AUTENTICADO"
	CodigoCredenciaisInvalidas      = "CREDENCIAIS_INVALIDAS"
	CodigoPerfilIncorreto           = "PERFIL_INCORRETO"
	CodigoCidadeDesconhecida        = "CIDADE_DESCONHECIDA"
	CodigoRotaInvalida              = "ROTA_INVALIDA"
	CodigoPartidaInvalida           = "PARTIDA_INVALIDA"
	CodigoCaronaNaoEncontrada       = "CARONA_NAO_ENCONTRADA"
	CodigoCaronaCancelada           = "CARONA_CANCELADA"
	CodigoNaoEDono                  = "NAO_E_DONO"
	CodigoItinerarioInvalido        = "ITINERARIO_INVALIDO"
	CodigoSemAssento                = "SEM_ASSENTO"
	CodigoConflitoHorario           = "CONFLITO_HORARIO"
	CodigoReservaNaoEncontrada      = "RESERVA_NAO_ENCONTRADA"
	CodigoReservaJaCancelada        = "RESERVA_JA_CANCELADA"
	CodigoPrazoCancelamentoExpirado = "PRAZO_CANCELAMENTO_EXPIRADO"
	CodigoErroInterno               = "ERRO_INTERNO"

	// Códigos do P2 (seção 5.6 do PROJETO_P2.md).
	//
	// CodigoReservaEmAndamento é a D35: o passageiro já tem uma reserva em
	// andamento. CodigoEmpresaIndisponivel é a queda de um dono detectada por
	// timeout (D30): nenhum assento fica preso, o coordenador aborta.
	CodigoReservaEmAndamento  = "RESERVA_EM_ANDAMENTO"
	CodigoEmpresaIndisponivel = "EMPRESA_INDISPONIVEL"

	// CodigoDisputaPerdida é a D36: as três tentativas do wait-die se
	// esgotaram, ou o prazo de votação acabou com um participante ainda
	// pedindo para esperar (seções 8.5 e 5.2 do API_CONSORCIO.md). É o limite
	// assumido da ausência de inanição: sob contenção extrema o passageiro
	// recebe isto em vez de esperar indefinidamente. Nenhum assento fica
	// preso.
	CodigoDisputaPerdida = "DISPUTA_PERDIDA"

	// CodigoCaronaEmTransacao é a recusa do motorista cancelar uma carona com
	// alguma participação em PREPARADO usando-a (D39, seção 10.2). Cancelar
	// não pode abortar quem já votou SIM, então a operação é recusada por
	// inteiro; o motorista tenta de novo em alguns segundos.
	CodigoCaronaEmTransacao = "CARONA_EM_TRANSACAO"

	// Códigos do P3 (seção 11.3 do PROJETO_P3.md), com ledger: nascem da
	// reversão do contrato ou da sua indisponibilidade, retransmitidas pelo
	// coordenador (D50).
	CodigoSaldoInsuficiente     = "SALDO_INSUFICIENTE"
	CodigoAssinaturaInvalida    = "ASSINATURA_INVALIDA"
	CodigoLedgerIndisponivel    = "LEDGER_INDISPONIVEL"
	CodigoCarteiraNaoRegistrada = "CARTEIRA_NAO_REGISTRADA"

	// Códigos da fase P3-4 (seção 11.3 do PROJETO_P3.md).
	//
	// CodigoIdentidadeJaRegistrada: o hash(CPF‖sal) já está ligado a OUTRO
	// endereço — quem tenta fugir do próprio histórico com uma chave nova
	// (D53, TC-11).
	CodigoIdentidadeJaRegistrada = "IDENTIDADE_JA_REGISTRADA"
	// CodigoRegistroRecusado: uma regra de reputação foi violada (viagem não
	// concluída, avaliação repetida, nota fora de [1,5]...).
	CodigoRegistroRecusado = "REGISTRO_RECUSADO"
	// CodigoOperacaoIndisponivel: a operação exige ledger, e o servidor está
	// em modo P2 (D54).
	CodigoOperacaoIndisponivel = "OPERACAO_INDISPONIVEL"
	// CodigoMigracaoNecessaria: o endereço já está registrado em OUTRA
	// empresa (mesmo hash); o CLI precisa assinar MIGRAR com o nonce em
	// MigracaoNecessariaDados e reenviar REGISTRAR_CARTEIRA com
	// assinatura_migracao preenchida (seção 8.1 do PROJETO_P3.md; detalhe de
	// implementação acrescentado nesta fase, não previsto explicitamente na
	// tabela da seção 11.3 original).
	CodigoMigracaoNecessaria = "MIGRACAO_NECESSARIA"
)
