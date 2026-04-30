package main

import (
	"gdns/internal"
	"log"
	"net"
)

func main() {

	db, err := internal.OpenDB("gdns.db")
	if err != nil {
		log.Fatalf("Error opening DB: %v", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Fatalf("Error closing DB: %v", err)
		}
	}()

	log.Printf("Starting GDNS...\n")
	env := internal.LoadEnvironmentVariables()
	log.Printf("Environment variables: %v\n", env)

	addr := &net.UDPAddr{Port: env.Port} //8053 is a safe unprivileged port; 53 for production
	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := conn.Close(); err != nil {
			log.Printf("ERROR: closing listener: %v\n", err)
		}
	}()

	log.Printf("GDNS listening on :%d...\n", addr.Port)

	ws := internal.NewWebServer(db, env.WebPort)
	go func() {
		if err := ws.Start(); err != nil {
			log.Fatalf("Web server error: %v", err)
		}
	}()

	buf := make([]byte, 512)
	for {
		n, clientAddr, err := conn.ReadFromUDP(buf)
		if err != nil {
			log.Printf("ERROR: error reading from UDP: %v\n", err)
			continue
		}

		query := make([]byte, n)
		copy(query, buf[:n]) //ensure the go routines get their own copy
		go handleQuery(conn, clientAddr, query, *env, db)
	}
}

func handleQuery(conn *net.UDPConn, addr *net.UDPAddr, buf []byte, env internal.Environment, db *internal.DB) {
	header, err := internal.ParseDnsHeader(buf)
	if err != nil {
		log.Printf("Bad DNS header: %v\n", err)
		return
	}

	//only handle standard queries (QR 0, opcode 0)
	if !header.IsQuery() {
		log.Println("Not a standard request... ignoring")
		return
	}

	name, questionType, _, _, err := internal.ParseQuestion(buf)
	if err != nil {
		log.Printf("Bad question: %v\n", err)
		return
	}

	log.Printf("query\t id=%-5d type=%-5d name=%s\n", header.ID, questionType, name)

	var response []byte

	//we only answer A record queries, anything else is forwarded to the upstreams
	if questionType == 1 {
		entry, err := db.LookUpLocalIP(name)
		if err != nil {
			log.Printf("Error Looking Up Local Domain: %v\n", err)
		}

		if entry != nil {
			log.Printf("local %s --> %s\n", entry.Name, entry.IP)
			response, err = internal.BuildResponse(buf, header, entry.Name, net.ParseIP(entry.IP))
			if err != nil {
				log.Printf("Error building local response for dns name: %s: %v\n", entry.Name, err)
			}
		}
	}

	//forward to upstream
	if response == nil {
		log.Printf("Forwarding to upstream %s", name)
		upResponse, err := internal.ForwardToUpstreams(buf, env)
		if err != nil {
			log.Printf("ERROR: forwarding to upstream: %v\n", err)
			response = internal.BuildDomainDoesntExistResponse(buf, header, name)
		} else {
			response = upResponse
		}
	}

	if response == nil {
		log.Printf("ERROR: no response to send for %s\n", name)
		return
	}

	_, err = conn.WriteToUDP(response, addr)
	if err != nil {
		log.Printf("ERROR: sending response: %v\n", err)
	}
}
