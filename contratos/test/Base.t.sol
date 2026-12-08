// SPDX-License-Identifier: UNLICENSED
pragma solidity ^0.8.24;

import {Test} from "forge-std/Test.sol";
import {Consorcio} from "../src/Consorcio.sol";

/// Base dos testes do Foundry (seção 12.2): implanta o Consorcio com três
/// empresas e dá a cada teste chaves de usuário conhecidas (`vm.sign`), para
/// montar as mensagens assinadas da seção 5.5.
abstract contract Base is Test {
    uint256 internal constant ANTECEDENCIA_CANCELAMENTO = 3600; // 1h, D52
    uint256 internal constant JANELA_TARDIA = 86400; // 24h, D52

    Consorcio internal consorcio;

    uint256 internal chaveOperadorVaijunto = 0x1001;
    uint256 internal chaveOperadorRotacapixaba = 0x1002;
    uint256 internal chaveOperadorRotafluminense = 0x1003;
    address internal operadorVaijunto;
    address internal operadorRotacapixaba;
    address internal operadorRotafluminense;

    uint256 internal chaveMaria = 0x2001; // passageira
    uint256 internal chaveJoao = 0x2002; // motorista
    uint256 internal chaveRafael = 0x2003; // motorista
    uint256 internal chaveOutro = 0x2004; // chave de terceiro, para assinaturas inválidas
    address internal maria;
    address internal joao;
    address internal rafael;
    address internal outro;

    function setUp() public virtual {
        operadorVaijunto = vm.addr(chaveOperadorVaijunto);
        operadorRotacapixaba = vm.addr(chaveOperadorRotacapixaba);
        operadorRotafluminense = vm.addr(chaveOperadorRotafluminense);

        string[] memory empresas = new string[](3);
        empresas[0] = "vaijunto";
        empresas[1] = "rotacapixaba";
        empresas[2] = "rotafluminense";
        address[] memory operadores = new address[](3);
        operadores[0] = operadorVaijunto;
        operadores[1] = operadorRotacapixaba;
        operadores[2] = operadorRotafluminense;

        consorcio = new Consorcio(empresas, operadores, ANTECEDENCIA_CANCELAMENTO, JANELA_TARDIA);

        maria = vm.addr(chaveMaria);
        joao = vm.addr(chaveJoao);
        rafael = vm.addr(chaveRafael);
        outro = vm.addr(chaveOutro);

        vm.prank(operadorVaijunto);
        consorcio.registrar(maria, keccak256("maria"));
        vm.prank(operadorRotacapixaba);
        consorcio.registrar(joao, keccak256("joao"));
        vm.prank(operadorRotafluminense);
        consorcio.registrar(rafael, keccak256("rafael"));
    }

    /// Assina `digest` com `chave`, no formato EIP-191 que `_signatario`
    /// exige: 65 bytes, com `v` normalizado para 27/28.
    uint256 internal constant SECP256K1N = 0xFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFEBAAEDCE6AF48A03BBFD25E8CD0364141;
    uint256 internal constant SECP256K1N_META = SECP256K1N / 2;

    function _assinar(uint256 chave, bytes32 digest) internal pure returns (bytes memory) {
        bytes32 hashAssinado = keccak256(abi.encodePacked("\x19Ethereum Signed Message:\n32", digest));
        (uint8 v, bytes32 r, bytes32 s) = vm.sign(chave, hashAssinado);

        // `vm.sign` não normaliza para o `s` baixo do EIP-2; `_signatario`
        // recusa o `s` alto (D48), então normalizamos aqui como o cliente
        // real (internal/carteira, na fase P3-2) vai fazer.
        if (uint256(s) > SECP256K1N_META) {
            s = bytes32(SECP256K1N - uint256(s));
            v = v == 27 ? 28 : 27;
        }
        return abi.encodePacked(r, s, v);
    }

    function _emitir(address operador, address usuario, uint256 valor) internal {
        vm.prank(operador);
        consorcio.emitir(usuario, valor);
    }
}
