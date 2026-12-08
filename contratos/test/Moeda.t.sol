// SPDX-License-Identifier: UNLICENSED
pragma solidity ^0.8.24;

import {Base} from "./Base.t.sol";

/// TC-13 e TC-14 (seção 12.2): D49 — só a empresa do usuário emite para
/// ele, e o `nonce` impede reaproveitar uma assinatura de transferência.
contract MoedaTest is Base {
    function test_TC13_EmitirParaUsuarioDeOutraEmpresaOuSemSerOperadoraReverte() public {
        // joao é da rotacapixaba; a operadora do vaijunto não pode emitir para ele.
        vm.prank(operadorVaijunto);
        vm.expectRevert(bytes("moeda: usuario de outra empresa"));
        consorcio.emitir(joao, 100);

        // outro não é conta operadora de ninguém.
        vm.prank(outro);
        vm.expectRevert(bytes("identidade: nao e operadora"));
        consorcio.emitir(maria, 100);
    }

    function test_TC14_ReaproveitarAssinaturaTransferirRevertePeloNonce() public {
        _emitir(operadorVaijunto, maria, 1000);

        bytes32 digest = consorcio.digestTransferir(joao, 300, 0);
        bytes memory assinatura = _assinar(chaveMaria, digest);

        consorcio.transferir(maria, joao, 300, assinatura);
        assertEq(consorcio.saldo(maria), 700);
        assertEq(consorcio.saldo(joao), 300);

        // o nonce já avançou: a mesma assinatura (nonce 0) não vale mais.
        vm.expectRevert(bytes("moeda: assinatura invalida"));
        consorcio.transferir(maria, joao, 300, assinatura);
    }
}
