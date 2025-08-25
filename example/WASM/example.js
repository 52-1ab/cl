import { readFile } from 'node:fs/promises';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import './wasm_exec.js'; // This adds global.Go

// Load the WebAssembly wasm file
const CURRENT_DIR = dirname(fileURLToPath(import.meta.url));
const wasmBuffer = await readFile(resolve(CURRENT_DIR, './commonlibrary.wasm'));

// Set up the WebAssembly module instance
const go = new global.Go();
const { instance } = await WebAssembly.instantiate(wasmBuffer, go.importObject);
go.run(instance);

const res = globalThis.GetChallenge({
  ChallengeType: "initial",
  DeviceID: "siohdgilsldglkskl;dg",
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
-----END CERTIFICATE-----`})

console.log(`Challenge: %o\n`, res)

const res2 = globalThis.GetCredential(
  {
    TxnAmount: 10.23,
    TxnID: "asgfasgasdgasdg",
    PayerAddr: "as@adgf.com",
    PayeeAddr: "asf.dig@jdg",
    AppID: "asl.asdfg.coas",
    MobileNumber: "19284981234",
    DeviceID: "alsflasfgadgdfh",
    CredType: "pay",
    K0: res.K0,
    NpciPubKey: `-----BEGIN PUBLIC KEY-----
MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAxKHJg971hSH2CvcMaNYC
8yTQ2i5fIy81ozRD0AsX8VpHoA0qB4bEQw8EaMl3HDBQT+DvNoBU85lWAU5/xOdV
O1VOzZBeLzssJgqCojnJsBnWeaMl3ki/OfNBQdmOMmVm2YTyEDkGv15I1Ve+ITQk
nBg43f19PzxTCf+ANujTNWEv5vLrursLpDezz7rzG5HlfjdvmhvhcxtJd7mtN2tq
79DwkCYI1f1qrFYK4q/6eO8v4uJXFCV/bdp/j7LSOEPI7FSFB0qq9ZXlfLt7otMb
KPWQU0p40WY3ZZRxtTYFLt7RVtGN2L+yOONt60r8RJOhf15m/d5m3Tsioi0Yg/FE
DwIDAQAB
-----END PUBLIC KEY-----`,
    UpiPin: "123123",
  }
)

console.log(`Credential: %o`, res2.Challenge)

// Cleanup references
delete global.Go;
delete global.extractURL;