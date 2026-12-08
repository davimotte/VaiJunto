// SPDX-License-Identifier: UNLICENSED
pragma solidity ^0.8.24;

import {Reputacao} from "./Reputacao.sol";
import {Viagens} from "./Viagens.sol";

/// D46: um único contrato, implantado uma vez, que herda os quatro módulos
/// (Identidade, Moeda, Viagens, Reputacao) e tem um só estado. O escrow
/// mexe no saldo e o cancelamento grava a reputação sem nenhuma chamada
/// entre contratos.
contract Consorcio is Reputacao {
    /// @param empresas Lista fixa de empresas do consórcio (D20, seção 5.1).
    /// @param operadores Endereço da conta operadora de cada empresa, na
    /// mesma ordem de `empresas`.
    /// @param antecedenciaCancelamento_ Prazo mínimo, em segundos, entre o
    /// cancelamento do passageiro e a partida da 1ª perna (D52).
    /// @param janelaTardia_ Janela, em segundos, abaixo da qual um
    /// cancelamento é registrado como tardio (D52).
    constructor(
        string[] memory empresas,
        address[] memory operadores,
        uint256 antecedenciaCancelamento_,
        uint256 janelaTardia_
    ) Viagens(antecedenciaCancelamento_, janelaTardia_) {
        require(empresas.length == operadores.length, "consorcio: listas de tamanhos diferentes");
        require(empresas.length > 0, "consorcio: nenhuma empresa");

        for (uint256 i = 0; i < empresas.length; i++) {
            // seguro: roda uma única vez, na implantação, sobre a lista fixa do construtor
            // forge-lint: disable-next-line(require-revert-in-loop)
            require(operadores[i] != address(0), "consorcio: operador invalido");
            empresaDoOperador[operadores[i]] = empresas[i];
        }
    }
}
