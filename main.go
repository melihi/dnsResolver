package main

import (
	"flag"
	"fmt"
	"net"
	"strings"
	"time"
)

const IPV4Type = 0x01
const IPV6Type = 0x1C

func main() {

	domainName := flag.String("domain", "tesla.com", "your domain name")
	queryType := flag.String("type", "ipv4", "DNS query type")
	dnsProvider := flag.String("provider", "1.1.1.1", "DNS provider")

	flag.Parse()
	dnsQueryType := findQueryType(*queryType)
	encodedDomain := parseDomain(*domainName)

	fmt.Printf("DnsResolver v1.0\nDomain: %s\nQuery Type: %s\n", *domainName, *queryType)
	buf := query(encodedDomain, *dnsProvider, dnsQueryType)
	fmt.Printf("Result: %s\n", buf)
}

func query(encodedDomain []byte, dnsProvider string, dnsQueryType byte) net.IP {
	defer timeTrack(time.Now())
	timeout, _ := time.ParseDuration("12s")
	conn, err := net.DialTimeout("udp", fmt.Sprintf("%s:53", dnsProvider), timeout)
	if err != nil {
		panic("DNS server connection failed")
	}
	defer conn.Close()

	conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	conn.SetWriteDeadline(time.Now().Add(10 * time.Second))

	header := []byte{
		// 1. Header (Tam 12 byte)
		0x12, 0x34, // ID
		0x01, 0x00, // Flags (Standard query + Recursion)
		0x00, 0x01, // QDCOUNT (1 soru)
		0x00, 0x00, // ANCOUNT
		0x00, 0x00, // NSCOUNT
		0x00, 0x00, // ARCOUNT (Burası eksikti, 12 byte tamamlandı)

	}

	footer := []byte{
		0x00, dnsQueryType, // QTYPE (A/AAAA record)
		0x00, 0x01, // QCLASS (IN)
	}
	data := append(header, encodedDomain...)
	data = append(data, footer...)

	conn.Write(data)

	buf := make([]byte, 2048)
	n, err := conn.Read(buf)
	if err != nil {
		panic("Response read failed")
	}
	if dnsQueryType == IPV4Type {
		return net.IP(buf[n-4 : n])

	}
	return net.IP(buf[n-16 : n])

}

func parseDomain(domain string) []byte {

	var buf []byte

	parts := strings.Split(domain, ".")
	if parts == nil {
		panic("Domain name not valid")
	}

	for _, part := range parts {
		buf = append(buf, byte(len(part)))
		buf = append(buf, []byte(part)...)
	}
	buf = append(buf, 0x00)
	return buf
}

func findQueryType(query string) byte {
	if strings.EqualFold("ipv6", query) {
		return IPV6Type
	}
	return IPV4Type
}

func timeTrack(start time.Time) {
	elapsed := time.Since(start)
	fmt.Printf("Query time: %s\n", elapsed)
}
