package tcpserver

import (
	"SIEMSEasy/internal/realtime"
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"io"
	"log"
	"net"
	"os"
)

// Server Listener (Default Port 6205)
// Avoid Using ListenIncoming and

func ListenIncoming(rb *realtime.RingBuffer) {

	tcpAddress, err := net.ResolveTCPAddr("tcp4", ":6205")
	if err != nil {
		log.Fatal("Network Error:", err)
	}

	netListener, err := net.ListenTCP("tcp4", tcpAddress)
	if err != nil {
		log.Println("Network Error:", err)
	}
	defer netListener.Close()

	for {

		currentConnection, err := netListener.Accept()
		if err != nil {
			log.Println("Network Error:", err)
		}
		go requestHandler(currentConnection, rb)

	}

}

func ListenIncomingTLS(rb *realtime.RingBuffer) {

	caRoot, err := os.ReadFile("certs/CARoot/rootCA.pem")
	if err != nil {
		log.Fatal("Cert Error:", err)
	}

	serverCert, err := tls.LoadX509KeyPair("certs/server-cert.pem", "certs/server-key.pem")
	if err != nil {
		log.Fatal("Cert Error:", err)
	}

	caPool := x509.NewCertPool()
	ok := caPool.AppendCertsFromPEM(caRoot)
	if !ok {
		log.Fatal("Cert Error: No certificates found in pool")
	}

	tlsConfig := &tls.Config{
		MinVersion:   tls.VersionTLS13,
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    caPool,
		Certificates: []tls.Certificate{serverCert},
	}

	netListener, err := tls.Listen("tcp4", ":6205", tlsConfig)
	if err != nil {
		log.Println("Network Error:", err)
	}
	defer netListener.Close()

	for {

		currentConnection, err := netListener.Accept()
		if err != nil {
			log.Println("Network Error:", err)
		}
		go requestHandler(currentConnection, rb)

	}

}

func requestHandler(conn net.Conn, rb *realtime.RingBuffer) {

	readBuffer := make([]byte, 4096)
	var partial []byte
	var message [][]byte

	for {
		bytesRead, err := conn.Read(readBuffer)

		// Error Conditions
		if err != nil && err != io.EOF {
			log.Println("Network Error:", err)
			break
		}
		if err == io.EOF {
			break
		}
		if bytesRead == 0 {
			break
		}

		// Message Parsing
		message, partial = parseTCPStream(readBuffer[:bytesRead], partial)
		for _, m := range message {
			entry, _ := DecodeLogSLTP(m)
			rb.Enqueue(*entry)
		}

	}

}

// Worker Connection

func InitiateConnection(networkString string) *net.TCPConn {

	tcpAddress, err := net.ResolveTCPAddr("tcp4", networkString)
	if err != nil {
		log.Println("Network Error:", err)
	}

	netConnector, err := net.DialTCP("tcp4", nil, tcpAddress)
	if err != nil {
		log.Println("Network Error:", err)
	}

	return netConnector

}

func InitiateConnectionTLS(networkString string) *tls.Conn {

	caRoot, err := os.ReadFile("certs/CARoot/rootCA.pem")
	if err != nil {
		log.Fatal("Cert Error:", err)
	}

	clientCert, err := tls.LoadX509KeyPair("certs/client-cert.pem", "certs/client-key.pem")
	if err != nil {
		log.Fatal("Cert Error:", err)
	}

	caPool := x509.NewCertPool()
	ok := caPool.AppendCertsFromPEM(caRoot)
	if !ok {
		log.Fatal("Cert Error: No certificates found in pool")
	}

	tlsConfig := &tls.Config{
		MinVersion:   tls.VersionTLS13,
		RootCAs:      caPool,
		Certificates: []tls.Certificate{clientCert},
	}

	netConnector, err := tls.Dial("tcp4", networkString, tlsConfig)
	if err != nil {
		log.Println("Network Error:", err)
	}

	return netConnector

}

func TransmitMessage(conn *bufio.Writer, sendData *[]byte) {

	_, err := conn.Write(*sendData)
	if err != nil {
		log.Println("Network Error:", err)
	}

}
