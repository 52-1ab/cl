package cl

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
)

func randomHexStringOfSize(n int) string {
	bytes := make([]byte, n)
	_, _ = rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

func aesGCM256Encrypt(data, key, iv []byte) ([]byte, error) {
	if len(key) != 32 {
		return nil, errors.New("AES-GCM-256 requires 32-byte key")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	aead, err := cipher.NewGCMWithNonceSize(block, len(iv))
	if err != nil {
		return nil, err
	}

	ciphertext := aead.Seal(nil, iv, data, nil)
	return ciphertext, nil
}

func rsaEncryptForPublicKeyPEMBlock(data []byte, spkiDER string) ([]byte, error) {
	// temp := "-----BEGIN PUBLIC KEY-----" + spkiDER + "-----END PUBLIC KEY-----"

	block, _ := pem.Decode([]byte(spkiDER))
	if block == nil || block.Type != "PUBLIC KEY" {
		return nil, errors.New("invalid PEM public key")
	}

	pubAny, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse pkix pubkey: %w", err)
	}
	pub, ok := pubAny.(*rsa.PublicKey)
	if !ok {
		return nil, errors.New("public key is not RSA")
	}
	return rsa.EncryptOAEP(sha256.New(), rand.Reader, pub, data, nil)
}

func rsaEncryptForCertificate(data []byte, certPEM string) ([]byte, error) {
	block, _ := pem.Decode([]byte(certPEM))
	if block == nil || block.Type != "CERTIFICATE" {
		return nil, errors.New("invalid PEM certificate")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse cert: %w", err)
	}
	pub, ok := cert.PublicKey.(*rsa.PublicKey)
	if !ok {
		return nil, errors.New("certificate public key is not RSA")
	}
	return rsa.EncryptOAEP(sha256.New(), rand.Reader, pub, data, nil)
}

// ===========

func createSalt(req GetCredentialInput) string {
	amount := ""
	if req.TxnAmount != nil {
		amount = fmt.Sprintf("%.2f", *req.TxnAmount)
	}

	payer, payee := "", ""
	if req.PayerAddr != nil {
		payer = *req.PayerAddr
	}
	if req.PayeeAddr != nil {
		payee = *req.PayeeAddr
	}

	// "{[txnAmount]|[txnId]|[payerAddr]|[payeeAddr]|[appId]|[mobileNumber]|[deviceId]|[credType]}"
	return fmt.Sprintf("%s|%s|%s|%s|%s|%s|%s|%s",
		amount,
		req.TxnID,
		payer,
		payee,
		req.AppID,
		req.MobileNumber,
		req.DeviceID,
		string(req.CredType),
	)
}

func encryptSaltHash(txnID, credential, salt string, key []byte) (out string, err error) {
	iv := make([]byte, 16)
	if _, err = io.ReadFull(rand.Reader, iv); err != nil {
		return "", fmt.Errorf("iv: %w", err)
	}
	h := sha256.New()
	h.Write(iv)
	h.Write([]byte(salt))
	saltHash := h.Sum(nil)

	enc, err := aesGCM256Encrypt(saltHash, key, iv)
	if err != nil {
		return "", err
	}
	encB64 := base64.StdEncoding.EncodeToString(enc)
	ivB64 := base64.StdEncoding.EncodeToString(iv)
	out = credential + "|" + txnID + "|" + encB64 + "|" + ivB64
	return out, nil
}
