module github.com/marnyg/sap/iroh-transport

go 1.26.0

require (
	github.com/marnyg/sap/iroh-go v0.1.0
	github.com/marnyg/sap/protocol v0.1.0
)

require (
	github.com/decred/dcrd/dcrec/secp256k1/v4 v4.4.1 // indirect
	github.com/gowebpki/jcs v1.0.1 // indirect
	golang.org/x/crypto v0.56.0 // indirect
	golang.org/x/sys v0.47.0 // indirect
)

replace github.com/marnyg/sap/iroh-go => ../iroh-go

replace github.com/marnyg/sap/protocol => ../protocol
