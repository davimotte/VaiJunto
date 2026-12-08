// SPDX-License-Identifier: UNLICENSED
pragma solidity ^0.8.24;

import {Viagens} from "./Viagens.sol";

/// D53: reputação por endereço, sempre ligada a uma viagem real (`txID`).
/// Ninguém apaga nem edita — não há função de remoção.
abstract contract Reputacao is Viagens {
    struct Contadores {
        uint256 somaNotas;
        uint256 avaliacoes;
        uint256 ausencias;
        uint256 denuncias;
    }

    /// Struct de leitura devolvida por `reputacaoDe`. O campo
    /// `cancelamentosTardios` vem de `cancelamentosTardiosDe`, em
    /// Viagens.sol (nota de arquitetura na fase P3-1).
    struct ReputacaoDe {
        uint256 somaNotas;
        uint256 avaliacoes;
        uint256 ausencias;
        uint256 cancelamentosTardios;
        uint256 denuncias;
    }

    mapping(address => Contadores) internal contadores;

    /// Guardas de unicidade (D53): uma avaliação por (viagem, motorista),
    /// uma ausência por (viagem, motorista), uma denúncia por (viagem,
    /// autor, alvo).
    mapping(bytes32 => mapping(address => bool)) internal avaliado;
    mapping(bytes32 => mapping(address => bool)) internal ausenteRegistrado;
    mapping(bytes32 => mapping(address => mapping(address => bool))) internal denunciado;

    event Avaliado(bytes32 indexed txIDHash, string txID, address indexed passageiro, address indexed motorista, uint8 nota);
    event AusenciaRegistrada(bytes32 indexed txIDHash, string txID, address indexed motorista);
    event Denunciado(bytes32 indexed txIDHash, string txID, address indexed autor, address indexed alvo, uint8 motivo);

    function reputacaoDe(address usuario) external view returns (ReputacaoDe memory) {
        Contadores memory c = contadores[usuario];
        return ReputacaoDe({
            somaNotas: c.somaNotas,
            avaliacoes: c.avaliacoes,
            ausencias: c.ausencias,
            cancelamentosTardios: cancelamentosTardiosDe[usuario],
            denuncias: c.denuncias
        });
    }

    function _pedidoConcluido(string calldata txID) internal view returns (bytes32 pedidoID, Pedido storage pedido) {
        pedidoID = pedidoDaViagem[keccak256(bytes(txID))];
        pedido = pedidos[pedidoID];
        require(pedido.situacao == Situacao.CONCLUIDO, "reputacao: viagem nao concluida");
    }

    function _motoristaDaViagem(bytes32 pedidoID, address motorista) internal view returns (bool) {
        Perna[] storage pernasDoPedido = pernas[pedidoID];
        for (uint256 i = 0; i < pernasDoPedido.length; i++) {
            if (pernasDoPedido[i].motorista == motorista) {
                return true;
            }
        }
        return false;
    }

    /// @notice O passageiro avalia um motorista que dirigiu uma perna da
    /// viagem já concluída, uma vez por (viagem, motorista), nota de 1 a 5.
    function avaliar(string calldata txID, address motorista, uint8 nota, bytes calldata assinatura) external {
        (bytes32 pedidoID, Pedido storage pedido) = _pedidoConcluido(txID);

        bytes32 digest = digestAvaliar(txID, motorista, nota);
        address signatario = _signatario(digest, assinatura);
        require(signatario == pedido.passageiro, "reputacao: assinatura invalida");

        require(nota >= 1 && nota <= 5, "reputacao: nota invalida");
        require(_motoristaDaViagem(pedidoID, motorista), "reputacao: motorista nao dirigiu a viagem");

        bytes32 txIDHash = keccak256(bytes(txID));
        require(!avaliado[txIDHash][motorista], "reputacao: ja avaliado");
        avaliado[txIDHash][motorista] = true;

        contadores[motorista].somaNotas += nota;
        contadores[motorista].avaliacoes += 1;
        emit Avaliado(txIDHash, txID, pedido.passageiro, motorista, nota);
    }

    /// @notice O motorista registra a ausência do passageiro no embarque de
    /// uma perna sua, depois que a partida já passou, uma vez por viagem.
    function registrarAusencia(string calldata txID, address motorista, bytes calldata assinatura) external {
        (bytes32 pedidoID, Pedido storage pedido) = _pedidoConcluido(txID);

        bytes32 digest = digestAusencia(txID, motorista);
        address signatario = _signatario(digest, assinatura);
        require(signatario == motorista, "reputacao: assinatura invalida");
        require(_motoristaDaViagem(pedidoID, motorista), "reputacao: motorista nao dirigiu a viagem");

        bytes32 txIDHash = keccak256(bytes(txID));
        require(!ausenteRegistrado[txIDHash][motorista], "reputacao: ausencia ja registrada");
        ausenteRegistrado[txIDHash][motorista] = true;

        contadores[pedido.passageiro].ausencias += 1;
        emit AusenciaRegistrada(txIDHash, txID, motorista);
    }

    /// @notice Passageiro ou motorista da viagem denuncia outro
    /// participante dela, uma vez por (viagem, autor, alvo).
    function denunciar(string calldata txID, address autor, address alvo, uint8 motivo, bytes calldata assinatura)
        external
    {
        (bytes32 pedidoID, Pedido storage pedido) = _pedidoConcluido(txID);
        require(autor != alvo, "reputacao: autor e alvo iguais");

        address signatario = _signatario(digestDenunciar(txID, alvo, motivo), assinatura);
        require(signatario == autor, "reputacao: assinatura invalida");

        require(_participaDaViagem(pedido, pedidoID, autor), "reputacao: autor nao participa da viagem");
        require(_participaDaViagem(pedido, pedidoID, alvo), "reputacao: alvo nao participa da viagem");

        bytes32 txIDHash = keccak256(bytes(txID));
        require(!denunciado[txIDHash][autor][alvo], "reputacao: ja denunciado");
        denunciado[txIDHash][autor][alvo] = true;

        contadores[alvo].denuncias += 1;
        emit Denunciado(txIDHash, txID, autor, alvo, motivo);
    }

    function _participaDaViagem(Pedido storage pedido, bytes32 pedidoID, address quem) internal view returns (bool) {
        return quem == pedido.passageiro || _motoristaDaViagem(pedidoID, quem);
    }
}
