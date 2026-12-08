// SPDX-License-Identifier: UNLICENSED
pragma solidity ^0.8.24;

import {Identidade} from "./Identidade.sol";

/// D49: moeda VJC por contas (sem UTXO). 1 VJC = 1 centavo. O saldo é lido e
/// debitado dentro da própria transação, o que basta para impedir gasto
/// duplo quando combinado com a ordem total do consenso (seção 4.2 da D49).
abstract contract Moeda is Identidade {
    mapping(address => uint256) public saldo;
    mapping(string => uint256) public emitidoPorEmpresa;
    uint256 public emitidoTotal;

    event Emitido(address indexed usuario, string empresa, uint256 valor);
    event Transferido(address indexed de, address indexed para, uint256 valor);

    /// @notice Só a empresa do próprio usuário emite créditos para ele
    /// (D49) — o pagamento em reais é externo, fora do escopo do contrato.
    function emitir(address usuario, uint256 valor) external {
        string memory empresaOperador = _empresaOperadora();
        require(usuarios[usuario].registrado, "moeda: usuario nao registrado");
        require(_mesmaString(usuarios[usuario].empresa, empresaOperador), "moeda: usuario de outra empresa");

        saldo[usuario] += valor;
        emitidoPorEmpresa[empresaOperador] += valor;
        emitidoTotal += valor;
        emit Emitido(usuario, empresaOperador, valor);
    }

    /// @notice Transferência entre usuários registrados, assinada por quem
    /// envia. D48: o `nonce` impede reaproveitar a mesma assinatura (TC-14).
    function transferir(address de, address para, uint256 valor, bytes calldata assinatura) external {
        uint256 nonce = nonces[de];
        bytes32 digest = digestTransferir(para, valor, nonce);
        address signatario = _signatario(digest, assinatura);
        require(signatario == de, "moeda: assinatura invalida");

        require(usuarios[de].registrado && usuarios[para].registrado, "moeda: usuario nao registrado");
        require(saldo[de] >= valor, "moeda: saldo insuficiente");

        nonces[de] = nonce + 1;
        saldo[de] -= valor;
        saldo[para] += valor;
        emit Transferido(de, para, valor);
    }
}
