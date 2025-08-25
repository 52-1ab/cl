package main

import (
	"log"

	"github.com/52-1ab/cl"
)

func main() {
	chall, err := cl.GetChallenge(cl.GetChallengeInput{
		ChallengeType: cl.Initial,
		DeviceID:      "PXE0ZB5KGF6TCXZTG9ZJ63SFRW5D0HQW61V",
		K0:            nil,
		Token:         nil,
		SignerCRT: `-----BEGIN CERTIFICATE-----
MIICljCCAX6gAwIBAgIIA8cO9PaKJcMwDQYJKoZIhvcNAQELBQAwADAiGA8wMDAx
MDEwMTAwMDAwMFoYDzAwMDEwMTAxMDAwMDAwWjAAMIIBIjANBgkqhkiG9w0BAQEF
AAOCAQ8AMIIBCgKCAQEAtMSXfhGI5ohmbvdpz2IH5zmSUNvWOsrwXb/GUsgPA6+f
IVkM3cnw6mvjwrVft2/vrYq/iuluhBWnxn9kbHcPfh9APjUj4vmEIC6IDSI2Znkc
Sg26FCI27DXhntYZO47/8xe7Unceqhrpvb0hTJHUYiCOdvkV/bRLxJAMYyYqZuhH
YtpV/5mk3opXkK3i0eijEkL0t9hffxrgY1wGU/slJuEs35azkemrl8+Ooriwcv2C
fF1HkU22DXdn+wzASo+FdA2jpHkrWjdX2owznlEAsHBiFRrI4JUG4P8qLUlQkXtH
PEZBPu3uJiO4xTAPtYR45t/cPfXnUM5VBob5GTbAgwIDAQABoxAwDjAMBgNVHRMB
Af8EAjAAMA0GCSqGSIb3DQEBCwUAA4IBAQAo2Th+QU7xJROnjCNzCOqL+sXrTJ1M
qc6Fzjz7ZxpPo24tgLdU8mvIiL3KkqV05HG9vxQtSMAkVDlgStPi2SWFQyWs96ZR
ZK6w0XxuaaRhwGqN76mw4OsNCgnjh92WR7aNd/DMeiUClIFvsF7gL52yJR5TnPJm
fNck+Sac3mMJm1CuQEqbt5RSzohvCsafsFVTi5oZk98+NsjYGr5PeYDpaLz0b+sC
+HzjiGA/DhFPlifONl+WPSsSHrJjTkRDpL3bp7t8JGWd72gyL0Ki5wDIexDB8e0P
mpP/w3mTmLGImFT84S5VW+Av/Bvu59LSq1tvdCAiPJtVIJxylNdsBoml
-----END CERTIFICATE-----`,
	})

	if err != nil {
		log.Fatal(err)
	}

	log.Println(chall.Challenge)

	creds, err := cl.GetCredential(
		cl.GetCredentialInput{
			TxnAmount:    nil,
			TxnID:        "Asgfasfgasfg",
			PayerAddr:    nil,
			PayeeAddr:    nil,
			AppID:        "com.some.blah",
			CredType:     cl.BalanceCheck,
			MobileNumber: "2903485789",
			DeviceID:     "ukasdguklo",
			K0:           chall.K0,
			NpciPubKey: `-----BEGIN PUBLIC KEY-----
MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAxKHJg971hSH2CvcMaNYC
8yTQ2i5fIy81ozRD0AsX8VpHoA0qB4bEQw8EaMl3HDBQT+DvNoBU85lWAU5/xOdV
O1VOzZBeLzssJgqCojnJsBnWeaMl3ki/OfNBQdmOMmVm2YTyEDkGv15I1Ve+ITQk
nBg43f19PzxTCf+ANujTNWEv5vLrursLpDezz7rzG5HlfjdvmhvhcxtJd7mtN2tq
79DwkCYI1f1qrFYK4q/6eO8v4uJXFCV/bdp/j7LSOEPI7FSFB0qq9ZXlfLt7otMb
KPWQU0p40WY3ZZRxtTYFLt7RVtGN2L+yOONt60r8RJOhf15m/d5m3Tsioi0Yg/FE
DwIDAQAB
-----END PUBLIC KEY-----`,
			UpiPin: "349234",
		},
	)

	if err != nil {
		log.Panic(err)
	}

	log.Println(*creds)
}
