package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"time"
)

// Cliente mínimo do protocolo Source RCON, usado pelo ARK.
const (
	pktAuth = 3
	pktExec = 2
)

func rconCommand(port int, password, command string, timeout time.Duration) (string, error) {
	if password == "" {
		return "", errors.New(L("defina a senha de admin do servidor para usar o RCON", "set the server admin password to use RCON"))
	}
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	conn, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		return "", fmt.Errorf(L("não foi possível conectar no RCON (%s) — o servidor terminou de carregar?", "could not connect to RCON (%s) — has the server finished loading?"), addr)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(timeout))

	if err := writePacket(conn, 1, pktAuth, password); err != nil {
		return "", err
	}
	for {
		id, typ, _, err := readPacket(conn)
		if err != nil {
			return "", fmt.Errorf("RCON: %w", err)
		}
		if typ == 2 { // SERVERDATA_AUTH_RESPONSE
			if id == -1 {
				return "", errors.New(L("senha de admin (RCON) incorreta", "wrong admin (RCON) password"))
			}
			break
		}
	}
	if err := writePacket(conn, 2, pktExec, command); err != nil {
		return "", err
	}
	_, _, body, err := readPacket(conn)
	if err != nil {
		return "", fmt.Errorf("RCON: %w", err)
	}
	return body, nil
}

func writePacket(w io.Writer, id, typ int32, body string) error {
	var buf bytes.Buffer
	_ = binary.Write(&buf, binary.LittleEndian, int32(4+4+len(body)+2))
	_ = binary.Write(&buf, binary.LittleEndian, id)
	_ = binary.Write(&buf, binary.LittleEndian, typ)
	buf.WriteString(body)
	buf.Write([]byte{0, 0})
	_, err := w.Write(buf.Bytes())
	return err
}

func readPacket(r io.Reader) (int32, int32, string, error) {
	var size int32
	if err := binary.Read(r, binary.LittleEndian, &size); err != nil {
		return 0, 0, "", err
	}
	if size < 10 || size > 1<<20 {
		return 0, 0, "", fmt.Errorf(L("pacote inválido (%d bytes)", "invalid packet (%d bytes)"), size)
	}
	b := make([]byte, size)
	if _, err := io.ReadFull(r, b); err != nil {
		return 0, 0, "", err
	}
	id := int32(binary.LittleEndian.Uint32(b[0:4]))
	typ := int32(binary.LittleEndian.Uint32(b[4:8]))
	return id, typ, string(bytes.TrimRight(b[8:], "\x00")), nil
}
