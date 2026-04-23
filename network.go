package main

import (
	"net"
	"regexp"
)

// InterfaceIPs 网卡名 -> IPv4 地址列表
type InterfaceIPs map[string][]string

func getIPs(cfg *Config) (InterfaceIPs, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}

	// 编译排除规则
	excludes := make([]*regexp.Regexp, 0, len(cfg.ExcludePatterns))
	for _, p := range cfg.ExcludePatterns {
		re, err := regexp.Compile(p)
		if err != nil {
			continue
		}
		excludes = append(excludes, re)
	}

	result := make(InterfaceIPs)

	for _, iface := range ifaces {
		// 跳过未启用的网卡
		if iface.Flags&net.FlagUp == 0 {
			continue
		}

		// 如果配置了明确的网卡白名单，只监控这些
		if len(cfg.Interfaces) > 0 {
			found := false
			for _, name := range cfg.Interfaces {
				if name == iface.Name {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		} else {
			// 自动模式：排除回环和匹配排除规则的虚拟网卡
			if iface.Flags&net.FlagLoopback != 0 {
				continue
			}
			skip := false
			for _, re := range excludes {
				if re.MatchString(iface.Name) {
					skip = true
					break
				}
			}
			if skip {
				continue
			}
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		var ips []string
		for _, addr := range addrs {
			if ipnet, ok := addr.(*net.IPNet); ok {
				if ipv4 := ipnet.IP.To4(); ipv4 != nil {
					ips = append(ips, ipv4.String())
				}
			}
		}
		if len(ips) > 0 {
			result[iface.Name] = ips
		}
	}

	return result, nil
}
