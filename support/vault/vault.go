package vault

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"go.laravel.com/config"
	"software.sslmate.com/src/go-pkcs12"
)

const prefixoVault = "v1:"

func chavesContexto(ctx context.Context) [][]byte {
	var rawKeys []string
	if ctx != nil {
		func() {
			defer func() { _ = recover() }()
			if cfg := config.From(ctx); cfg != nil {
				if cfg.App.Key != "" {
					rawKeys = append(rawKeys, cfg.App.Key)
				}
				rawKeys = append(rawKeys, cfg.App.PreviousKeys...)
			}
		}()
	}
	if envKey := os.Getenv("APP_KEY"); envKey != "" {
		rawKeys = append(rawKeys, envKey)
	}
	if len(rawKeys) == 0 {
		rawKeys = append(rawKeys, "fallback-dev-vault-key")
	}

	seen := map[string]bool{}
	out := make([][]byte, 0, len(rawKeys))
	for _, k := range rawKeys {
		k = strings.TrimSpace(k)
		if k == "" || seen[k] {
			continue
		}
		seen[k] = true
		sum := sha256.Sum256([]byte("rj-mni-vault-aes256:" + k))
		keyCopy := make([]byte, 32)
		copy(keyCopy, sum[:])
		out = append(out, keyCopy)
	}
	return out
}

func CifrarBytes(ctx context.Context, plain []byte) (string, error) {
	if len(plain) == 0 {
		return "", nil
	}
	keys := chavesContexto(ctx)
	block, err := aes.NewCipher(keys[0])
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nonce, nonce, plain, nil)
	return prefixoVault + base64.StdEncoding.EncodeToString(sealed), nil
}

func DecifrarBytes(ctx context.Context, token string) ([]byte, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, nil
	}
	rawB64 := strings.TrimPrefix(token, prefixoVault)
	payload, err := base64.StdEncoding.DecodeString(rawB64)
	if err != nil {
		return nil, fmt.Errorf("formato inválido no cofre: %w", err)
	}

	for _, key := range chavesContexto(ctx) {
		block, err := aes.NewCipher(key)
		if err != nil {
			continue
		}
		gcm, err := cipher.NewGCM(block)
		if err != nil || len(payload) < gcm.NonceSize() {
			continue
		}
		nonce := payload[:gcm.NonceSize()]
		ciphertext := payload[gcm.NonceSize():]
		plain, err := gcm.Open(nil, nonce, ciphertext, nil)
		if err == nil {
			return plain, nil
		}
	}
	return nil, errors.New("falha ao decifrar credencial no cofre criptografado")
}

func CifrarTexto(ctx context.Context, plain string) (string, error) {
	if plain == "" {
		return "", nil
	}
	return CifrarBytes(ctx, []byte(plain))
}

func DecifrarTexto(ctx context.Context, token string) (string, error) {
	b, err := DecifrarBytes(ctx, token)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

type InfoCertificadoA1 struct {
	TLSCert   tls.Certificate
	Titular   string
	Emissor   string
	ValidoAte time.Time
}

// ExtrairCertificadoA1 valida um arquivo PKCS#12 (.pfx/.p12) ICP-Brasil (legado ou moderno AES-256),
// extraindo chave privada, cadeia de certificação mTLS e metadados de titularidade e validade.
func ExtrairCertificadoA1(pfxBytes []byte, senha string) (*InfoCertificadoA1, error) {
	if len(pfxBytes) == 0 {
		return nil, errors.New("arquivo de certificado A1 (.pfx/.p12) vazio")
	}

	privKey, leaf, caCerts, err := pkcs12.DecodeChain(pfxBytes, senha)
	if err != nil {
		var singleCert *x509.Certificate
		privKey, singleCert, err = pkcs12.Decode(pfxBytes, senha)
		if err != nil {
			return nil, errors.New("não foi possível abrir o certificado A1 (.pfx): verifique a senha do certificado e o arquivo enviado")
		}
		leaf = singleCert
	}
	if leaf == nil || privKey == nil {
		return nil, errors.New("certificado A1 não contém par de chave privada e certificado válido")
	}

	if time.Now().UTC().After(leaf.NotAfter.UTC()) {
		return nil, fmt.Errorf("o certificado digital A1 está expirado desde %s", leaf.NotAfter.Format("02/01/2006"))
	}

	rawChain := make([][]byte, 0, 1+len(caCerts))
	rawChain = append(rawChain, leaf.Raw)
	for _, ca := range caCerts {
		if ca != nil && len(ca.Raw) > 0 {
			rawChain = append(rawChain, ca.Raw)
		}
	}

	titular := strings.TrimSpace(leaf.Subject.CommonName)
	if titular == "" {
		titular = strings.TrimSpace(leaf.Subject.String())
	}
	emissor := strings.TrimSpace(leaf.Issuer.CommonName)
	if emissor == "" {
		emissor = strings.TrimSpace(leaf.Issuer.String())
	}

	return &InfoCertificadoA1{
		TLSCert: tls.Certificate{
			Certificate: rawChain,
			PrivateKey:  privKey,
			Leaf:        leaf,
		},
		Titular:   titular,
		Emissor:   emissor,
		ValidoAte: leaf.NotAfter.UTC(),
	}, nil
}
