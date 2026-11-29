module github.com/marnyg/sap/actors

go 1.26.0

require github.com/marnyg/sap/protocol v0.1.1

require (
	github.com/decred/dcrd/dcrec/secp256k1/v4 v4.4.1 // indirect
	github.com/gowebpki/jcs v1.0.1 // indirect
	github.com/marnyg/sap/iroh-go v0.1.1 // indirect
	github.com/marnyg/sap/iroh-transport v0.1.1
	golang.org/x/crypto v0.56.0 // indirect
	golang.org/x/sys v0.48.0 // indirect
)

replace github.com/marnyg/sap/protocol => ../protocol

replace github.com/marnyg/sap/iroh-transport => ../iroh-transport

replace github.com/marnyg/sap/iroh-go => ../iroh-go
