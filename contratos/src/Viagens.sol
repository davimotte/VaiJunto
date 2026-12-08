// SPDX-License-Identifier: UNLICENSED
pragma solidity ^0.8.24;

import {Moeda} from "./Moeda.sol";

/// D50, D51, D52: o pedido do passageiro como participante do 2PC (seção 6)
/// e as regras de cancelamento (seção 7). Todo valor movido aqui é só
/// contabilidade em `saldo` (D49) — não há transferência de ETH nativo.
abstract contract Viagens is Moeda {
    enum Situacao {
        INEXISTENTE,
        BLOQUEADO,
        VINCULADO,
        CONCLUIDO,
        CANCELADO,
        ESTORNADO,
        VETADO
    }

    struct Pedido {
        address passageiro;
        string coordenador;
        uint256 valor;
        Situacao situacao;
        string txID;
        uint64 partida; // partida da 1ª perna (D52)
        uint64 chegada; // chegada da última perna (D51)
    }

    struct Perna {
        string caronaID;
        string empresa;
        address motorista;
        uint256 valor;
        uint64 partida;
        uint64 chegada;
    }

    /// D52: os prazos são parâmetros do construtor, fixados na implantação.
    uint256 public immutable antecedenciaCancelamento;
    uint256 public immutable janelaTardia;

    mapping(bytes32 => Pedido) public pedidos;
    mapping(bytes32 => bytes32) public pedidoDaViagem; // keccak(txID) -> pedidoID
    mapping(bytes32 => Perna[]) internal pernas;
    mapping(bytes32 => uint64) public caronaCanceladaEm; // keccak(caronaID) -> tempo do bloco (0 = não)

    /// D53: cancelamento tardio é um registro de reputação, mas a mutação
    /// acontece aqui, na mesma transação do cancelamento — Reputacao.sol
    /// soma estes contadores aos dela em `reputacaoDe` (ver nota no plano da
    /// fase P3-1: evita uma dependência circular entre os dois módulos).
    mapping(address => uint256) public cancelamentosTardiosDe;

    event Bloqueado(bytes32 indexed pedidoID, address indexed passageiro, uint256 valor);
    event Vinculado(bytes32 indexed pedidoID, bytes32 indexed txIDHash, string txID);
    event Estornado(bytes32 indexed pedidoID, address indexed passageiro, uint256 valor);
    event Vetado(bytes32 indexed pedidoID);
    event Concluido(bytes32 indexed txIDHash, string txID);
    event Pago(bytes32 indexed txIDHash, string txID, address indexed motorista, string empresa, uint256 valor);
    event ViagemCancelada(bytes32 indexed txIDHash, string txID, string motivo);
    event CaronaCancelada(bytes32 indexed caronaIDHash, string caronaID, address indexed motorista, uint64 quando);
    event CancelamentoTardio(address indexed quem, bytes32 indexed txIDHash, string motivo);

    constructor(uint256 _antecedenciaCancelamento, uint256 _janelaTardia) {
        antecedenciaCancelamento = _antecedenciaCancelamento;
        janelaTardia = _janelaTardia;
    }

    function pernasDe(bytes32 pedidoID) external view returns (Perna[] memory) {
        return pernas[pedidoID];
    }

    function situacaoDaViagem(string calldata txID) external view returns (Situacao) {
        return pedidos[pedidoDaViagem[keccak256(bytes(txID))]].situacao;
    }

    /// @notice Bloqueia o valor da reserva no saldo do passageiro (D50: o
    /// equivalente a PREPARADO no participante do ledger). Chamado pelo
    /// operador da empresa do passageiro, com a assinatura dele.
    function bloquear(bytes32 pedidoID, address passageiro, uint256 valor, string calldata coordenador, bytes calldata assinatura)
        external
    {
        require(_mesmaString(_empresaOperadora(), usuarios[passageiro].empresa), "viagens: empresa errada");

        Situacao situacaoAtual = pedidos[pedidoID].situacao;
        require(situacaoAtual != Situacao.VETADO, "viagens: pedido vetado");
        require(situacaoAtual == Situacao.INEXISTENTE, "viagens: pedido ja existe");

        bytes32 digest = digestBloquear(pedidoID, valor, coordenador);
        address signatario = _signatario(digest, assinatura);
        require(signatario == passageiro, "viagens: assinatura invalida");

        require(saldo[passageiro] >= valor, "viagens: saldo insuficiente");
        saldo[passageiro] -= valor;

        pedidos[pedidoID] = Pedido({
            passageiro: passageiro,
            coordenador: coordenador,
            valor: valor,
            situacao: Situacao.BLOQUEADO,
            txID: "",
            partida: 0,
            chegada: 0
        });
        emit Bloqueado(pedidoID, passageiro, valor);
    }

    /// @notice Liga o pedido bloqueado ao itinerário decidido pelo 2PC do
    /// P2 (D50). Idempotente: repetir com o mesmo `txID` não faz nada.
    function vincular(bytes32 pedidoID, string calldata txID, Perna[] calldata pernasDoPedido) external {
        Pedido storage pedido = pedidos[pedidoID];
        if (pedido.situacao == Situacao.VINCULADO) {
            return;
        }
        require(pedido.situacao == Situacao.BLOQUEADO, "viagens: pedido nao bloqueado");
        require(_mesmaString(_empresaOperadora(), pedido.coordenador), "viagens: empresa errada");
        require(pernasDoPedido.length > 0, "viagens: sem pernas");

        uint256 soma = 0;
        for (uint256 i = 0; i < pernasDoPedido.length; i++) {
            // seguro: o laço é limitado ao número de pernas de um itinerário, não a uma lista externa
            // forge-lint: disable-next-line(require-revert-in-loop)
            require(usuarios[pernasDoPedido[i].motorista].registrado, "viagens: motorista nao registrado");
            soma += pernasDoPedido[i].valor;
        }
        require(soma == pedido.valor, "viagens: soma das pernas diferente do valor");

        pedido.situacao = Situacao.VINCULADO;
        pedido.txID = txID;
        pedido.partida = pernasDoPedido[0].partida;
        pedido.chegada = pernasDoPedido[pernasDoPedido.length - 1].chegada;

        delete pernas[pedidoID];
        for (uint256 i = 0; i < pernasDoPedido.length; i++) {
            pernas[pedidoID].push(pernasDoPedido[i]);
        }

        bytes32 txIDHash = keccak256(bytes(txID));
        pedidoDaViagem[txIDHash] = pedidoID;
        emit Vinculado(pedidoID, txIDHash, txID);
    }

    /// @notice Devolve o valor bloqueado. D38 aplicado ao ledger: um pedido
    /// `INEXISTENTE` vira `VETADO`, para que um `bloquear` atrasado reverta
    /// em vez de prender dinheiro (TC-4).
    function estornar(bytes32 pedidoID) external {
        Pedido storage pedido = pedidos[pedidoID];
        Situacao situacaoAtual = pedido.situacao;

        if (situacaoAtual == Situacao.ESTORNADO || situacaoAtual == Situacao.VETADO) {
            return;
        }
        if (situacaoAtual == Situacao.INEXISTENTE) {
            pedido.situacao = Situacao.VETADO;
            emit Vetado(pedidoID);
            return;
        }
        require(situacaoAtual == Situacao.BLOQUEADO, "viagens: transicao invalida");

        pedido.situacao = Situacao.ESTORNADO;
        saldo[pedido.passageiro] += pedido.valor;
        emit Estornado(pedidoID, pedido.passageiro, pedido.valor);
    }

    /// @notice Paga todas as pernas na mesma transação, ou reverte inteira
    /// (D51, RL02). Qualquer conta pode chamar; só o tempo do bloco decide.
    function concluir(string calldata txID) external {
        bytes32 pedidoID = pedidoDaViagem[keccak256(bytes(txID))];
        Pedido storage pedido = pedidos[pedidoID];

        if (pedido.situacao == Situacao.CONCLUIDO) {
            return;
        }
        require(pedido.situacao == Situacao.VINCULADO, "viagens: pedido nao vinculado");
        // D52: o tempo do bloco é a autoridade combinada por 3 de 4 validadores, de propósito
        // forge-lint: disable-next-line(block-timestamp)
        require(block.timestamp >= pedido.chegada, "viagens: viagem ainda nao chegou");

        Perna[] storage pernasDoPedido = pernas[pedidoID];
        bytes32 txIDHash = keccak256(bytes(txID));
        for (uint256 i = 0; i < pernasDoPedido.length; i++) {
            saldo[pernasDoPedido[i].motorista] += pernasDoPedido[i].valor;
            emit Pago(txIDHash, txID, pernasDoPedido[i].motorista, pernasDoPedido[i].empresa, pernasDoPedido[i].valor);
        }
        pedido.situacao = Situacao.CONCLUIDO;
        emit Concluido(txIDHash, txID);
    }

    /// @notice Cancelamento binário do passageiro (D52): 100% de devolução
    /// com `antecedenciaCancelamento`, ou recusado — nunca parcial.
    function cancelar(string calldata txID, bytes calldata assinatura) external {
        bytes32 pedidoID = pedidoDaViagem[keccak256(bytes(txID))];
        Pedido storage pedido = pedidos[pedidoID];
        require(pedido.situacao == Situacao.VINCULADO, "viagens: pedido nao vinculado");

        bytes32 digest = digestCancelar(txID);
        address signatario = _signatario(digest, assinatura);
        require(signatario == pedido.passageiro, "viagens: assinatura invalida");

        // D52: o tempo do bloco é a autoridade combinada por 3 de 4 validadores, de propósito
        // forge-lint: disable-next-line(block-timestamp)
        require(block.timestamp + antecedenciaCancelamento <= pedido.partida, "viagens: prazo de cancelamento expirado");

        pedido.situacao = Situacao.CANCELADO;
        saldo[pedido.passageiro] += pedido.valor;

        bytes32 txIDHash = keccak256(bytes(txID));
        // forge-lint: disable-next-line(block-timestamp)
        if (pedido.partida - block.timestamp < janelaTardia) {
            cancelamentosTardiosDe[pedido.passageiro] += 1;
            emit CancelamentoTardio(pedido.passageiro, txIDHash, "PASSAGEIRO");
        }
        emit ViagemCancelada(txIDHash, txID, "PASSAGEIRO");
    }

    /// @notice O motorista marca a própria carona como cancelada (D52);
    /// o efeito sobre cada pedido vinculado vem depois, por
    /// `cancelarPorCarona`, uma reserva por vez.
    function cancelarCarona(string calldata caronaID, address motorista, bytes calldata assinatura) external {
        bytes32 caronaIDHash = keccak256(bytes(caronaID));
        require(caronaCanceladaEm[caronaIDHash] == 0, "viagens: carona ja cancelada");

        bytes32 digest = digestCancelarCarona(caronaID);
        address signatario = _signatario(digest, assinatura);
        require(signatario == motorista, "viagens: assinatura invalida");

        // seguro: uint64 só estoura em 2554, muito além do prazo deste consórcio
        // forge-lint: disable-next-line(unsafe-typecast)
        uint64 agora = uint64(block.timestamp);
        caronaCanceladaEm[caronaIDHash] = agora;
        emit CaronaCancelada(caronaIDHash, caronaID, motorista, agora);
    }

    /// @notice Aplica o cancelamento de uma carona marcada a um pedido
    /// vinculado que tem uma perna dela: 100% ao passageiro e, se for o
    /// caso, um único registro de cancelamento tardio do motorista.
    function cancelarPorCarona(string calldata txID, string calldata caronaID) external {
        bytes32 pedidoID = pedidoDaViagem[keccak256(bytes(txID))];
        Pedido storage pedido = pedidos[pedidoID];

        if (pedido.situacao == Situacao.CANCELADO) {
            return;
        }
        require(pedido.situacao == Situacao.VINCULADO, "viagens: pedido nao vinculado");

        bytes32 caronaIDHash = keccak256(bytes(caronaID));
        uint64 marcadoEm = caronaCanceladaEm[caronaIDHash];
        require(marcadoEm != 0, "viagens: carona nao cancelada");

        Perna[] storage pernasDoPedido = pernas[pedidoID];
        bool encontrada = false;
        address motorista = address(0);
        uint64 partidaDaPerna = 0;
        for (uint256 i = 0; i < pernasDoPedido.length; i++) {
            if (keccak256(bytes(pernasDoPedido[i].caronaID)) == caronaIDHash) {
                encontrada = true;
                motorista = pernasDoPedido[i].motorista;
                partidaDaPerna = pernasDoPedido[i].partida;
                break;
            }
        }
        require(encontrada, "viagens: carona nao pertence a viagem");

        pedido.situacao = Situacao.CANCELADO;
        saldo[pedido.passageiro] += pedido.valor;

        bytes32 txIDHash = keccak256(bytes(txID));
        if (partidaDaPerna > marcadoEm && partidaDaPerna - marcadoEm < janelaTardia) {
            cancelamentosTardiosDe[motorista] += 1;
            emit CancelamentoTardio(motorista, txIDHash, "MOTORISTA");
        }
        emit ViagemCancelada(txIDHash, txID, "CARONA");
    }
}
