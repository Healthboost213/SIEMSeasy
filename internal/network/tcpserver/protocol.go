package tcpserver

import (
	"SIEMSEasy/internal/database"
	"SIEMSEasy/internal/network/serializer"
	"encoding/binary"
	"errors"
	"log"
	"net"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"
)

// SIEMSeasy Log Transport Protocol (SLTP)
// SLTP Wire Format:
// [ 4 Bytes : Full Frame Size ] [ 1 Byte : Flags ] [ Variable : Payload ]

// Flags & Signals
// Bit 0 : Message from Server if SET. Else from Worker.
// Bit 1 : Content Toggle - Logs if SET / Rules if UNSET
// Bit 2-4 : Reserved for future needs
// Bits 5 : Heartbeat
// Bits 6 : Backpressure Signal
// Bits 7 : Resume Signal

// Writing Wire Data

const headerSize = 5

const (
	fromServer uint8 = 1 << iota
	transferringLog
	_
	_
	_
	HeartbeatSignal
	BackpressureSignal
	ResumeSignal
)

func EncodeLogSLTP(logStruct database.LogSchema) ([]byte, error) {

	protoData := serializer.LogSchema{
		LogID:           logStruct.LogID[:],
		DeviceID:        logStruct.DeviceID[:],
		SourceAddress:   logStruct.SourceAddress,
		ProductName:     logStruct.ProductName,
		ServiceName:     logStruct.ServiceName,
		Message:         logStruct.Message,
		MessageHash:     logStruct.MessageHash[:],
		ScrapeTimestamp: logStruct.ScrapeTimestamp.UnixNano(),
		RecvTimestamp:   logStruct.RecvTimestamp.UnixNano(),
	}

	wireLength := proto.Size(&protoData)
	messageFrame := make([]byte, headerSize, headerSize+wireLength)

	messageFrame[4] = transferringLog
	binary.BigEndian.PutUint32(messageFrame[0:4], uint32(wireLength+headerSize))

	marshalledData, err := proto.MarshalOptions{}.MarshalAppend(messageFrame, &protoData)
	if err != nil {
		log.Println("Protobuf Error:", err)
	}

	return marshalledData, err

}

// Reading Wire Data

func parseTCPStream(streamBuffer []byte, partialBuffer []byte) ([][]byte, []byte) {
	var extractedMessages [][]byte
	var currentPosition uint32
	streamBuffer = append(partialBuffer, streamBuffer...)
	currentPosition = 0
	for uint32(len(streamBuffer))-currentPosition >= 4 {
		messageLength := binary.BigEndian.Uint32(streamBuffer[currentPosition : currentPosition+4])
		if messageLength > uint32(len(streamBuffer))-currentPosition {
			break
		}
		extractedMessages = append(extractedMessages, streamBuffer[currentPosition:currentPosition+messageLength])
		currentPosition += messageLength
	}
	remainingFrame := append([]byte(nil), streamBuffer[currentPosition:]...)
	return extractedMessages, remainingFrame
}

func ConvertFromProtobuf(protoValue []byte) *database.LogSchema {

	var decodedLog serializer.LogSchema // protobuf struct

	err := proto.Unmarshal(protoValue, &decodedLog)
	if err != nil {
		log.Println("Protobuf Error:", err)
	}

	var convertedLog database.LogSchema
	convertedLog.LogID, _ = uuid.FromBytes(decodedLog.LogID)
	convertedLog.DeviceID, _ = uuid.FromBytes(decodedLog.DeviceID)
	convertedLog.SourceAddress = net.IP(decodedLog.SourceAddress)
	convertedLog.ProductName = decodedLog.ProductName
	convertedLog.ServiceName = decodedLog.ServiceName
	convertedLog.Message = decodedLog.Message
	convertedLog.MessageHash = [32]byte(decodedLog.MessageHash)
	convertedLog.ScrapeTimestamp = time.Unix(0, decodedLog.ScrapeTimestamp)
	convertedLog.RecvTimestamp = time.Unix(0, decodedLog.RecvTimestamp)

	return &convertedLog

}

func DecodeLogSLTP(message []byte) (*database.LogSchema, error) {

	flags := message[4]

	if flags == transferringLog {
		length := binary.BigEndian.Uint32(message[0:4]) - 5
		return ConvertFromProtobuf(message[5 : 5+length]), nil
	}

	return nil, errors.New("error occurred while decoding SLTP Log message")

}
