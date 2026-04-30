package internal

import (
	"log"
	"net"
	"os"
	"strconv"
	"strings"
)

type Environment struct {
	/// Fallback DNS urls as a comma delimited list. 8.8.8.8 for Google; 1.1.1.1 for CloudFlare
	Upstream []string
	Port     int
}

func LoadEnvironmentVariables() *Environment {
	upstream := os.Getenv("UPSTREAM")
	if upstream == "" {
		log.Printf("WARNING: UPSTREAM environment variable not set")
	}

	var upstreams []string

	if upstream != "" {
		for _, addr := range strings.Split(upstream, ",") {
			addr = strings.TrimSpace(addr)
			if addr == "" {
				continue
			}
			// default port to 53 if not specified
			if _, _, err := net.SplitHostPort(addr); err != nil {
				addr = addr + ":53"
			}
			upstreams = append(upstreams, addr)
		}

		if len(upstreams) == 0 {
			log.Fatal("UPSTREAM contains no valid addresses")
		}
	}

	portStr := os.Getenv("PORT")
	if portStr == "" {
		log.Printf("WARNING: PORT environment variable not set... defaulting to 8053")
		portStr = "8053"
	}

	port, err := strconv.Atoi(portStr)
	if err != nil {
		log.Fatal("PORT must be an integer")
	}

	return &Environment{
		Upstream: upstreams,
		Port:     port,
	}
}
