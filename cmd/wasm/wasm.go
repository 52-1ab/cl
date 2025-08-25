package main

import (
	"syscall/js"

	"github.com/52-1ab/cl"
)

func main() {
	// Expose functions
	js.Global().Set("GetChallenge", js.FuncOf(getChallenge))
	js.Global().Set("GetCredential", js.FuncOf(getCredential))

	// Keep Go runtime alive
	select {}
}

// Input/Output types for JSON marshaling
type getChallengeRequest = cl.GetChallengeInput
type getChallengeResponse struct {
	K0        string `json:"k0"`
	Token     string `json:"token"`
	Challenge string `json:"challenge"`
	Error     string `json:"error,omitempty"`
}

func getChallenge(this js.Value, args []js.Value) interface{} {
	obj := args[0]
	in := cl.GetChallengeInput{
		ChallengeType: cl.ChallengeType(obj.Get("ChallengeType").String()),
		DeviceID:      obj.Get("DeviceID").String(),
		SignerCRT:     obj.Get("SignerCRT").String(),
	}
	if k0 := obj.Get("K0"); k0.Truthy() {
		str := k0.String()
		in.K0 = &str
	}
	if token := obj.Get("Token"); token.Truthy() {
		str := token.String()
		in.Token = &str
	}

	out, err := cl.GetChallenge(in)
	if err != nil {
		return map[string]interface{}{"error": err.Error()}
	}
	return map[string]interface{}{
		"K0":        out.K0,
		"Token":     out.Token,
		"Challenge": out.Challenge,
	}
}

func getCredential(this js.Value, args []js.Value) interface{} {
	obj := args[0]
	in := cl.GetCredentialInput{
		TxnAmount:    nil,
		TxnID:        obj.Get("TxnID").String(),
		PayerAddr:    nil,
		PayeeAddr:    nil,
		AppID:        obj.Get("AppID").String(),
		MobileNumber: obj.Get("MobileNumber").String(),
		DeviceID:     obj.Get("DeviceID").String(),
		CredType:     cl.CredType(obj.Get("CredType").String()),
		K0:           obj.Get("K0").String(),
		NpciPubKey:   obj.Get("NpciPubKey").String(),
		UpiPin:       obj.Get("UpiPin").String(),
	}
	if txnAmount := obj.Get("TxnAmount"); txnAmount.Truthy() {
		f := float32(txnAmount.Float())
		in.TxnAmount = &f
	}
	if payerAddr := obj.Get("PayerAddr"); payerAddr.Truthy() {
		str := payerAddr.String()
		in.PayerAddr = &str
	}
	if payeeAddr := obj.Get("PayeeAddr"); payeeAddr.Truthy() {
		str := payeeAddr.String()
		in.PayeeAddr = &str
	}

	out, err := cl.GetCredential(in)
	if err != nil {
		return map[string]interface{}{"error": err.Error()}
	}
	return map[string]interface{}{
		"Challenge": *out,
	}
}
