import ctypes

CRED_TYPE_PAY = 0
CRED_TYPE_BALANCE_CHECK = 1

CHALL_TYPE_INIT = 0

lib = ctypes.CDLL("../../dist/libcommonlibrary.so")


class GetCredentialInput(ctypes.Structure):
    _fields_ = [
        ("txn_amount", ctypes.POINTER(ctypes.c_float)),
        ("txn_id", ctypes.c_char_p),
        ("payer_addr", ctypes.c_char_p),
        ("payee_addr", ctypes.c_char_p),
        ("app_id", ctypes.c_char_p),
        ("mobile_number", ctypes.c_char_p),
        ("device_id", ctypes.c_char_p),
        ("cred_type", ctypes.c_int),  # enum
        ("k0", ctypes.c_char_p),
        ("npci_pubkey", ctypes.c_char_p),
        ("upi_pin", ctypes.c_char_p),
    ]


class GetCredentialOutput(ctypes.Structure):
    _fields_ = [("credential", ctypes.c_char_p)]


lib.GetCredential.argtypes = (GetCredentialInput,)
lib.GetCredential.restype = GetCredentialOutput


class GetChallengeInput(ctypes.Structure):
    _fields_ = [
        ("challenge_type", ctypes.c_int),
        ("device_id", ctypes.c_char_p),
        ("k0", ctypes.c_char_p),
        ("token", ctypes.c_char_p),
        ("signer_crt", ctypes.c_char_p),
    ]


class GetChallengeOutput(ctypes.Structure):
    _fields_ = [
        ("k0", ctypes.c_char_p),
        ("token", ctypes.c_char_p),
        ("challenge", ctypes.c_char_p),
    ]


lib.GetChallenge.argtypes = (GetChallengeInput,)
lib.GetChallenge.restype = GetChallengeOutput

inp = GetChallengeInput(
    challenge_type=CHALL_TYPE_INIT,
    device_id=b"2yh89sjldgjklsjldglj",
    k0=None,
    token=None,
    signer_crt=b"""-----BEGIN CERTIFICATE-----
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
-----END CERTIFICATE-----""",
)

out = lib.GetChallenge(inp)
print(f"Challenge:")
print(f"\tk0: {out.k0}")
print(f"\ttoken: {out.token}")
print(f"\tchallenge: {out.challenge}")
print()

inp = GetCredentialInput(
    txn_amount=ctypes.pointer(ctypes.c_float(123.45)),
    txn_id=b"txn123sdflsdgsdg",
    payer_addr=b"asf@asdf",
    payee_addr=b"asf@azdg",
    app_id=b"com.exampleapp",
    mobile_number=b"1234567890",
    device_id=b"2yh89sjldgjklsjldglj",
    cred_type=CRED_TYPE_PAY,
    k0=out.k0,
    npci_pubkey=b"""-----BEGIN PUBLIC KEY-----
MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAxKHJg971hSH2CvcMaNYC
8yTQ2i5fIy81ozRD0AsX8VpHoA0qB4bEQw8EaMl3HDBQT+DvNoBU85lWAU5/xOdV
O1VOzZBeLzssJgqCojnJsBnWeaMl3ki/OfNBQdmOMmVm2YTyEDkGv15I1Ve+ITQk
nBg43f19PzxTCf+ANujTNWEv5vLrursLpDezz7rzG5HlfjdvmhvhcxtJd7mtN2tq
79DwkCYI1f1qrFYK4q/6eO8v4uJXFCV/bdp/j7LSOEPI7FSFB0qq9ZXlfLt7otMb
KPWQU0p40WY3ZZRxtTYFLt7RVtGN2L+yOONt60r8RJOhf15m/d5m3Tsioi0Yg/FE
DwIDAQAB
-----END PUBLIC KEY-----""",
    upi_pin=b"1234",
)


out = lib.GetCredential(inp)
print(f"Credential:")
print(f"\tcredential: {out.credential}")
print()
