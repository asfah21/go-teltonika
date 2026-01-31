package teltonika

import (
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"net"
	"go-teltonika/internal/config"
	"go-teltonika/internal/utils"
)

type Server struct {
	cfg *config.Config
}

func NewServer(cfg *config.Config) *Server {
	return &Server{cfg: cfg}
}

func (s *Server) Start() error {
	addr := fmt.Sprintf(":%d", s.cfg.TeltonikaPort)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	defer listener.Close()

	log.Printf("📡 Teltonika TCP Server listening on %s", addr)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Error accepting connection: %v", err)
			continue
		}
		go s.handleConnection(conn)
	}
}

func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()
	
	// Set read timeout if needed
	// conn.SetReadDeadline(time.Now().Add(30 * time.Second))

	// 1. Receive IMEI
	// Format: 2 bytes length + IMEI string
	header := make([]byte, 2)
	if _, err := io.ReadFull(conn, header); err != nil {
		return
	}
	imeiLen := binary.BigEndian.Uint16(header)
	if imeiLen > 20 { // Security check
		return
	}

	imeiBuf := make([]byte, imeiLen)
	if _, err := io.ReadFull(conn, imeiBuf); err != nil {
		return
	}
	imei := string(imeiBuf)
	log.Printf("Device connected: IMEI=%s", imei)

	// 2. Respond with 0x01 (Acceptance)
	conn.Write([]byte{0x01})

	for {
		// 3. Receive Packet
		// Header (00000000) + Length (4) + Codec + Data...
		packetHeader := make([]byte, 8)
		_, err := io.ReadFull(conn, packetHeader)
		if err != nil {
			if err != io.EOF {
				log.Printf("Error reading packet header from %s: %v", imei, err)
			}
			return
		}

		dataLen := binary.BigEndian.Uint32(packetHeader[4:8])
		if dataLen > 10000 { // Max packet size check
			log.Printf("Packet too large from %s: %d", imei, dataLen)
			return
		}

		payload := make([]byte, dataLen+4) // +4 for CRC
		if _, err := io.ReadFull(conn, payload); err != nil {
			log.Printf("Error reading payload from %s: %v", imei, err)
			return
		}

		// Reconstruct full packet for parser
		fullPacket := append(packetHeader, payload...)
		records, count, err := ParsePacket(fullPacket)
		if err != nil {
			log.Printf("Error parsing packet from %s: %v", imei, err)
			return
		}

		log.Printf("Received %d records from %s", count, imei)

		// 4. Save to database
		if err := utils.SaveTeltonikaRecords(imei, records); err != nil {
			log.Printf("Error saving records for %s: %v", imei, err)
		}

		// 5. Acknowledge with number of records (4 bytes)
		ack := make([]byte, 4)
		binary.BigEndian.PutUint32(ack, uint32(count))
		conn.Write(ack)
	}
}
