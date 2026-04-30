package internal

import (
	"encoding/binary"
	"fmt"
	"log"
	"net"
	"strings"
	"time"
)

type DnsHeader struct {
	ID      uint16
	Flags   uint16
	QDCount uint16
	ANCount uint16
	NSCount uint16
	ARCount uint16
}

func (header *DnsHeader) IsQuery() bool {
	//isolate the last bit, this determines if its a query or response
	return header.Flags>>15 == 0
}

func (header *DnsHeader) IsResponse() bool {
	return header.Flags>>15 == 1
}

func ResponseFlags(queryFlags uint16) uint16 {
	const (
		QR uint16 = 1 << 15 //response flag
		RA uint16 = 1 << 7  //recursion available flag
	)

	rd := queryFlags & (1 << 8) // isolate and preserve the recursion bit
	//if the client didn't set the recursion bit it produces a 0.
	//why bother? apparently its polite DNS behavior, we echo it back to say that we saw it.

	//bitwise OR, if any of these are 1 it returns 1
	return QR | rd | RA
}

func ParseDnsHeader(buf []byte) (DnsHeader, error) {
	if len(buf) < 12 {
		return DnsHeader{}, fmt.Errorf("packet too short for header: %d bytes", len(buf))
	}

	return DnsHeader{
		ID:      binary.BigEndian.Uint16(buf[0:2]),
		Flags:   binary.BigEndian.Uint16(buf[2:4]),
		QDCount: binary.BigEndian.Uint16(buf[4:6]),
		ANCount: binary.BigEndian.Uint16(buf[6:8]),
		NSCount: binary.BigEndian.Uint16(buf[8:10]),
		ARCount: binary.BigEndian.Uint16(buf[10:12]),
	}, nil
}

// ParseDomainName decodes a DNS name starting at buf[offset]
// Returns the name (google.com) and the offset of the byte AFTER the name
// Handles pointer compression
func ParseDomainName(buf []byte, offset int) (string, int, error) {
	var labels []string
	originalOffset := -1 //helps us return the correct offset if we follow a pointer
	visited := make(map[int]bool)

	for {
		if offset >= len(buf) {
			return "", 0, fmt.Errorf("domain name too large for %d bytes", len(buf))
		}

		length := int(buf[offset])
		if length == 0 {
			//end of name
			offset++
			break
		}

		//Top 2 bits -> compression pointer
		if length&0xC0 == 0xC0 {
			if offset+1 >= len(buf) {
				return "", 0, fmt.Errorf("compression pointer truncated")
			}

			pointer := int(binary.BigEndian.Uint16(buf[offset:offset+2]) & 0x3FFF)
			if visited[pointer] {
				return "", 0, fmt.Errorf("compression pointer loop detected at offset %d", pointer)
			}
			visited[pointer] = true
			if originalOffset == -1 {
				originalOffset = offset + 2
			}
			offset = pointer
			continue
		}

		//normal label
		offset++
		if offset+length > len(buf) {
			return "", 0, fmt.Errorf("label runs off end of packet")
		}
		labels = append(labels, string(buf[offset:offset+length]))
		offset += length
	}

	if originalOffset != -1 {
		offset = originalOffset
	}
	return strings.Join(labels, ".") + ".", offset, nil
}

// EncodeName encodes a DNS name (google.com) into a DNS label format.
func EncodeName(name string) []byte {
	name = strings.TrimSuffix(name, ".")
	var out []byte

	for _, label := range strings.Split(name, ".") {
		out = append(out, byte(len(label)))
		out = append(out, []byte(label)...)
	}

	out = append(out, 0x00) //null
	return out
}

// BuildResponse constructs a DNS Record A Response
func BuildResponse(query []byte, header DnsHeader, name string, ip net.IP) ([]byte, error) {
	var resp []byte
	ip = ip.To4()
	if ip == nil {
		return nil, fmt.Errorf("invalid or non-IPv4 address for %s", name)
	}

	respHeader := make([]byte, 12)
	binary.BigEndian.PutUint16(respHeader[0:2], header.ID)
	binary.BigEndian.PutUint16(respHeader[2:4], ResponseFlags(header.Flags))
	binary.BigEndian.PutUint16(respHeader[4:6], 1)   // QDCOUNT = 1
	binary.BigEndian.PutUint16(respHeader[6:8], 1)   // ANCOUNT = 1
	binary.BigEndian.PutUint16(respHeader[8:10], 0)  // NSCOUNT = 0
	binary.BigEndian.PutUint16(respHeader[10:12], 0) // ARCOUNT = 0
	resp = append(resp, respHeader...)

	resp = append(resp, EncodeName(name)...) // echo question back
	resp = append(resp, 0x00, 0x01)          // QType = A
	resp = append(resp, 0x00, 0x01)          // Qclass = IN

	//build our answer
	resp = append(resp, 0xC0, 0x0C)
	resp = append(resp, 0x00, 0x01)                 // type = A
	resp = append(resp, 0x00, 0x01)                 // class = in
	resp = append(resp, 0x00, 0x00, 0x00, 0x3C)     // TTL = 60 seconds
	resp = append(resp, 0x00, 0x04)                 // rdlength = 4 bytes
	resp = append(resp, ip[0], ip[1], ip[2], ip[3]) // RData = IPV4

	return resp, nil
}

func ParseQuestion(buf []byte) (name string, qtype uint16, qclass uint16, end int, err error) {
	name, end, err = ParseDomainName(buf, 12)
	if err != nil {
		return
	}
	if end+4 > len(buf) {
		err = fmt.Errorf("question section truncated")
		return
	}
	qtype = binary.BigEndian.Uint16(buf[end : end+2])
	qclass = binary.BigEndian.Uint16(buf[end+2 : end+4])
	end += 4
	return
}

func BuildDomainDoesntExistResponse(query []byte, header DnsHeader, name string) []byte {
	var resp []byte

	responseHeader := make([]byte, 12)
	binary.BigEndian.PutUint16(responseHeader[0:2], header.ID)

	flags := ResponseFlags(header.Flags) | 0x0003 // RCODE = 3 (NXDOMAIN)
	binary.BigEndian.PutUint16(responseHeader[2:4], flags)
	binary.BigEndian.PutUint16(responseHeader[4:6], 1) // QDCOUNT
	binary.BigEndian.PutUint16(responseHeader[6:8], 0) // ANCOUNT = 0
	binary.BigEndian.PutUint16(responseHeader[8:10], 0)
	binary.BigEndian.PutUint16(responseHeader[10:12], 0)
	resp = append(resp, responseHeader...)

	resp = append(resp, EncodeName(name)...)
	resp = append(resp, 0x00, 0x01)
	resp = append(resp, 0x00, 0x01)

	return resp
}

func ForwardToUpstreams(query []byte, environment Environment) ([]byte, error) {
	var forwardedErr error
	for _, upstream := range environment.Upstream {
		ans, err := forwardRequest(query, upstream)
		if err != nil {
			forwardedErr = err
			continue
		}

		return ans, nil
	}

	return nil, forwardedErr
}

func forwardRequest(query []byte, upstream string) ([]byte, error) {
	conn, err := net.Dial("udp", upstream)
	if err != nil {
		return nil, fmt.Errorf("error connecting to upstream %s: %v", upstream, err)
	}

	err = conn.SetDeadline(time.Now().Add(30 * time.Second))
	if err != nil {
		log.Printf("ERROR: error setting upstream connection deadline: %v\n", err)
		return nil, err
	}

	defer conn.Close()

	_, err = conn.Write(query)
	if err != nil {
		return nil, fmt.Errorf("error sending query to upstream %s: %v", upstream, err)
	}

	buf := make([]byte, 512)
	n, err := conn.Read(buf)
	if err != nil {
		return nil, fmt.Errorf("error reading response from upstream %s: %v", upstream, err)
	}

	return buf[:n], nil
}
