# Common Library

A lightweight and easy-to-use implementation of NPCI's common library. This project is available as:

| Format        | Description                                             |
| ------------- | ------------------------------------------------------- |
| Golang Module | `go get github.com/52-1ab/cl`                           |
| Shared Object | `.so` file usable across multiple programming languages |

The library is **stateless**, so developers need to manage the data returned by the library themselves.

---

## Real example

1. Generic Library for UPI Integeration - [UPI.js](https://github.com/rithvikvibhu/upi.js)

---

## Build Instructions

### Clone Repository

```bash
git clone git@github.com:52-1ab/cl.git
cd cl
git checkout tags/2.3-v1.8
```

### Build Shared Object

Generates the `.so` file and header file:

```bash
# Output: ./dist/libcommonlibrary.so and ./dist/libcommonlibrary.h
make so
```

### Build WebAssembly

Generates the WebAssembly binary:

```bash
# Output: ./dist/commonlibrary.wasm
make wasm
```

After building, explore the `example` directory to see usage examples.

---

## Important Notes

* **`GetChallengeInput.SignerCRT`**: Should contain the content of the `signer.crt` file from any TPAP app.
* **`GetCredentialInput.NpciPubKey`**: Provided by the TPAP, usually during the **K0 Challenge registration**, where an automated SMS is sent by the TPAP.
