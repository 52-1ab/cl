package cl

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"math/big"
	"strings"
	"testing"
)

// helper to generate a self-signed test RSA cert in PEM
func generateTestCert(t *testing.T) (certPEM string, priv *rsa.PrivateKey) {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("failed to generate key: %v", err)
	}
	template := &x509.Certificate{
		SerialNumber:          newSerial(),
		SignatureAlgorithm:    x509.SHA256WithRSA,
		PublicKey:             &priv.PublicKey,
		BasicConstraintsValid: true,
	}
	derBytes, err := x509.CreateCertificate(rand.Reader, template, template, &priv.PublicKey, priv)
	if err != nil {
		t.Fatalf("failed to create certificate: %v", err)
	}
	certPEM = string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: derBytes}))
	return certPEM, priv
}

// helper to generate RSA key and return PEM-encoded SPKI
func generateTestPublicKey(t *testing.T) (pemDER []byte, priv *rsa.PrivateKey) {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate rsa: %v", err)
	}
	der, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	if err != nil {
		t.Fatalf("marshal pubkey: %v", err)
	}
	return der, priv
}

func newSerial() *big.Int {
	serial, _ := rand.Int(rand.Reader, big.NewInt(1<<62))
	return serial
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, n)
	for i := range b {
		idx, _ := rand.Int(rand.Reader, big.NewInt(int64(len(letters))))
		b[i] = letters[idx.Int64()]
	}
	return string(b)
}

func TestGetChallenge_Initial(t *testing.T) {
	certPEM, priv := generateTestCert(t)

	in := GetChallengeInput{
		ChallengeType: Initial,
		DeviceID:      randomString(35),
		SignerCRT:     certPEM,
		K0:            nil,
		Token:         nil,
	}

	out, err := GetChallenge(in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(out.K0) != 64 { // 32 bytes -> 64 hex chars
		t.Errorf("expected K0 64 hex chars, got %d", len(out.K0))
	}
	if len(out.Token) != 64 {
		t.Errorf("expected Token 64 hex chars, got %d", len(out.Token))
	}
	if !strings.HasPrefix(out.Challenge, CL_VERSION+"|") {
		t.Errorf("challenge must start with CL_VERSION, got %s", out.Challenge)
	}

	// Try to decrypt challenge data
	parts := strings.SplitN(out.Challenge, "|", 2)
	if len(parts) != 2 {
		t.Fatalf("invalid challenge format")
	}
	enc, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatalf("failed base64 decode: %v", err)
	}
	dec, err := rsa.DecryptOAEP(sha256.New(), rand.Reader, priv, enc, nil)
	if err != nil {
		t.Fatalf("failed to decrypt challenge: %v", err)
	}
	dataParts := strings.Split(string(dec), "|")
	if len(dataParts) != 3 {
		t.Fatalf("unexpected decrypted format: %s", string(dec))
	}
	if dataParts[2] != in.DeviceID {
		t.Errorf("expected DeviceID %s, got %s", in.DeviceID, dataParts[2])
	}
}

func TestGetChallenge_WithProvidedK0Token(t *testing.T) {
	certPEM, _ := generateTestCert(t)

	k0 := "deadbeef"
	token := "cafebabe"

	in := GetChallengeInput{
		ChallengeType: "initial",
		DeviceID:      randomString(35),
		K0:            &k0,
		Token:         &token,
		SignerCRT:     certPEM,
	}

	out, err := GetChallenge(in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if out.K0 != k0 {
		t.Errorf("expected K0 %s, got %s", k0, out.K0)
	}
	if out.Token != token {
		t.Errorf("expected Token %s, got %s", token, out.Token)
	}
}

func TestCreateSalt(t *testing.T) {
	amt := float32(123.45)
	payer := "payer@upi"
	payee := "payee@upi"

	in := GetCredentialInput{
		TxnAmount:    &amt,
		TxnID:        "EXAPP123003480",
		PayerAddr:    &payer,
		PayeeAddr:    &payee,
		AppID:        "com.example.upiapp",
		MobileNumber: "9999999999",
		DeviceID:     randomString(35),
		CredType:     "pin",
	}

	salt := createSalt(in)
	want := "123.45|EXAPP123003480|payer@upi|payee@upi|com.example.upiapp|9999999999|" + in.DeviceID + "|pin"
	if salt != want {
		t.Errorf("expected %q, got %q", want, salt)
	}

	in.TxnAmount = nil
	in.PayerAddr = nil
	in.PayeeAddr = nil

	salt = createSalt(in)
	want = "|EXAPP123003480|||com.example.upiapp|9999999999|" + in.DeviceID + "|pin"
	if salt != want {
		t.Errorf("expected %q, got %q", want, salt)
	}
}

func TestGetCredential_Success(t *testing.T) {
	// generate test RSA keypair
	pubDER, priv := generateTestPublicKey(t)

	// PEM encode the SubjectPublicKeyInfo for NPCI
	pubPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubDER})

	in := GetCredentialInput{
		TxnAmount:    nil,
		TxnID:        "EXAPP125346475",
		AppID:        "com.example.upiapp",
		MobileNumber: "8888888888",
		DeviceID:     randomString(35),
		CredType:     "pin",
		K0:           randomHexStringOfSize(32),
		NpciPubKey:   string(pubPEM),
		UpiPin:       "123456",
	}

	res, err := GetCredential(in)
	if err != nil {
		t.Fatalf("GetCredential failed: %v", err)
	}
	if !strings.HasPrefix(*res, CL_VERSION+"|") {
		t.Errorf("expected prefix %q, got %q", CL_VERSION+"|", *res)
	}

	// extract the base64 payload and decrypt it
	parts := strings.SplitN(*res, "|", 2)
	if len(parts) != 2 {
		t.Fatalf("invalid output format")
	}
	payload, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatalf("payload not base64: %v", err)
	}

	// decrypt with private key
	dec, err := rsa.DecryptOAEP(sha256.New(), rand.Reader, priv, payload, nil)
	if err != nil {
		t.Fatalf("decrypt failed: %v", err)
	}
	// should be "UpiPin|TxnID|encB64|ivB64"
	fields := strings.Split(string(dec), "|")
	if len(fields) != 4 {
		t.Fatalf("unexpected decrypted format: %s", string(dec))
	}
	if fields[0] != in.UpiPin {
		t.Errorf("expected upiPin %s, got %s", in.UpiPin, fields[0])
	}
	if fields[1] != in.TxnID {
		t.Errorf("expected txnID %s, got %s", in.TxnID, fields[1])
	}
	// encB64 and ivB64 should be valid base64
	if _, err := base64.StdEncoding.DecodeString(fields[2]); err != nil {
		t.Errorf("enc field not base64: %v", err)
	}
	if _, err := base64.StdEncoding.DecodeString(fields[3]); err != nil {
		t.Errorf("iv field not base64: %v", err)
	}
}
