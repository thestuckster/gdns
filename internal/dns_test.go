package internal

import (
	"encoding/binary"
	"net"
	"testing"
)

func makeHeader(id, flags, qdcount, ancount, nscount, arcount uint16) []byte {
	buf := make([]byte, 12)
	binary.BigEndian.PutUint16(buf[0:2], id)
	binary.BigEndian.PutUint16(buf[2:4], flags)
	binary.BigEndian.PutUint16(buf[4:6], qdcount)
	binary.BigEndian.PutUint16(buf[6:8], ancount)
	binary.BigEndian.PutUint16(buf[8:10], nscount)
	binary.BigEndian.PutUint16(buf[10:12], arcount)
	return buf
}

// encodeName encodes a dot-separated name into DNS wire format for use in test packets.
func encodedName(name string) []byte {
	return EncodeName(name)
}

func TestParseDnsHeader_Valid(t *testing.T) {
	buf := makeHeader(0x1234, 0x0100, 1, 0, 0, 0)
	h, err := ParseDnsHeader(buf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if h.ID != 0x1234 {
		t.Errorf("ID: got %x, want %x", h.ID, 0x1234)
	}
	if h.QDCount != 1 {
		t.Errorf("QDCount: got %d, want 1", h.QDCount)
	}
}

func TestParseDnsHeader_TooShort(t *testing.T) {
	_, err := ParseDnsHeader([]byte{0x00, 0x01})
	if err == nil {
		t.Fatal("expected error for short buffer, got nil")
	}
}

func TestIsQuery(t *testing.T) {
	h := DnsHeader{Flags: 0x0100} // QR=0
	if !h.IsQuery() {
		t.Error("expected IsQuery to be true")
	}
	if h.IsResponse() {
		t.Error("expected IsResponse to be false")
	}
}

func TestIsResponse(t *testing.T) {
	h := DnsHeader{Flags: 0x8180} // QR=1
	if h.IsQuery() {
		t.Error("expected IsQuery to be false")
	}
	if !h.IsResponse() {
		t.Error("expected IsResponse to be true")
	}
}

func TestResponseFlags_SetsQRAndRA(t *testing.T) {
	flags := ResponseFlags(0x0000)
	if flags>>15 != 1 {
		t.Error("QR bit not set")
	}
	if flags&(1<<7) == 0 {
		t.Error("RA bit not set")
	}
}

func TestResponseFlags_PreservesRD(t *testing.T) {
	withRD := ResponseFlags(1 << 8)
	if withRD&(1<<8) == 0 {
		t.Error("RD bit should be preserved when set in query")
	}

	withoutRD := ResponseFlags(0x0000)
	if withoutRD&(1<<8) != 0 {
		t.Error("RD bit should not be set when absent in query")
	}
}

func TestEncodeName_RoundTrip(t *testing.T) {
	name := "google.com."
	encoded := EncodeName(name)
	decoded, _, err := ParseDomainName(encoded, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if decoded != name {
		t.Errorf("got %q, want %q", decoded, name)
	}
}

func TestParseDomainName_CompressionPointer(t *testing.T) {
	// Build a packet where the question name uses a pointer back to offset 12
	// Header (12 bytes) + "google" + "com" + null at offset 12
	buf := makeHeader(1, 0, 1, 0, 0, 0)
	buf = append(buf, encodedName("google.com.")...) // offset 12
	// Now add a name that's just a pointer to offset 12
	pointerOffset := len(buf)
	buf = append(buf, 0xC0, 0x0C) // pointer to offset 12

	name, end, err := ParseDomainName(buf, pointerOffset)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if name != "google.com." {
		t.Errorf("got %q, want %q", name, "google.com.")
	}
	if end != pointerOffset+2 {
		t.Errorf("end offset: got %d, want %d", end, pointerOffset+2)
	}
}

func TestParseDomainName_PointerLoop(t *testing.T) {
	// Two pointers pointing at each other
	buf := makeHeader(1, 0, 1, 0, 0, 0)
	// offset 12: pointer to 14, offset 14: pointer to 12
	buf = append(buf, 0xC0, 0x0E) // offset 12 -> 14
	buf = append(buf, 0xC0, 0x0C) // offset 14 -> 12
	_, _, err := ParseDomainName(buf, 12)
	if err == nil {
		t.Fatal("expected error for pointer loop, got nil")
	}
}

func TestParseDomainName_TruncatedPacket(t *testing.T) {
	_, _, err := ParseDomainName([]byte{}, 0)
	if err == nil {
		t.Fatal("expected error for empty buffer, got nil")
	}
}

func TestParseDomainName_LabelRunsOff(t *testing.T) {
	// Length byte says 10 but only 3 bytes follow
	buf := []byte{0x0A, 'a', 'b', 'c'}
	_, _, err := ParseDomainName(buf, 0)
	if err == nil {
		t.Fatal("expected error for truncated label, got nil")
	}
}

func TestParseQuestion_Valid(t *testing.T) {
	buf := makeHeader(1, 0x0100, 1, 0, 0, 0)
	buf = append(buf, encodedName("example.com.")...)
	buf = append(buf, 0x00, 0x01) // QTYPE A
	buf = append(buf, 0x00, 0x01) // QCLASS IN

	name, qtype, qclass, _, err := ParseQuestion(buf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if name != "example.com." {
		t.Errorf("name: got %q, want %q", name, "example.com.")
	}
	if qtype != 1 {
		t.Errorf("qtype: got %d, want 1", qtype)
	}
	if qclass != 1 {
		t.Errorf("qclass: got %d, want 1", qclass)
	}
}

func TestParseQuestion_Truncated(t *testing.T) {
	// Header only, no question section
	buf := makeHeader(1, 0x0100, 1, 0, 0, 0)
	_, _, _, _, err := ParseQuestion(buf)
	if err == nil {
		t.Fatal("expected error for missing question section, got nil")
	}
}

func TestBuildResponse_Valid(t *testing.T) {
	header := DnsHeader{ID: 0xABCD, Flags: 0x0100}
	query := makeHeader(0xABCD, 0x0100, 1, 0, 0, 0)
	ip := net.ParseIP("1.2.3.4")

	resp, err := BuildResponse(query, header, "example.com.", ip)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	respID := binary.BigEndian.Uint16(resp[0:2])
	if respID != 0xABCD {
		t.Errorf("response ID: got %x, want %x", respID, 0xABCD)
	}

	// QR bit must be set
	respFlags := binary.BigEndian.Uint16(resp[2:4])
	if respFlags>>15 != 1 {
		t.Error("QR bit not set in response flags")
	}

	// Last 4 bytes are the IP
	gotIP := resp[len(resp)-4:]
	if gotIP[0] != 1 || gotIP[1] != 2 || gotIP[2] != 3 || gotIP[3] != 4 {
		t.Errorf("IP in response: got %v, want [1 2 3 4]", gotIP)
	}
}

func TestBuildResponse_InvalidIP(t *testing.T) {
	header := DnsHeader{ID: 1}
	query := makeHeader(1, 0, 1, 0, 0, 0)
	_, err := BuildResponse(query, header, "example.com.", nil)
	if err == nil {
		t.Fatal("expected error for nil IP, got nil")
	}
}

func TestBuildResponse_IPv6Rejected(t *testing.T) {
	header := DnsHeader{ID: 1}
	query := makeHeader(1, 0, 1, 0, 0, 0)
	ip := net.ParseIP("2001:db8::1") // IPv6 only
	_, err := BuildResponse(query, header, "example.com.", ip)
	if err == nil {
		t.Fatal("expected error for IPv6 address, got nil")
	}
}

func TestBuildDomainDoesntExistResponse(t *testing.T) {
	header := DnsHeader{ID: 0x0001, Flags: 0x0100}
	query := makeHeader(0x0001, 0x0100, 1, 0, 0, 0)

	resp := BuildDomainDoesntExistResponse(query, header, "notreal.example.")

	respID := binary.BigEndian.Uint16(resp[0:2])
	if respID != 0x0001 {
		t.Errorf("response ID: got %x, want 0x0001", respID)
	}

	flags := binary.BigEndian.Uint16(resp[2:4])
	if flags&0x000F != 3 {
		t.Errorf("RCODE: got %d, want 3 (NXDOMAIN)", flags&0x000F)
	}
	if flags>>15 != 1 {
		t.Error("QR bit not set")
	}
}
