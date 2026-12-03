package udpserver

// UDP Discovery
// SIEMSeasy uses UDP discovery to ensure to allow workers to find managers more easily.
// It is then followed with an mTLS handshake which is then continued into SLTP.

// Message Layout:
// [ 8 Bytes : Timestamp ] [ TCP Continuation Port : 2 Bytes ] [ Hostname : Variable ]

// Possible States:
// LISTENING | CONFIRMATION | CLOSED
