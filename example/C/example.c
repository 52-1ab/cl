#include <stdio.h>
#include "libcommonlibrary.h"

int main() {
    // --- Challenge Example ---
    ChallengeInput cin;
    cin.challenge_type = CHALL_TYPE_INIT;
    cin.device_id = "2yh89sjldgjklsjldglj";
    cin.k0 = NULL;
    cin.token = NULL;
    cin.signer_crt = "-----BEGIN CERTIFICATE-----\n"
                    "MIICljCCAX6gAwIBAgIIA8cO9PaKJcMwDQYJKoZIhvcNAQELBQAwADAiGA8wMDAx\n"
                    "MDEwMTAwMDAwMFoYDzAwMDEwMTAxMDAwMDAwWjAAMIIBIjANBgkqhkiG9w0BAQEF\n"
                    "AAOCAQ8AMIIBCgKCAQEAtMSXfhGI5ohmbvdpz2IH5zmSUNvWOsrwXb/GUsgPA6+f\n"
                    "IVkM3cnw6mvjwrVft2/vrYq/iuluhBWnxn9kbHcPfh9APjUj4vmEIC6IDSI2Znkc\n"
                    "Sg26FCI27DXhntYZO47/8xe7Unceqhrpvb0hTJHUYiCOdvkV/bRLxJAMYyYqZuhH\n"
                    "YtpV/5mk3opXkK3i0eijEkL0t9hffxrgY1wGU/slJuEs35azkemrl8+Ooriwcv2C\n"
                    "fF1HkU22DXdn+wzASo+FdA2jpHkrWjdX2owznlEAsHBiFRrI4JUG4P8qLUlQkXtH\n"
                    "PEZBPu3uJiO4xTAPtYR45t/cPfXnUM5VBob5GTbAgwIDAQABoxAwDjAMBgNVHRMB\n"
                    "Af8EAjAAMA0GCSqGSIb3DQEBCwUAA4IBAQAo2Th+QU7xJROnjCNzCOqL+sXrTJ1M\n"
                    "qc6Fzjz7ZxpPo24tgLdU8mvIiL3KkqV05HG9vxQtSMAkVDlgStPi2SWFQyWs96ZR\n"
                    "ZK6w0XxuaaRhwGqN76mw4OsNCgnjh92WR7aNd/DMeiUClIFvsF7gL52yJR5TnPJm\n"
                    "fNck+Sac3mMJm1CuQEqbt5RSzohvCsafsFVTi5oZk98+NsjYGr5PeYDpaLz0b+sC\n"
                    "+HzjiGA/DhFPlifONl+WPSsSHrJjTkRDpL3bp7t8JGWd72gyL0Ki5wDIexDB8e0P\n"
                    "mpP/w3mTmLGImFT84S5VW+Av/Bvu59LSq1tvdCAiPJtVIJxylNdsBoml\n"
                    "-----END CERTIFICATE-----\n";

    ChallengeOutput cout = GetChallenge(cin);
    printf("Challenge:\n\tk0: %s\n\ttoken: %s\n\tchallenge: %s\n\n",
           cout.k0, cout.token, cout.challenge);

    // --- Credential Example ---
    float amt = 123.45f;

    CredentialInput credin;
    credin.txn_amount = &amt;
    credin.txn_id = "txn123";
    credin.payer_addr = "payer@upi";
    credin.payee_addr = "payee@upi";
    credin.app_id = "app01";
    credin.mobile_number = "9999999999";
    credin.device_id = "device123";
    credin.cred_type = CRED_TYPE_PAY;
    credin.k0 = cout.k0;
    credin.npci_pubkey = "-----BEGIN PUBLIC KEY-----\n"
                        "MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAxKHJg971hSH2CvcMaNYC\n"
                        "8yTQ2i5fIy81ozRD0AsX8VpHoA0qB4bEQw8EaMl3HDBQT+DvNoBU85lWAU5/xOdV\n"
                        "O1VOzZBeLzssJgqCojnJsBnWeaMl3ki/OfNBQdmOMmVm2YTyEDkGv15I1Ve+ITQk\n"
                        "nBg43f19PzxTCf+ANujTNWEv5vLrursLpDezz7rzG5HlfjdvmhvhcxtJd7mtN2tq\n"
                        "79DwkCYI1f1qrFYK4q/6eO8v4uJXFCV/bdp/j7LSOEPI7FSFB0qq9ZXlfLt7otMb\n"
                        "KPWQU0p40WY3ZZRxtTYFLt7RVtGN2L+yOONt60r8RJOhf15m/d5m3Tsioi0Yg/FE\n"
                        "DwIDAQAB\n"
                        "-----END PUBLIC KEY-----\n";
    credin.upi_pin = "1234";

    CredentialOutput credout = GetCredential(credin);
    printf("Credential:\n\tcredential: %s\n", credout.credential);

    return 0;
}
