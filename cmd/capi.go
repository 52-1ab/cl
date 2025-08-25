package main

/*
#include <stdint.h>

// C struct definitions for FFI (same layout as Go structs)

typedef enum {
    CRED_TYPE_PAY = 0,
    CRED_TYPE_BALANCE_CHECK = 1
} CredTypeC;

typedef enum {
    CHALL_TYPE_INIT = 0,
} ChallengeTypeC;

// Challenge input
typedef struct {
    ChallengeTypeC challenge_type;
    const char* device_id;
    const char* k0;        // nullable
    const char* token;     // nullable
    const char* signer_crt;
} ChallengeInput;

// Challenge output
typedef struct {
    const char* k0;
    const char* token;
    const char* challenge;
} ChallengeOutput;

// Credential input
typedef struct {
    const float* txn_amount;
    const char* txn_id;
    const char* payer_addr;   // nullable
    const char* payee_addr;   // nullable
    const char* app_id;
    const char* mobile_number;
    const char* device_id;
    CredTypeC cred_type;
    const char* k0;
    const char* npci_pubkey;
    const char* upi_pin;
} CredentialInput;

// Credential output
typedef struct {
    const char* credential;
} CredentialOutput;
*/
import "C"
import (
	"github.com/52-1ab/cl"
)

// --- Exported C-callable wrappers ---

//export GetChallenge
func GetChallenge(in C.ChallengeInput) C.ChallengeOutput {
	req := cl.GetChallengeInput{
		ChallengeType: mapChallType(in.challenge_type),
		DeviceID:      C.GoString(in.device_id),
		SignerCRT:     C.GoString(in.signer_crt),
	}

	if in.k0 != nil {
		k0 := C.GoString(in.k0)
		req.K0 = &k0
	}
	if in.token != nil {
		tok := C.GoString(in.token)
		req.Token = &tok
	}

	res, err := cl.GetChallenge(req)

	if err != nil {
		panic(err)
	}

	return C.ChallengeOutput{
		k0:        C.CString(res.K0),
		token:     C.CString(res.Token),
		challenge: C.CString(res.Challenge),
	}
}

func mapCredType(c C.CredTypeC) cl.CredType {
	switch c {
	case C.CRED_TYPE_PAY:
		return cl.Pay
	case C.CRED_TYPE_BALANCE_CHECK:
		return cl.BalanceCheck
	default:
		panic("do not know cred type")
	}
}
func mapChallType(c C.ChallengeTypeC) cl.ChallengeType {
	switch c {
	case C.CHALL_TYPE_INIT:
		return cl.Initial
	default:
		panic("do not know chall type")
	}
}

//export GetCredential
func GetCredential(in C.CredentialInput) C.CredentialOutput {
	var txnAmount float32
	if in.txn_amount != nil {
		txnAmount = float32(*in.txn_amount)
	}

	req := cl.GetCredentialInput{
		TxnAmount:    &txnAmount,
		TxnID:        C.GoString(in.txn_id),
		PayerAddr:    strPtr(in.payer_addr),
		PayeeAddr:    strPtr(in.payee_addr),
		AppID:        C.GoString(in.app_id),
		MobileNumber: C.GoString(in.mobile_number),
		DeviceID:     C.GoString(in.device_id),
		CredType:     mapCredType(in.cred_type),
		K0:           C.GoString(in.k0),
		NpciPubKey:   C.GoString(in.npci_pubkey),
		UpiPin:       C.GoString(in.upi_pin),
	}

	res, err := cl.GetCredential(req)
	if err != nil {
		panic(err)
	}

	return C.CredentialOutput{credential: C.CString(*res)}
}

func strPtr(cstr *C.char) *string {
	if cstr == nil {
		return nil
	}
	s := C.GoString(cstr)
	return &s
}

func main() {}
