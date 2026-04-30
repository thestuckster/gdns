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
	WebPort  int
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

	port := getDnsPort()
	webPort := getWebPort()

	return &Environment{
		Upstream: upstreams,
		Port:     port,
		WebPort:  webPort,
	}
}

func getDnsPort() int {
	portStr := os.Getenv("PORT")
	if portStr == "" {
		log.Printf("WARNING: PORT environment variable not set... defaulting to 8053")
		portStr = "8053"
	}

	port, err := strconv.Atoi(portStr)
	if err != nil {
		log.Fatal("PORT must be an integer")
	}
	return port
}

func getWebPort() int {
	portStr := os.Getenv("WEB_PORT")
	if portStr == "" {
		log.Printf("WARNING: WEB_PORT environment variable not set... defaulting to 8080")
		portStr = "8080"
	}

	port, err := strconv.Atoi(portStr)
	if err != nil {
		log.Fatal("WEB_PORT must be an integer")
	}

	return port
}
