package main

import (
	"SIEMSEasy/internal/database"
	"SIEMSEasy/internal/network/tcpserver"
	"bufio"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"log"
	"net"
	"time"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Println("DotEnv Error:", err)
	}

	testUUID, _ := uuid.NewRandom()
	testHash := sha256.Sum256([]byte("Hello world"))
	testIP := net.IP([]byte{0xff, 0xff, 0xff, 0xff})
	testLog := database.LogSchema{
		LogID:           testUUID,
		DeviceID:        testUUID,
		SourceAddress:   testIP,
		ProductName:     make([]byte, 250),
		ServiceName:     make([]byte, 250),
		Message:         make([]byte, 500),
		MessageHash:     testHash,
		ScrapeTimestamp: time.Now(),
		RecvTimestamp:   time.Now(),
	}
	rand.Read(testLog.ProductName)
	rand.Read(testLog.ServiceName)
	rand.Read(testLog.Message)
	bytesData, _ := tcpserver.EncodeLogSLTP(testLog)
	conn := tcpserver.InitiateConnectionTLS()
	defer conn.Close()

	start := time.Now()
	buf := bufio.NewWriterSize(conn, 65536)
	for i := 0; i < 65536; i++ {
		tcpserver.TransmitMessage(buf, &bytesData)
	}

	err = buf.Flush()
	if err != nil {
		log.Println(err)
	}

	fmt.Println("Time Elapsed", time.Since(start))

}
