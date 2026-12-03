package tcpserver

import (
	"SIEMSEasy/internal/realtime"
	"io"
	"log"
	"net"
)

// Server Listener (Default Port 6205)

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

func InitiateConnection() *net.TCPConn {

	tcpAddress, err := net.ResolveTCPAddr("tcp4", "127.0.0.1:6205")
	if err != nil {
		log.Println("Network Error:", err)
	}

	netConnector, err := net.DialTCP("tcp4", nil, tcpAddress)
	if err != nil {
		log.Println("Network Error:", err)
	}

	return netConnector

}

func TransmitMessage(conn *net.TCPConn, sendData *[]byte) {

	_, err := conn.Write(*sendData)
	if err != nil {
		log.Println("Network Error:", err)
	}

}
