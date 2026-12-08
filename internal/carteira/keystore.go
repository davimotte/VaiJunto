package carteira

import (
	"crypto/ecdsa"
	"fmt"
	"os"
	"path/filepath"

	"github.com/ethereum/go-ethereum/accounts/keystore"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// D47: scrypt leve (4 MiB, não 256 MiB) para o login não demorar. O keystore
// cifrado protege o arquivo em repouso; não protege contra quem já tem acesso
// à máquina do usuário enquanto o processo está de pé, o que é aceitável para
// um CLI local.
const (
	scryptLeveN = keystore.LightScryptN
	scryptLeveP = keystore.LightScryptP
)

// Criar gera uma chave secp256k1 nova, salva-a cifrada em caminho e devolve o
// endereço derivado — a identidade do usuário no ledger (D47).
func Criar(caminho, senha string) (common.Address, error) {
	chave, err := crypto.GenerateKey()
	if err != nil {
		return common.Address{}, fmt.Errorf("carteira: gerar chave: %w", err)
	}
	return Salvar(caminho, chave, senha)
}

// Salvar cifra chave com senha e grava em caminho, criando os diretórios
// intermediários que faltarem. Devolve o endereço derivado.
func Salvar(caminho string, chave *ecdsa.PrivateKey, senha string) (common.Address, error) {
	endereco := crypto.PubkeyToAddress(chave.PublicKey)
	cifrado, err := keystore.EncryptKey(chaveKeystore(chave), senha, scryptLeveN, scryptLeveP)
	if err != nil {
		return common.Address{}, fmt.Errorf("carteira: cifrar: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(caminho), 0o700); err != nil {
		return common.Address{}, fmt.Errorf("carteira: criar diretorio: %w", err)
	}
	if err := os.WriteFile(caminho, cifrado, 0o600); err != nil {
		return common.Address{}, fmt.Errorf("carteira: gravar: %w", err)
	}
	return endereco, nil
}

// Abrir decifra o keystore em caminho com senha e devolve a chave privada.
// ErrSenhaInvalida se a senha não abrir o arquivo.
func Abrir(caminho, senha string) (*ecdsa.PrivateKey, error) {
	bruto, err := os.ReadFile(caminho)
	if err != nil {
		return nil, fmt.Errorf("carteira: ler: %w", err)
	}
	chave, err := keystore.DecryptKey(bruto, senha)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrSenhaInvalida, err)
	}
	return chave.PrivateKey, nil
}

// Importar decifra o keystore em origem com senhaOrigem e o regrava em
// destino, cifrado com senhaDestino — o caminho da migração entre empresas
// (seção 8.1 do PROJETO_P3.md): o usuário leva a mesma chave, e com ela o
// mesmo endereço e o mesmo histórico de reputação.
func Importar(origem, senhaOrigem, destino, senhaDestino string) (common.Address, error) {
	chave, err := Abrir(origem, senhaOrigem)
	if err != nil {
		return common.Address{}, err
	}
	return Salvar(destino, chave, senhaDestino)
}

func chaveKeystore(chave *ecdsa.PrivateKey) *keystore.Key {
	return &keystore.Key{
		Address:    crypto.PubkeyToAddress(chave.PublicKey),
		PrivateKey: chave,
	}
}
