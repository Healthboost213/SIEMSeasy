package udpserver

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"time"
)

// UDP Discovery
// SIEMSeasy uses UDP discovery to ensure to allow workers to find managers more easily.
// It is then followed with an mTLS handshake which is then continued into SLTP.

// Message Layout:
// [ 4 Bytes : Magic Bytes ] [ 8 Bytes : Timestamp ] [ TLS Continuation Port : 2 Bytes ]

// Possible States:
// LISTENING | CONFIRMATION | CLOSED

func assembleUdpFrame(message *[14]byte) {

	// magic bytes

	message[0] = 0x45
	message[1] = 0x41
	message[2] = 0x53
	message[3] = 0x59

	// type casting between int64 and uint64 preserves data exactly
	// however should immediately be converted back upon transit to ensure safe reading

	timestamp := uint64(time.Now().UnixNano())
	binary.BigEndian.PutUint64(message[4:12], timestamp)

	tlsPort := uint16(6205)
	binary.BigEndian.PutUint16(message[12:14], tlsPort)

}

func readAndValidateUdpFrame(message []byte) (uint16, error) {

	magicBytes := []byte{0x45, 0x41, 0x53, 0x59}

	if len(message) != 14 || !bytes.Equal(message[0:4], magicBytes) {
		return 0, errors.New("invalid or non-standard udp message received")
	}

	msgTimestamp := time.Unix(0, int64(binary.BigEndian.Uint64(message[4:12])))
	msgAge := time.Since(msgTimestamp)
	if msgAge < (-2*time.Second) || msgAge > (15*time.Second) {
		return 0, errors.New("message outside of valid time interval")
	}

	portNum := binary.BigEndian.Uint16(message[12:14])

	return portNum, nil

}

func SendManagerHeartbeat() {

	var UDPMessage [14]byte

	// check output interfaces
	interfaces, err := net.Interfaces()
	if err != nil {
		log.Fatal("UDP Error:", err)
	}

	var ipList []net.Addr
	var selectedAddr *net.IPNet
	for _, netInterface := range interfaces {
		if netInterface.Name == os.Getenv("OUT_NETWORK_INTERFACE") {
			ipList, err = netInterface.Addrs()
			if err != nil {
				log.Fatal("UDP Error", err)
			}
			for _, addrToTake := range ipList {
				if addr, ok := addrToTake.(*net.IPNet); ok && addr.IP.To4() != nil {
					selectedAddr = addrToTake.(*net.IPNet)
					break
				}
			}
			break
		}
	}

	if selectedAddr == nil {
		log.Fatal("UDP Error: no IPv4 found on interface")
	}

	localAddr := &net.UDPAddr{
		IP:   selectedAddr.IP,
		Port: 0,
	}

	remoteAddr := &net.UDPAddr{
		IP:   net.IP{0xef, 0x00, 0x00, 0x64}, // 239.0.0.100
		Port: 6205,
	}

	// initiate connection

	udpConn, err := net.DialUDP("udp4", localAddr, remoteAddr)
	if err != nil {
		log.Fatal("UDP Error:", err)
	}

	for {
		assembleUdpFrame(&UDPMessage)
		udpConn.Write(UDPMessage[:])
		time.Sleep(5 * time.Second)
	}

}

func ReceiveManagerHeartbeat() string {

	readBuffer := make([]byte, 70)

	// check input interfaces
	interfaces, err := net.Interfaces()
	if err != nil {
		log.Fatal("UDP Error:", err)
	}

	var currentIF net.Interface
	for _, netInterface := range interfaces {
		if netInterface.Name == os.Getenv("IN_NETWORK_INTERFACE") {
			currentIF = netInterface
		}
	}

	groupAddr := &net.UDPAddr{
		IP:   net.IP{0xef, 0x00, 0x00, 0x64}, // 239.0.0.100
		Port: 6205,
	}

	udpConn, err := net.ListenMulticastUDP("udp4", &currentIF, groupAddr)
	if err != nil {
		log.Fatal("UDP Error:", err)
	}

	for {
		bytesRead, remoteAddr, err := udpConn.ReadFromUDPAddrPort(readBuffer)
		if err != nil {
			fmt.Println("UDP Error:", err)
		}
		setPort, err := readAndValidateUdpFrame(readBuffer[:bytesRead])
		if err != nil {
			log.Println("UDP Error:", err)
		} else {
			setIP := remoteAddr.Addr().As4()
			translatedAddr := net.TCPAddr{
				IP:   setIP[:],
				Port: int(setPort),
				Zone: "",
			}
			return translatedAddr.String()
		}
	}
}
