package main

import (
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"net"
	"os"
	"strings"
)

type CIDRInfo struct {
	CIDR        string `json:"cidr"`
	Network     string `json:"network"`
	Broadcast   string `json:"broadcast"`
	FirstHost   string `json:"first_host"`
	LastHost    string `json:"last_host"`
	TotalHosts  uint64 `json:"total_hosts"`
	UsableHosts uint64 `json:"usable_hosts"`
	PrefixLen   int    `json:"prefix_length"`
	SubnetMask  string `json:"subnet_mask"`
	Wildcard    string `json:"wildcard_mask"`
	IsIPv4      bool   `json:"is_ipv4"`
}

func ipToUint32(ip net.IP) uint32 {
	ip = ip.To4()
	return binary.BigEndian.Uint32(ip)
}

func uint32ToIP(n uint32) net.IP {
	ip := make(net.IP, 4)
	binary.BigEndian.PutUint32(ip, n)
	return ip
}

func analyzeCIDR(cidr string) (*CIDRInfo, error) {
	ip, ipNet, err := net.ParseCIDR(cidr)
	if err != nil {
		return nil, fmt.Errorf("invalid CIDR: %v", err)
	}

	ones, bits := ipNet.Mask.Size()
	var totalHosts uint64
	if bits == 32 {
		totalHosts = uint64(math.Pow(2, float64(32-ones)))
	} else {
		totalHosts = 0 // IPv6 — too large for uint64
	}

	isIPv4 := bits == 32
	info := &CIDRInfo{
		CIDR:       cidr,
		PrefixLen:   ones,
		SubnetMask:  net.IP(ipNet.Mask).String(),
		IsIPv4:      isIPv4,
	}

	if isIPv4 {
		networkAddr := ipToUint32(ipNet.IP)
		mask := ipToUint32(net.IP(ipNet.Mask))
		broadcast := networkAddr | ^mask

		info.Network = net.IP(ipNet.IP).String()
		info.Broadcast = uint32ToIP(broadcast).String()
		info.TotalHosts = totalHosts

		if ones < 31 {
			info.FirstHost = uint32ToIP(networkAddr + 1).String()
			info.LastHost = uint32ToIP(broadcast - 1).String()
			info.UsableHosts = totalHosts - 2
		} else if ones == 31 {
			info.FirstHost = uint32ToIP(networkAddr).String()
			info.LastHost = uint32ToIP(broadcast).String()
			info.UsableHosts = 2
		} else {
			info.FirstHost = ip.String()
			info.LastHost = ip.String()
			info.UsableHosts = 1
		}

		wildcard := make(net.IP, 4)
		binary.BigEndian.PutUint32(wildcard, ^mask)
		info.Wildcard = wildcard.String()
	}

	return info, nil
}

func printInfo(info *CIDRInfo) {
	fmt.Printf("\n\033[1m📡 CIDR Calculator: %s\033[0m\n\n", info.CIDR)
	fmt.Printf("  Network:      %s/%d\n", info.Network, info.PrefixLen)
	fmt.Printf("  Broadcast:    %s\n", info.Broadcast)
	fmt.Printf("  First Host:   %s\n", info.FirstHost)
	fmt.Printf("  Last Host:    %s\n", info.LastHost)
	fmt.Printf("  Total Hosts:  %d\n", info.TotalHosts)
	fmt.Printf("  Usable Hosts: %d\n", info.UsableHosts)
	fmt.Printf("  Subnet Mask:  %s\n", info.SubnetMask)
	fmt.Printf("  Wildcard:     %s\n", info.Wildcard)
	fmt.Printf("  Prefix:       /%d\n\n", info.PrefixLen)
}

func splitCIDR(cidr string, newPrefix int) ([]string, error) {
	ip, ipNet, err := net.ParseCIDR(cidr)
	if err != nil { return nil, err }
	ones, bits := ipNet.Mask.Size()
	if bits != 32 { return nil, fmt.Errorf("IPv6 split not supported") }
	if newPrefix <= ones { return nil, fmt.Errorf("new prefix must be > %d", ones) }

	numSubnets := int(math.Pow(2, float64(newPrefix-ones)))
	subnetSize := uint64(math.Pow(2, float64(32-newPrefix)))

	var subnets []string
	baseIP := ipToUint32(ipNet.IP)
	for i := 0; i < numSubnets; i++ {
		startIP := uint32ToIP(baseIP + uint32(i)*uint32(subnetSize))
		subnets = append(subnets, fmt.Sprintf("%s/%d", startIP.String(), newPrefix))
	}
	return subnets, nil
}

func listHosts(cidr string, limit int) error {
	_, ipNet, err := net.ParseCIDR(cidr)
	if err != nil { return err }
	ones, bits := ipNet.Mask.Size()
	if bits != 32 { return fmt.Errorf("IPv6 listing not supported") }

	total := int(math.Pow(2, float64(32-ones)))
	if limit > 0 && total > limit {
		total = limit
		fmt.Printf("(showing first %d of %d hosts)\n\n", limit, int(math.Pow(2, float64(32-ones))))
	}

	baseIP := ipToUint32(ipNet.IP)
	for i := 0; i < total; i++ {
		fmt.Println(uint32ToIP(baseIP + uint32(i)).String())
	}
	return nil
}

func main() {
	jsonOut := flag.Bool("json", false, "JSON output")
	splitPrefix := flag.Int("split", 0, "Split CIDR into subnets with this prefix length")
	listFlag := flag.Bool("list", false, "List all IPs in range")
	limitFlag := flag.Int("limit", 256, "Max IPs to list")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "cidr-calc — CIDR subnet calculator\n\nUsage: cidr-calc [flags] <CIDR>\n\nFlags:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n  cidr-calc 192.168.1.0/24\n  cidr-calc --split 26 10.0.0.0/24\n  cidr-calc --list 172.16.0.0/28\n")
	}
	flag.Parse()

	if flag.NArg() < 1 {
		flag.Usage()
		os.Exit(1)
	}
	cidr := flag.Arg(0)

	if *splitPrefix > 0 {
		subnets, err := splitCIDR(cidr, *splitPrefix)
		if err != nil { fmt.Fprintf(os.Stderr, "Error: %v\n", err); os.Exit(1) }
		if *jsonOut {
			data, _ := json.Marshal(subnets)
			fmt.Println(string(data))
		} else {
			fmt.Printf("\n\033[1m🔀 Split %s → /%d\033[0m\n\n", cidr, *splitPrefix)
			for _, s := range subnets { fmt.Printf("  %s\n", s) }
			fmt.Printf("\n%d subnets\n\n", len(subnets))
		}
		return
	}

	if *listFlag {
		if err := listHosts(cidr, *limitFlag); err != nil { fmt.Fprintf(os.Stderr, "Error: %v\n", err); os.Exit(1) }
		return
	}

	info, err := analyzeCIDR(cidr)
	if err != nil { fmt.Fprintf(os.Stderr, "Error: %v\n", err); os.Exit(1) }

	if *jsonOut {
		data, _ := json.MarshalIndent(info, "", "  ")
		fmt.Println(string(data))
	} else {
		printInfo(info)
	}
}
