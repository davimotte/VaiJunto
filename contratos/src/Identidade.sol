// SPDX-License-Identifier: UNLICENSED
pragma solidity ^0.8.24;

import {Assinaturas} from "./Assinaturas.sol";

/// D47, D53: cadastro de usuários e operadores. O endereço é a identidade no
/// ledger; `hashIdentidade` (D53: hash(CPF ‖ SAL_IDENTIDADE)) impede que a
/// mesma pessoa recomece o histórico com uma chave nova.
abstract contract Identidade is Assinaturas {
    struct Usuario {
        bytes32 hashIdentidade;
        string empresa;
        bool registrado;
    }

    /// conta operadora -> empresa (D47). String vazia == não é operadora.
    mapping(address => string) public empresaDoOperador;
    mapping(address => Usuario) public usuarios;
    /// D53: um único endereço por hash de identidade.
    mapping(bytes32 => address) public contaDaIdentidade;
    /// D48: nonce por conta, usado por TRANSFERIR e MIGRAR.
    mapping(address => uint256) public nonces;

    event UsuarioRegistrado(address indexed usuario, string empresa, bytes32 indexed hashIdentidade);
    event UsuarioMigrado(address indexed usuario, string novaEmpresa);

    /// @dev D47: só a conta operadora da empresa pode chamar as funções que
    /// agem em nome dela (registrar, emitir, vincular, estornar).
    function _empresaOperadora() internal view returns (string memory empresa) {
        empresa = empresaDoOperador[msg.sender];
        require(bytes(empresa).length != 0, "identidade: nao e operadora");
    }

    function _mesmaString(string memory a, string memory b) internal pure returns (bool) {
        return keccak256(bytes(a)) == keccak256(bytes(b));
    }

    /// @notice Registra `usuario` na empresa do operador que chama.
    /// D53: recusa hash já ligado a outro endereço (TC-11) ou endereço já
    /// registrado — a prova de posse da chave é verificada pelo servidor
    /// (REGISTRO, seção 8.1), não aqui.
    function registrar(address usuario, bytes32 hashIdentidade) external {
        string memory empresa = _empresaOperadora();
        require(!usuarios[usuario].registrado, "identidade: usuario ja registrado");
        require(contaDaIdentidade[hashIdentidade] == address(0), "identidade: identidade ja registrada");

        usuarios[usuario] = Usuario({hashIdentidade: hashIdentidade, empresa: empresa, registrado: true});
        contaDaIdentidade[hashIdentidade] = usuario;
        emit UsuarioRegistrado(usuario, empresa, hashIdentidade);
    }

    /// @notice Muda a empresa de um usuário já registrado, assinado por ele
    /// (D53: o endereço e o histórico de reputação continuam os mesmos).
    function migrar(address usuario, string calldata novaEmpresa, bytes calldata assinatura) external {
        require(_mesmaString(_empresaOperadora(), novaEmpresa), "identidade: empresa errada");
        require(usuarios[usuario].registrado, "identidade: usuario nao registrado");

        uint256 nonce = nonces[usuario];
        bytes32 digest = digestMigrar(novaEmpresa, nonce);
        address signatario = _signatario(digest, assinatura);
        require(signatario == usuario, "identidade: assinatura invalida");

        nonces[usuario] = nonce + 1;
        usuarios[usuario].empresa = novaEmpresa;
        emit UsuarioMigrado(usuario, novaEmpresa);
    }
}
