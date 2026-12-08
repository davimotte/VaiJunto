// SPDX-License-Identifier: UNLICENSED
pragma solidity ^0.8.24;

import {Base} from "./Base.t.sol";
import {Viagens} from "../src/Viagens.sol";

/// TC-10 (seção 12.2): D53 — avaliar exige viagem concluída, motorista que
/// de fato dirigiu, nota de 1 a 5 e uma avaliação por (viagem, motorista).
contract ReputacaoTest is Base {
    bytes32 internal pedidoID = bytes32(uint256(1));
    uint64 internal chegada;

    function setUp() public override {
        super.setUp();
        _emitir(operadorVaijunto, maria, 1000);

        bytes32 digestBloquear = consorcio.digestBloquear(pedidoID, 600, "vaijunto");
        vm.prank(operadorVaijunto);
        consorcio.bloquear(pedidoID, maria, 600, "vaijunto", _assinar(chaveMaria, digestBloquear));

        uint64 partida = uint64(block.timestamp + 2 hours);
        chegada = uint64(block.timestamp + 3 hours);
        Viagens.Perna[] memory pernas = new Viagens.Perna[](1);
        pernas[0] = Viagens.Perna({
            caronaID: "carona-1",
            empresa: "rotacapixaba",
            motorista: joao,
            valor: 600,
            partida: partida,
            chegada: chegada
        });
        vm.prank(operadorVaijunto);
        consorcio.vincular(pedidoID, "tx-1", pernas);
    }

    function _assinaturaAvaliar(string memory txID, address motorista, uint8 nota) internal view returns (bytes memory) {
        bytes32 digest = consorcio.digestAvaliar(txID, motorista, nota);
        return _assinar(chaveMaria, digest);
    }

    function test_TC10_AvaliarSemViagemAntesDeConcluirDuasVezesEComNotaForaDaFaixaRevertem() public {
        // sem viagem: txID desconhecido.
        bytes memory assinaturaSemViagem = _assinaturaAvaliar("tx-desconhecido", joao, 5);
        vm.expectRevert(bytes("reputacao: viagem nao concluida"));
        consorcio.avaliar("tx-desconhecido", joao, 5, assinaturaSemViagem);

        // antes de concluir: viagem vinculada, ainda não concluída.
        bytes memory assinaturaAntes = _assinaturaAvaliar("tx-1", joao, 5);
        vm.expectRevert(bytes("reputacao: viagem nao concluida"));
        consorcio.avaliar("tx-1", joao, 5, assinaturaAntes);

        vm.warp(chegada);
        consorcio.concluir("tx-1");

        // nota fora da faixa (0 e 6).
        bytes memory assinaturaNota0 = _assinaturaAvaliar("tx-1", joao, 0);
        vm.expectRevert(bytes("reputacao: nota invalida"));
        consorcio.avaliar("tx-1", joao, 0, assinaturaNota0);

        bytes memory assinaturaNota6 = _assinaturaAvaliar("tx-1", joao, 6);
        vm.expectRevert(bytes("reputacao: nota invalida"));
        consorcio.avaliar("tx-1", joao, 6, assinaturaNota6);

        // avaliação válida, depois repetida.
        consorcio.avaliar("tx-1", joao, 5, _assinaturaAvaliar("tx-1", joao, 5));
        assertEq(consorcio.reputacaoDe(joao).avaliacoes, 1);
        assertEq(consorcio.reputacaoDe(joao).somaNotas, 5);

        bytes memory assinaturaRepetida = _assinaturaAvaliar("tx-1", joao, 4);
        vm.expectRevert(bytes("reputacao: ja avaliado"));
        consorcio.avaliar("tx-1", joao, 4, assinaturaRepetida);
    }
}
