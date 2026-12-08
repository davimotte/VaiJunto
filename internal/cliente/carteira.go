package cliente

import (
	"crypto/ecdsa"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"vaijunto/internal/carteira"
	"vaijunto/internal/protocolo"
)

// VariavelCarteiraDir troca o diretório base das carteiras (seção 8.1 do
// PROJETO_P3.md: "~/.vaijunto/carteiras/..., ou o arquivo passado em
// --carteira"). Usada pelo docker-compose (volume montado em /root/.vaijunto)
// e pelos testes, que não podem depender do HOME de quem roda `go test`.
const VariavelCarteiraDir = "VAIJUNTO_CARTEIRA_DIR"

// CaminhoCarteiraPadrao monta ~/.vaijunto/carteiras/<empresa>-<usuario>.json.
func CaminhoCarteiraPadrao(empresa, usuario string) (string, error) {
	base := os.Getenv(VariavelCarteiraDir)
	if base == "" {
		lar, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("localizar o diretório do usuário (defina %s): %w", VariavelCarteiraDir, err)
		}
		base = filepath.Join(lar, ".vaijunto", "carteiras")
	}
	return filepath.Join(base, empresa+"-"+usuario+".json"), nil
}

// Carteira é a chave do usuário já aberta na memória do CLI (D47). A chave
// nunca atravessa a conexão com o servidor (regra 9 do CLAUDE.md) — só
// assinaturas saem daqui.
type Carteira struct {
	chave    *ecdsa.PrivateKey
	Endereco common.Address
}

func carteiraDe(chave *ecdsa.PrivateKey) Carteira {
	return Carteira{chave: chave, Endereco: crypto.PubkeyToAddress(chave.PublicKey)}
}

// AbrirOuCriarCarteira é o passo 1 da seção 8.1 do PROJETO_P3.md: se já
// existe um keystore em caminho, abre com senha; senão, pergunta ao operador
// se quer criar uma carteira nova ou importar um keystore existente (o
// caminho da migração entre empresas, D53).
func AbrirOuCriarCarteira(term *Terminal, caminho, senha string) (Carteira, error) {
	if _, err := os.Stat(caminho); err == nil {
		chave, err := carteira.Abrir(caminho, senha)
		if err != nil {
			return Carteira{}, err
		}
		return carteiraDe(chave), nil
	}

	term.Imprimir("\nNenhuma carteira encontrada em %s.\n", caminho)
	escolha, err := term.LerOpcao("O que você quer fazer?", []string{
		"Criar uma carteira nova",
		"Importar um keystore existente (de outra empresa, por exemplo)",
	})
	if err != nil {
		return Carteira{}, err
	}

	if escolha == 0 {
		endereco, err := carteira.Criar(caminho, senha)
		if err != nil {
			return Carteira{}, err
		}
		term.Imprimir("\nCarteira criada em %s — endereço %s.\n", caminho, endereco.Hex())
	} else {
		origem, err := term.LerTexto("Caminho do keystore a importar: ")
		if err != nil {
			return Carteira{}, err
		}
		senhaOrigem, err := term.LerTexto("Senha do keystore de origem: ")
		if err != nil {
			return Carteira{}, err
		}
		endereco, err := carteira.Importar(origem, senhaOrigem, caminho, senha)
		if err != nil {
			return Carteira{}, err
		}
		term.Imprimir("\nCarteira importada para %s — endereço %s.\n", caminho, endereco.Hex())
	}

	chave, err := carteira.Abrir(caminho, senha)
	if err != nil {
		return Carteira{}, err
	}
	return carteiraDe(chave), nil
}

// GarantirCarteiraRegistrada é o restante da seção 8.1: se o endereço local
// já é o que o LOGIN devolveu para este usuário, não há nada a fazer; senão,
// assina REGISTRO e chama REGISTRAR_CARTEIRA, respondendo a um eventual
// MIGRACAO_NECESSARIA com a assinatura MIGRAR (seção 11.3 do PROJETO_P3.md).
//
// empresa é a desta conexão (a que o CLI está registrando o endereço);
// precisa ser passada porque o LOGIN não a devolve, e o digest de REGISTRO
// a exige (seção 5.5).
func GarantirCarteiraRegistrada(conexao *Conexao, login protocolo.LoginResposta, empresa string, w Carteira) error {
	if login.Ledger == nil {
		return nil // modo P2 (D54): sem ledger, não há o que registrar.
	}
	if strings.EqualFold(login.Endereco, w.Endereco.Hex()) {
		return nil // já registrado com este endereço nesta empresa.
	}

	chainID := big.NewInt(login.Ledger.ChainID)
	contrato := common.HexToAddress(login.Ledger.Contrato)

	digest, err := carteira.DigestRegistro(chainID, contrato, empresa, login.Usuario, w.Endereco)
	if err != nil {
		return err
	}
	assinatura, err := carteira.Assinar(w.chave, digest)
	if err != nil {
		return err
	}

	_, err = conexao.RegistrarCarteira(w.Endereco.Hex(), carteira.CodificarAssinatura(assinatura), "")
	if err == nil {
		return nil
	}

	var erroServidor *ErroServidor
	if !errors.As(err, &erroServidor) || erroServidor.Codigo != protocolo.CodigoMigracaoNecessaria {
		return err
	}

	// Migração (seção 8.1): o endereço já está registrado em outra empresa,
	// e o servidor devolveu o nonce para assinar MIGRAR.
	var dados protocolo.MigracaoNecessariaDados
	if err := json.Unmarshal(erroServidor.Dados, &dados); err != nil {
		return fmt.Errorf("decodificar migracao_necessaria: %w", err)
	}
	digestMigrar, err := carteira.DigestMigrar(chainID, contrato, empresa, big.NewInt(dados.Nonce))
	if err != nil {
		return err
	}
	assinaturaMigracao, err := carteira.Assinar(w.chave, digestMigrar)
	if err != nil {
		return err
	}

	_, err = conexao.RegistrarCarteira(w.Endereco.Hex(), carteira.CodificarAssinatura(assinatura), carteira.CodificarAssinatura(assinaturaMigracao))
	return err
}

// PrepararCarteira é o passo 1 completo da seção 8.1: abre ou cria a
// carteira local no caminho padrão (ou em caminhoFlag, se informado) e
// garante que o servidor a tem associada ao usuário autenticado. Comum aos
// dois CLIs (passageiro e motorista).
func PrepararCarteira(term *Terminal, conexao *Conexao, login protocolo.LoginResposta, empresa, caminhoFlag string) (Carteira, error) {
	if empresa == "" {
		return Carteira{}, fmt.Errorf("--empresa é obrigatória: o servidor tem ledger ligado")
	}

	caminho := caminhoFlag
	if caminho == "" {
		var err error
		caminho, err = CaminhoCarteiraPadrao(empresa, login.Usuario)
		if err != nil {
			return Carteira{}, err
		}
	}

	term.Imprimir("\nCarteira: %s\n", caminho)
	senha, err := term.LerTexto("Senha da carteira (a mesma do login, por convenção, D47): ")
	if err != nil {
		return Carteira{}, err
	}

	w, err := AbrirOuCriarCarteira(term, caminho, senha)
	if err != nil {
		return Carteira{}, err
	}

	if err := GarantirCarteiraRegistrada(conexao, login, empresa, w); err != nil {
		return Carteira{}, err
	}
	term.Imprimir("Carteira associada ao endereço %s.\n", w.Endereco.Hex())
	return w, nil
}

// Assinar expõe a assinatura de um digest já calculado, codificada em hex,
// para os menus que montam mensagens da seção 5.5 (BLOQUEAR, CANCELAR...).
func (w Carteira) Assinar(digest [32]byte) (string, error) {
	assinatura, err := carteira.Assinar(w.chave, digest)
	if err != nil {
		return "", err
	}
	return carteira.CodificarAssinatura(assinatura), nil
}
