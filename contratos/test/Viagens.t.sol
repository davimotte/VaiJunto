// SPDX-License-Identifier: UNLICENSED
pragma solidity ^0.8.24;

import {Base} from "./Base.t.sol";
import {Viagens} from "../src/Viagens.sol";

/// TC-1 a TC-9 (seção 12.2 do PROJETO_P3.md): escrow da reserva (D50),
/// liberação ao final da viagem (D51) e cancelamentos (D52).
contract ViagensTest is Base {
    /// @dev Calcula e assina o digest ANTES de qualquer `vm.expectRevert`:
    /// `vm.expectRevert` se aplica à próxima chamada externa, e `digestBloquear`
    /// (como as outras funções `digest...`) também é uma chamada externa.
    function _assinaturaBloquear(bytes32 pedidoID, uint256 valor, string memory coordenador, uint256 chaveAssinante)
        internal
        view
        returns (bytes memory)
    {
        bytes32 digest = consorcio.digestBloquear(pedidoID, valor, coordenador);
        return _assinar(chaveAssinante, digest);
    }

    function _bloquear(bytes32 pedidoID, uint256 valor, string memory coordenador, uint256 chaveAssinante) internal {
        bytes memory assinatura = _assinaturaBloquear(pedidoID, valor, coordenador, chaveAssinante);
        vm.prank(operadorVaijunto);
        consorcio.bloquear(pedidoID, maria, valor, coordenador, assinatura);
    }

    function _pernaDeJoao(uint64 partida, uint64 chegada, uint256 valor) internal view returns (Viagens.Perna[] memory) {
        Viagens.Perna[] memory pernas = new Viagens.Perna[](1);
        pernas[0] = Viagens.Perna({
            caronaID: "carona-1",
            empresa: "rotacapixaba",
            motorista: joao,
            valor: valor,
            partida: partida,
            chegada: chegada
        });
        return pernas;
    }

    function test_TC1_GastoDuploReverteOSegundo() public {
        _emitir(operadorVaijunto, maria, 1000);

        _bloquear(bytes32(uint256(1)), 600, "vaijunto", chaveMaria);
        assertEq(consorcio.saldo(maria), 400);

        bytes memory assinatura = _assinaturaBloquear(bytes32(uint256(2)), 600, "vaijunto", chaveMaria);
        vm.prank(operadorVaijunto);
        vm.expectRevert(bytes("viagens: saldo insuficiente"));
        consorcio.bloquear(bytes32(uint256(2)), maria, 600, "vaijunto", assinatura);

        // I-P3-1: nada foi criado nem destruído fora do emitir.
        assertEq(consorcio.saldo(maria), 400);
        assertEq(consorcio.emitidoTotal(), 1000);
    }

    function test_TC2_BloquearComAssinaturaErradaReverte() public {
        _emitir(operadorVaijunto, maria, 1000);
        bytes memory assinatura = _assinaturaBloquear(bytes32(uint256(1)), 600, "vaijunto", chaveOutro);
        vm.prank(operadorVaijunto);
        vm.expectRevert(bytes("viagens: assinatura invalida"));
        consorcio.bloquear(bytes32(uint256(1)), maria, 600, "vaijunto", assinatura);
    }

    function test_TC3_MesmoPedidoIDDuasVezesReverteOSegundo() public {
        _emitir(operadorVaijunto, maria, 1000);
        _bloquear(bytes32(uint256(1)), 600, "vaijunto", chaveMaria);

        bytes memory assinatura = _assinaturaBloquear(bytes32(uint256(1)), 100, "vaijunto", chaveMaria);
        vm.prank(operadorVaijunto);
        vm.expectRevert(bytes("viagens: pedido ja existe"));
        consorcio.bloquear(bytes32(uint256(1)), maria, 100, "vaijunto", assinatura);
    }

    function test_TC4_EstornarAntesDoBloquearVetaOBloquearAtrasado() public {
        _emitir(operadorVaijunto, maria, 1000);
        bytes32 pedidoID = bytes32(uint256(1));

        consorcio.estornar(pedidoID);
        assertEq(uint8(consorcio.situacaoDaViagem("txid-nunca-existiu")), uint8(Viagens.Situacao.INEXISTENTE));

        bytes memory assinatura = _assinaturaBloquear(pedidoID, 600, "vaijunto", chaveMaria);
        vm.prank(operadorVaijunto);
        vm.expectRevert(bytes("viagens: pedido vetado"));
        consorcio.bloquear(pedidoID, maria, 600, "vaijunto", assinatura);

        // o dinheiro nunca saiu do saldo da passageira.
        assertEq(consorcio.saldo(maria), 1000);
    }

    function test_TC5_VincularComSomaDiferenteReverte() public {
        _emitir(operadorVaijunto, maria, 1000);
        bytes32 pedidoID = bytes32(uint256(1));
        _bloquear(pedidoID, 600, "vaijunto", chaveMaria);

        Viagens.Perna[] memory pernas = _pernaDeJoao(uint64(block.timestamp + 2 hours), uint64(block.timestamp + 3 hours), 500);

        vm.prank(operadorVaijunto);
        vm.expectRevert(bytes("viagens: soma das pernas diferente do valor"));
        consorcio.vincular(pedidoID, "tx-1", pernas);
    }

    function test_TC6_VincularEEstornarSaoIdempotentes() public {
        _emitir(operadorVaijunto, maria, 1000);

        // bloqueado -> estornado -> estornar de novo não faz nada.
        bytes32 pedidoA = bytes32(uint256(1));
        _bloquear(pedidoA, 600, "vaijunto", chaveMaria);
        consorcio.estornar(pedidoA);
        assertEq(consorcio.saldo(maria), 1000);
        consorcio.estornar(pedidoA); // idempotente, não reverte
        assertEq(consorcio.saldo(maria), 1000);

        // bloqueado -> vinculado -> vincular de novo não faz nada; estornar reverte.
        bytes32 pedidoB = bytes32(uint256(2));
        _bloquear(pedidoB, 600, "vaijunto", chaveMaria);
        Viagens.Perna[] memory pernas = _pernaDeJoao(uint64(block.timestamp + 2 hours), uint64(block.timestamp + 3 hours), 600);

        vm.prank(operadorVaijunto);
        consorcio.vincular(pedidoB, "tx-2", pernas);
        assertEq(uint8(consorcio.situacaoDaViagem("tx-2")), uint8(Viagens.Situacao.VINCULADO));

        vm.prank(operadorVaijunto);
        consorcio.vincular(pedidoB, "tx-2", pernas); // idempotente, não reverte

        vm.expectRevert(bytes("viagens: transicao invalida"));
        consorcio.estornar(pedidoB);
    }

    function test_TC7_ConcluirAntesEDepoisDaChegada() public {
        _emitir(operadorVaijunto, maria, 1000);
        bytes32 pedidoID = bytes32(uint256(1));
        _bloquear(pedidoID, 600, "vaijunto", chaveMaria);

        uint64 partida = uint64(block.timestamp + 2 hours);
        uint64 chegada = uint64(block.timestamp + 3 hours);
        Viagens.Perna[] memory pernas = _pernaDeJoao(partida, chegada, 600);
        vm.prank(operadorVaijunto);
        consorcio.vincular(pedidoID, "tx-1", pernas);

        vm.expectRevert(bytes("viagens: viagem ainda nao chegou"));
        consorcio.concluir("tx-1");

        vm.warp(chegada);
        consorcio.concluir("tx-1");
        assertEq(consorcio.saldo(joao), 600);
        assertEq(uint8(consorcio.situacaoDaViagem("tx-1")), uint8(Viagens.Situacao.CONCLUIDO));

        consorcio.concluir("tx-1"); // idempotente: não paga de novo
        assertEq(consorcio.saldo(joao), 600);
    }

    function test_TC8_CancelarComAntecedenciasDiferentes() public {
        _emitir(operadorVaijunto, maria, 3000);
        uint256 t0 = block.timestamp;

        // 2h de antecedência: aceito, com tardio (falta menos que 24h).
        bytes32 pedidoA = bytes32(uint256(1));
        _bloquear(pedidoA, 600, "vaijunto", chaveMaria);
        _vincularComPartida(pedidoA, "tx-2h", t0 + 2 hours, 600);
        bytes32 digestA = consorcio.digestCancelar("tx-2h");
        consorcio.cancelar("tx-2h", _assinar(chaveMaria, digestA));
        assertEq(uint8(consorcio.situacaoDaViagem("tx-2h")), uint8(Viagens.Situacao.CANCELADO));
        assertEq(consorcio.cancelamentosTardiosDe(maria), 1);

        // 30 min de antecedência: recusado.
        bytes32 pedidoB = bytes32(uint256(2));
        _bloquear(pedidoB, 600, "vaijunto", chaveMaria);
        _vincularComPartida(pedidoB, "tx-30min", t0 + 30 minutes, 600);
        bytes32 digestB = consorcio.digestCancelar("tx-30min");
        vm.expectRevert(bytes("viagens: prazo de cancelamento expirado"));
        consorcio.cancelar("tx-30min", _assinar(chaveMaria, digestB));

        // 25h de antecedência: aceito, sem tardio.
        bytes32 pedidoC = bytes32(uint256(3));
        _bloquear(pedidoC, 600, "vaijunto", chaveMaria);
        _vincularComPartida(pedidoC, "tx-25h", t0 + 25 hours, 600);
        bytes32 digestC = consorcio.digestCancelar("tx-25h");
        consorcio.cancelar("tx-25h", _assinar(chaveMaria, digestC));
        assertEq(uint8(consorcio.situacaoDaViagem("tx-25h")), uint8(Viagens.Situacao.CANCELADO));
        assertEq(consorcio.cancelamentosTardiosDe(maria), 1); // não mudou
    }

    function test_TC9_CancelarCaronaEPorCaronaDevolveETardiaUmaVez() public {
        _emitir(operadorVaijunto, maria, 1000);
        bytes32 pedidoID = bytes32(uint256(1));
        _bloquear(pedidoID, 600, "vaijunto", chaveMaria);

        uint256 t0 = block.timestamp;
        _vincularComPartida(pedidoID, "tx-1", t0 + 2 hours, 600);

        bytes32 digestCarona = consorcio.digestCancelarCarona("carona-1");
        consorcio.cancelarCarona("carona-1", joao, _assinar(chaveJoao, digestCarona));

        consorcio.cancelarPorCarona("tx-1", "carona-1");
        assertEq(uint8(consorcio.situacaoDaViagem("tx-1")), uint8(Viagens.Situacao.CANCELADO));
        assertEq(consorcio.saldo(maria), 1000);
        assertEq(consorcio.cancelamentosTardiosDe(joao), 1);

        consorcio.cancelarPorCarona("tx-1", "carona-1"); // idempotente: não registra tardio de novo
        assertEq(consorcio.cancelamentosTardiosDe(joao), 1);
        assertEq(consorcio.saldo(maria), 1000);
    }

    function _vincularComPartida(bytes32 pedidoID, string memory txID, uint256 partida, uint256 valor) internal {
        Viagens.Perna[] memory pernas = _pernaDeJoao(uint64(partida), uint64(partida + 1 hours), valor);
        vm.prank(operadorVaijunto);
        consorcio.vincular(pedidoID, txID, pernas);
    }
}
