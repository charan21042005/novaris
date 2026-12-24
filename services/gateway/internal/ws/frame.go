// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: REAL-TIME FULL-DUPLEX WEBSOCKET PROTOCOL ENGINE (Phase 5, Day 59)
// FILE: services/gateway/internal/ws/frame.go
// PURPOSE: Pure-Go RFC 6455 WebSocket HTTP/1.1 Upgrade & Binary Frame Codec
// ==============================================================================
//
// 📚 BEGINNER-TO-PRINCIPAL PROTOCOL ARCHITECTURE (RFC 6455 IN PURE GO):
//
// 1. ONE-SHOT HTTP/1.1 UPGRADE HANDSHAKE (RFC 6455 SECTION 4):
//    A browser WebSocket NEVER opens a raw non-HTTP TCP socket directly (that
//    would bypass firewalls and CORS origins). Instead, it begins as HTTP/1.1:
//      GET /ws HTTP/1.1
//      Upgrade: websocket
//      Connection: Upgrade
//      Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==
//      Sec-WebSocket-Version: 13
//
//    To prove to the browser this endpoint genuinely understands WebSockets
//    (and isn't a confused caching HTTP proxy), the server appends the fixed
//    RFC 6455 magic GUID "258EAFA5-E914-47DA-95CA-C5AB0DC85B11", computes the
//    SHA-1 digest, Base64-encodes it, and responds:
//      HTTP/1.1 101 Switching Protocols
//      Upgrade: websocket
//      Connection: Upgrade
//      Sec-WebSocket-Accept: s3pPLMBiTxaQ9kYGzzhZRbK+xOo=
//
// 2. TCP CONNECTION HIJACKING (`http.Hijacker`):
//    Once `101 Switching Protocols` flushes over the wire, HTTP request-response
//    semantics end permanently. Calling `w.(http.Hijacker).Hijack()` hands us
//    the raw TCP `net.Conn` and `bufio.Reader` so Go stays open for hours—
//    pushing frames asynchronously in BOTH directions over one TCP socket!
//
// 3. COMPACT BINARY WIRE FRAMING (2–14 BYTES OVERHEAD VS ~800 B HTTP HEADERS):
//     0                   1                   2                   3
//     0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1
//    +-+-+-+-+-------+-+-------------+-------------------------------+
//    |F|R|R|R| opcode|M| Payload len |    Extended payload length    |
//    |I|S|S|S|  (4)  |A|     (7)     |             (16/64)           |
//    |N|V|V|V|       |S|             |   (if payload len==126/127)   |
//    | |1|2|3|       |K|             |                               |
//    +-+-+-+-+-------+-+-------------+ - - - - - - - - - - - - - - - +
//    |     Extended payload length continued, if payload len == 127  |
//    + - - - - - - - - - - - - - - - +-------------------------------+
//    |                               |Masking-key, if MASK set to 1  |
//    +-------------------------------+-------------------------------+
//    | Masking-key (continued)       |          Payload Data         |
//    +-------------------------------- - - - - - - - - - - - - - - - +
//
//    Notice RFC 6455 Security Rules:
//    - Client -> Server frames MUST set MASK=1 and XOR every payload byte using
//      a fresh 32-bit random key (`payload[i] ^= mask[i%4]`) to prevent proxy
//      cache-poisoning attacks.
//    - Server -> Client frames MUST set MASK=0 (unmasked) for minimal CPU cost.
// ==============================================================================

package ws

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

const (
	// RFC6455GUID is the mandatory constant concatenated to Sec-WebSocket-Key during handshake.
	RFC6455GUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

	// MaxFramePayloadBytes bounds incoming frames cleanly against memory exhaustion DoS.
	MaxFramePayloadBytes = 64 * 1024 // 64 KiB
)

// Opcode enumerates RFC 6455 WebSocket 4-bit frame types.
type Opcode byte

const (
	OpcodeContinuation Opcode = 0x0
	OpcodeText         Opcode = 0x1
	OpcodeBinary       Opcode = 0x2
	OpcodeClose        Opcode = 0x8
	OpcodePing         Opcode = 0x9
	OpcodePong         Opcode = 0xA
)

var (
	ErrNotUpgradeRequest   = errors.New("ws: missing HTTP Upgrade: websocket or Connection: Upgrade header")
	ErrUnsupportedVersion  = errors.New("ws: Sec-WebSocket-Version must equal 13")
	ErrMissingWebSocketKey = errors.New("ws: missing Sec-WebSocket-Key header")
	ErrHijackNotSupported  = errors.New("ws: http.ResponseWriter does not implement http.Hijacker")
	ErrUnmaskedClientFrame = errors.New("ws: RFC 6455 violation — client frames must be masked")
	ErrPayloadTooLarge     = errors.New("ws: frame payload exceeds MaxFramePayloadBytes")
	ErrInvalidControlFrame = errors.New("ws: control frames must have FIN=1 and payload <= 125 bytes")
)

// Frame represents a single decoded RFC 6455 WebSocket frame.
type Frame struct {
	FIN     bool
	Opcode  Opcode
	Masked  bool
	Payload []byte
}

// ComputeAcceptKey returns the RFC 6455 Section 4.2.2 `Sec-WebSocket-Accept` hash
// derived from the client's `Sec-WebSocket-Key`.
func ComputeAcceptKey(clientKey string) string {
	h := sha1.New()
	_, _ = io.WriteString(h, strings.TrimSpace(clientKey)+RFC6455GUID)
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

// headerContainsToken checks comma-separated HTTP header lists case-insensitively
// (needed because browsers/proxies may send `Connection: keep-alive, Upgrade`).
func headerContainsToken(headerVal, target string) bool {
	for _, part := range strings.Split(headerVal, ",") {
		if strings.EqualFold(strings.TrimSpace(part), target) {
			return true
		}
	}
	return false
}

// UpgradeHTTP validates the RFC 6455 HTTP/1.1 Upgrade request, hijacks the underlying
// TCP socket, clears inherited server read/write deadlines, and sends `101 Switching Protocols`.
func UpgradeHTTP(w http.ResponseWriter, r *http.Request) (net.Conn, *bufio.ReadWriter, error) {
	if r.Method != http.MethodGet {
		http.Error(w, `{"error":"method_not_allowed"}`, http.StatusMethodNotAllowed)
		return nil, nil, ErrNotUpgradeRequest
	}
	if !strings.EqualFold(strings.TrimSpace(r.Header.Get("Upgrade")), "websocket") ||
		!headerContainsToken(r.Header.Get("Connection"), "upgrade") {
		http.Error(w, `{"error":"upgrade_required","message":"expected WebSocket HTTP Upgrade handshake"}`, http.StatusUpgradeRequired)
		return nil, nil, ErrNotUpgradeRequest
	}
	if strings.TrimSpace(r.Header.Get("Sec-WebSocket-Version")) != "13" {
		w.Header().Set("Sec-WebSocket-Version", "13")
		http.Error(w, `{"error":"unsupported_ws_version"}`, http.StatusBadRequest)
		return nil, nil, ErrUnsupportedVersion
	}
	clientKey := strings.TrimSpace(r.Header.Get("Sec-WebSocket-Key"))
	if clientKey == "" {
		http.Error(w, `{"error":"missing_ws_key"}`, http.StatusBadRequest)
		return nil, nil, ErrMissingWebSocketKey
	}

	hijacker, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, `{"error":"hijack_unsupported"}`, http.StatusInternalServerError)
		return nil, nil, ErrHijackNotSupported
	}

	conn, brw, err := hijacker.Hijack()
	if err != nil {
		return nil, nil, fmt.Errorf("ws: hijacking TCP socket: %w", err)
	}

	// Clear Go http.Server's ReadTimeout/WriteTimeout inherited on the hijacked net.Conn
	// so idle long-lived dashboard streams are NOT severed after 10 seconds!
	_ = conn.SetDeadline(time.Time{})

	acceptKey := ComputeAcceptKey(clientKey)
	handshake := fmt.Sprintf(
		"HTTP/1.1 101 Switching Protocols\r\n"+
			"Upgrade: websocket\r\n"+
			"Connection: Upgrade\r\n"+
			"Sec-WebSocket-Accept: %s\r\n"+
			"X-Novaris-Protocol: rfc6455\r\n\r\n",
		acceptKey,
	)

	if _, err := brw.WriteString(handshake); err != nil {
		_ = conn.Close()
		return nil, nil, fmt.Errorf("ws: writing 101 handshake: %w", err)
	}
	if err := brw.Flush(); err != nil {
		_ = conn.Close()
		return nil, nil, fmt.Errorf("ws: flushing 101 handshake: %w", err)
	}

	return conn, brw, nil
}

// ReadFrame parses one RFC 6455 frame from `r`. Setting `requireMask=true` enforces
// strict server-side client-masking compliance per RFC 6455 Section 5.1.
func ReadFrame(r io.Reader, requireMask bool) (Frame, error) {
	var header [2]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		return Frame{}, err
	}

	fin := (header[0] & 0x80) != 0
	opcode := Opcode(header[0] & 0x0F)
	masked := (header[1] & 0x80) != 0
	lenField := uint64(header[1] & 0x7F)

	if requireMask && !masked {
		return Frame{}, ErrUnmaskedClientFrame
	}

	var payloadLen uint64
	switch lenField {
	case 126:
		var ext [2]byte
		if _, err := io.ReadFull(r, ext[:]); err != nil {
			return Frame{}, err
		}
		payloadLen = uint64(binary.BigEndian.Uint16(ext[:]))
	case 127:
		var ext [8]byte
		if _, err := io.ReadFull(r, ext[:]); err != nil {
			return Frame{}, err
		}
		payloadLen = binary.BigEndian.Uint64(ext[:])
	default:
		payloadLen = lenField
	}

	isControl := (opcode & 0x08) != 0
	if isControl && (!fin || payloadLen > 125) {
		return Frame{}, ErrInvalidControlFrame
	}
	if payloadLen > MaxFramePayloadBytes {
		return Frame{}, fmt.Errorf("%w: %d bytes", ErrPayloadTooLarge, payloadLen)
	}

	var maskKey [4]byte
	if masked {
		if _, err := io.ReadFull(r, maskKey[:]); err != nil {
			return Frame{}, err
		}
	}

	payload := make([]byte, payloadLen)
	if payloadLen > 0 {
		if _, err := io.ReadFull(r, payload); err != nil {
			return Frame{}, err
		}
		if masked {
			for i := range payload {
				payload[i] ^= maskKey[i&3]
			}
		}
	}

	return Frame{
		FIN:     fin,
		Opcode:  opcode,
		Masked:  masked,
		Payload: payload,
	}, nil
}

// EncodeServerFrame packs an unmasked RFC 6455 server->client frame directly into bytes.
func EncodeServerFrame(opcode Opcode, payload []byte) []byte {
	n := len(payload)
	var header []byte

	firstByte := byte(0x80) | byte(opcode&0x0F) // FIN=1, RSV=000, Opcode
	switch {
	case n <= 125:
		header = []byte{firstByte, byte(n)}
	case n <= 65535:
		header = make([]byte, 4)
		header[0] = firstByte
		header[1] = 126
		binary.BigEndian.PutUint16(header[2:4], uint16(n))
	default:
		header = make([]byte, 10)
		header[0] = firstByte
		header[1] = 127
		binary.BigEndian.PutUint64(header[2:10], uint64(n))
	}

	frameBytes := make([]byte, len(header)+n)
	copy(frameBytes, header)
	copy(frameBytes[len(header):], payload)
	return frameBytes
}

// WriteServerFrame writes a complete unmasked RFC 6455 frame and flushes if `w` is buffered.
func WriteServerFrame(w io.Writer, opcode Opcode, payload []byte) error {
	raw := EncodeServerFrame(opcode, payload)
	if _, err := w.Write(raw); err != nil {
		return err
	}
	if flusher, ok := w.(*bufio.Writer); ok {
		return flusher.Flush()
	}
	if rw, ok := w.(*bufio.ReadWriter); ok {
		return rw.Flush()
	}
	return nil
}

// EncodeMaskedClientFrame builds a valid masked RFC 6455 frame for client tests & probes.
func EncodeMaskedClientFrame(opcode Opcode, payload []byte, maskKey [4]byte) []byte {
	n := len(payload)
	var header []byte
	firstByte := byte(0x80) | byte(opcode&0x0F)
	switch {
	case n <= 125:
		header = []byte{firstByte, byte(0x80 | byte(n))}
	case n <= 65535:
		header = make([]byte, 4)
		header[0] = firstByte
		header[1] = 0x80 | 126
		binary.BigEndian.PutUint16(header[2:4], uint16(n))
	default:
		header = make([]byte, 10)
		header[0] = firstByte
		header[1] = 0x80 | 127
		binary.BigEndian.PutUint64(header[2:10], uint64(n))
	}

	out := make([]byte, len(header)+4+n)
	copy(out, header)
	copy(out[len(header):len(header)+4], maskKey[:])
	for i := range payload {
		out[len(header)+4+i] = payload[i] ^ maskKey[i&3]
	}
	return out
}
