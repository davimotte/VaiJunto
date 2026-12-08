// SPDX-License-Identifier: UNLICENSED
pragma solidity ^0.8.24;

/// Base de todo o contrato Consorcio: calcula o digest de cada mensagem
/// assinada (seção 5.5 do PROJETO_P3.md) e recupera o signatário. É o único
/// lugar que faz EIP-191 e `ecrecover`; todo módulo que exige assinatura
/// herda daqui e chama `_signatario`.
abstract contract Assinaturas {
    /// D48: o domínio amarra a assinatura a esta rede e a este contrato —
    /// a mesma mensagem não vale em outra implantação.
    string private constant DOMINIO = "VAIJUNTO-P3";

    /// D48: metade da ordem do grupo secp256k1 — acima disso o `s` é a forma
    /// "alta" da mesma assinatura (maleabilidade), e é recusado.
    uint256 private constant SECP256K1N_META =
        0x7FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF5D576E7357A4501DDFE92F46681B20A0;

    /// @notice Digest da mensagem BLOQUEAR, usado pelo cliente para assinar e
    /// pelo teste TL-1 para conferir contra a implementação em Go.
    function digestBloquear(bytes32 pedidoID, uint256 valor, string memory coordenador)
        public
        view
        returns (bytes32)
    {
        return keccak256(abi.encode(DOMINIO, block.chainid, address(this), "BLOQUEAR", pedidoID, valor, coordenador));
    }

    function digestCancelar(string memory txID) public view returns (bytes32) {
        return keccak256(abi.encode(DOMINIO, block.chainid, address(this), "CANCELAR", txID));
    }

    function digestCancelarCarona(string memory caronaID) public view returns (bytes32) {
        return keccak256(abi.encode(DOMINIO, block.chainid, address(this), "CANCELAR_CARONA", caronaID));
    }

    function digestAvaliar(string memory txID, address motorista, uint8 nota) public view returns (bytes32) {
        return keccak256(abi.encode(DOMINIO, block.chainid, address(this), "AVALIAR", txID, motorista, nota));
    }

    function digestAusencia(string memory txID, address motorista) public view returns (bytes32) {
        return keccak256(abi.encode(DOMINIO, block.chainid, address(this), "AUSENCIA", txID, motorista));
    }

    function digestDenunciar(string memory txID, address alvo, uint8 motivo) public view returns (bytes32) {
        return keccak256(abi.encode(DOMINIO, block.chainid, address(this), "DENUNCIAR", txID, alvo, motivo));
    }

    function digestTransferir(address para, uint256 valor, uint256 nonce) public view returns (bytes32) {
        return keccak256(abi.encode(DOMINIO, block.chainid, address(this), "TRANSFERIR", para, valor, nonce));
    }

    function digestMigrar(string memory novaEmpresa, uint256 nonce) public view returns (bytes32) {
        return keccak256(abi.encode(DOMINIO, block.chainid, address(this), "MIGRAR", novaEmpresa, nonce));
    }

    /// D48: REGISTRO não é verificada pelo contrato (prova de posse fica a
    /// cargo do servidor, seção 8.1), mas o TL-1 compara o hash dos dois
    /// lados para todos os tipos, inclusive este.
    function digestRegistro(string memory empresa, string memory usuario, address endereco)
        public
        view
        returns (bytes32)
    {
        return keccak256(abi.encode(DOMINIO, block.chainid, address(this), "REGISTRO", empresa, usuario, endereco));
    }

    /// D48: aplica o prefixo do EIP-191 sobre `digest` e recupera quem
    /// assinou. Reverte com assinatura malformada, `v` fora de {27,28}, `s`
    /// alto (maleabilidade) ou signatário zero — os únicos casos em que
    /// `ecrecover` não garante, por si só, uma assinatura válida.
    function _signatario(bytes32 digest, bytes memory assinatura) internal pure returns (address) {
        require(assinatura.length == 65, "assinatura: tamanho invalido");

        bytes32 r;
        bytes32 s;
        uint8 v;
        assembly {
            r := mload(add(assinatura, 0x20))
            s := mload(add(assinatura, 0x40))
            v := byte(0, mload(add(assinatura, 0x60)))
        }

        require(uint256(s) <= SECP256K1N_META, "assinatura: s alto");
        require(v == 27 || v == 28, "assinatura: v invalido");

        bytes32 hashAssinado = keccak256(abi.encodePacked("\x19Ethereum Signed Message:\n32", digest));
        address signatario = ecrecover(hashAssinado, v, r, s);
        require(signatario != address(0), "assinatura: invalida");
        return signatario;
    }
}
