package services

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"

	"vpscontrol/internal/models"
)

func GetFirewallRules() ([]models.FirewallRule, error) {
	cmd := exec.Command("iptables", "-L", "-n", "--line-numbers")
	output, err := cmd.CombinedOutput()
	if err != nil {
		errStr := string(output)
		if strings.Contains(errStr, "Permission denied") || strings.Contains(errStr, "Operation not permitted") {
			return nil, fmt.Errorf("se necesitan permisos de root para iptables. Ejecuta: sudo iptables -L")
		}
		return nil, fmt.Errorf("iptables error: %s", strings.TrimSpace(errStr))
	}

	var rules []models.FirewallRule
	lines := strings.Split(string(output), "\n")
	id := 1

	for _, line := range lines {
		if strings.HasPrefix(line, "Chain") || strings.HasPrefix(line, "num") || line == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) >= 4 {
			action := fields[0]
			protocol := fields[1]
			source := fields[3]
			port := ""
			comment := ""

			if len(fields) >= 6 {
				port = fields[5]
			}
			if idx := strings.Index(line, "/* "); idx > 0 {
				endIdx := strings.Index(line[idx+3:], " */")
				if endIdx > 0 {
					comment = line[idx+3 : idx+3+endIdx]
				}
			}

			rules = append(rules, models.FirewallRule{
				ID:       id,
				Protocol: protocol,
				Action:   action,
				Port:     port,
				Source:   source,
				Comment:  comment,
			})
			id++
		}
	}

	return rules, nil
}

func AddFirewallRule(rule, protocol, port, source, comment string) error {
	args := []string{"-A", "INPUT"}

	if protocol != "" {
		args = append(args, "-p", protocol)
	}
	if port != "" {
		args = append(args, "--dport", port)
	}
	if source != "" {
		args = append(args, "-s", source)
	}
	if comment != "" {
		args = append(args, "-m", "comment", "--comment", comment)
	}

	args = append(args, "-j", strings.ToUpper(rule))

	cmd := exec.Command("iptables", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("error adding rule: %v - %s", err, string(output))
	}
	return nil
}

func DeleteFirewallRule(id int) error {
	cmd := exec.Command("iptables", "-D", "INPUT", strconv.Itoa(id))
	return cmd.Run()
}

func EnableFirewall() error {
	cmd := exec.Command("iptables", "-P", "INPUT", "DROP")
	if err := cmd.Run(); err != nil {
		return err
	}

	cmd = exec.Command("iptables", "-P", "FORWARD", "DROP")
	if err := cmd.Run(); err != nil {
		return err
	}

	cmd = exec.Command("iptables", "-A", "INPUT", "-i", "lo", "-j", "ACCEPT")
	if err := cmd.Run(); err != nil {
		return err
	}

	cmd = exec.Command("iptables", "-A", "INPUT", "-m", "state", "--state", "ESTABLISHED,RELATED", "-j", "ACCEPT")
	return cmd.Run()
}

func DisableFirewall() error {
	cmd := exec.Command("iptables", "-P", "INPUT", "ACCEPT")
	if err := cmd.Run(); err != nil {
		return err
	}

	cmd = exec.Command("iptables", "-P", "FORWARD", "ACCEPT")
	return cmd.Run()
}

func IsFirewallEnabled() bool {
	cmd := exec.Command("iptables", "-L", "INPUT", "-n")
	output, err := cmd.Output()
	if err != nil {
		return false
	}

	return strings.Contains(string(output), "DROP") || strings.Contains(string(output), "REJECT")
}
