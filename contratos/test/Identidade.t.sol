// SPDX-License-Identifier: UNLICENSED
pragma solidity ^0.8.24;

import {Base} from "./Base.t.sol";

/// TC-11 e TC-12 (seção 12.2): D53 — uma identidade, um endereço, e a
/// reputação acompanha o endereço através de uma migração de empresa.
contract IdentidadeTest is Base {
    function test_TC11_RegistrarMesmaIdentidadeComOutroEnderecoReverte() public {
        bytes32 hashIdentidade = keccak256("maria");
        // maria já está registrada com esse hash (setUp). outro endereço,
        // mesmo hash, outra empresa: recusado (D53).
        vm.prank(operadorRotacapixaba);
        vm.expectRevert(bytes("identidade: identidade ja registrada"));
        consorcio.registrar(outro, hashIdentidade);
    }

    function test_TC12_MigrarExigeAssinaturaEPreservaReputacao() public {
        bytes32 digest = consorcio.digestMigrar("rotacapixaba", 0);

        vm.prank(operadorRotacapixaba);
        vm.expectRevert(bytes("identidade: assinatura invalida"));
        consorcio.migrar(maria, "rotacapixaba", _assinar(chaveOutro, digest));

        (, string memory empresaAntes,) = consorcio.usuarios(maria);
        assertEq(empresaAntes, "vaijunto");

        vm.prank(operadorRotacapixaba);
        consorcio.migrar(maria, "rotacapixaba", _assinar(chaveMaria, digest));

        (bytes32 hashDepois, string memory empresaDepois, bool registrado) = consorcio.usuarios(maria);
        assertEq(empresaDepois, "rotacapixaba");
        assertTrue(registrado);
        assertEq(hashDepois, keccak256("maria"));
        // o endereço (a identidade no ledger) não mudou: a reputação, indexada
        // por endereço, continua a mesma — aqui, zerada antes e depois.
        assertEq(consorcio.reputacaoDe(maria).avaliacoes, 0);
    }
}
