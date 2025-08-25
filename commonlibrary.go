package cl

import (
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

const CL_VERSION = "2.3-v1.8"

// ChallengeType represents the flow to take while generating challenge for K0.
type ChallengeType string

const (
	Initial ChallengeType = "initial"
)

// CredType represents the intent of a transaction
type CredType string

const (
	Pay          CredType = "pay"
	BalanceCheck CredType = "reqBalEnq"
)

type GetChallengeInput struct {
	ChallengeType ChallengeType
	DeviceID      string
	K0            *string
	Token         *string
	SignerCRT     string
}

type GetChallengeOutput struct {
	K0        string
	Token     string
	Challenge string
}

type GetCredentialInput struct {
	TxnAmount    *float32
	TxnID        string
	PayerAddr    *string
	PayeeAddr    *string
	AppID        string
	MobileNumber string
	DeviceID     string
	CredType     CredType
	K0           string
	NpciPubKey   string
	UpiPin       string
}

// Used when registering K0
// Generated and consumed during UPI registeration
func GetChallenge(in GetChallengeInput) (*GetChallengeOutput, error) {
	if in.ChallengeType != Initial {
		return nil, fmt.Errorf("TODO: %s", in.ChallengeType)
	}

	k0, token := "", ""

	if in.K0 == nil {
		k0 = randomHexStringOfSize(32)
	} else {
		k0 = *in.K0
	}

	if in.Token == nil {
		token = randomHexStringOfSize(32)
	} else {
		token = *in.Token
	}

	data := token + "|" + k0 + "|" + in.DeviceID
	encrypted, err := rsaEncryptForCertificate([]byte(data), in.SignerCRT)
	if err != nil {
		return nil, fmt.Errorf("rsa encrypt (signer.crt): %w", err)
	}

	return &GetChallengeOutput{
		K0:        k0,
		Token:     token,
		Challenge: CL_VERSION + "|" + base64.StdEncoding.EncodeToString(encrypted),
	}, nil
}

// For encryptedBase64String
// This is generated post UPI pin screen
func GetCredential(in GetCredentialInput) (*string, error) {

	k0, err := hex.DecodeString(in.K0)
	if err != nil {
		return nil, fmt.Errorf("decode k0 hex: %w", err)
	}

	// create salt
	salt := createSalt(in)

	// encrypt the salt's hash
	encryptedSaltStr, err := encryptSaltHash(in.TxnID, in.UpiPin, salt, k0)
	if err != nil {
		return nil, err
	}

	// Encrypt for NPCI with RSA-OAEP(SHA-256)
	rsaPayload, err := rsaEncryptForPublicKeyPEMBlock([]byte(encryptedSaltStr), in.NpciPubKey)
	if err != nil {
		return nil, fmt.Errorf("rsa encrypt (NPCI pubkey): %w", err)
	}
	encryptedForNPCI := base64.StdEncoding.EncodeToString(rsaPayload)

	res := CL_VERSION + "|" + encryptedForNPCI

	return &res, nil
}
