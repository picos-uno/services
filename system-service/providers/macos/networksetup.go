package macos

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

type Network struct {
	SSID       string `json:"ssid"`
	BSSID      string `json:"bssid,omitempty"`
	Channel    int    `json:"channel,omitempty"`
	Signal     int    `json:"signal,omitempty"`
	Security   string `json:"security,omitempty"`
	Frequency  int    `json:"frequency,omitempty"`
	Connected  bool   `json:"connected,omitempty"`
}

type ConnectionInfo struct {
	SSID         string            `json:"ssid,omitempty"`
	BSSID        string            `json:"bssid,omitempty"`
	IPAddress    string            `json:"ip_address,omitempty"`
	SubnetMask   string            `json:"subnet_mask,omitempty"`
	Router       string            `json:"router,omitempty"`
	DNS          []string          `json:"dns,omitempty"`
	Signal       int               `json:"signal,omitempty"`
	Channel      int               `json:"channel,omitempty"`
	Security     string            `json:"security,omitempty"`
	Connected    bool              `json:"connected"`
	ExtraInfo    map[string]string `json:"extra_info,omitempty"`
}

type Capabilities struct {
	CanScan       bool   `json:"can_scan"`
	CanConnect    bool   `json:"can_connect"`
	CanDisconnect bool   `json:"can_disconnect"`
	Platform      string `json:"platform"`
	Provider      string `json:"provider"`
}

type NetworkSetupProvider struct {
	wifiInterface string
}

func NewNetworkSetupProvider() (*NetworkSetupProvider, error) {
	provider := &NetworkSetupProvider{}
	
	iface, err := provider.detectWiFiInterface()
	if err != nil {
		return nil, fmt.Errorf("failed to detect WiFi interface: %w", err)
	}
	
	provider.wifiInterface = iface
	return provider, nil
}

func (p *NetworkSetupProvider) detectWiFiInterface() (string, error) {
	cmd := exec.Command("networksetup", "-listallhardwareports")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to list hardware ports: %w", err)
	}

	lines := strings.Split(string(output), "\n")
	for i, line := range lines {
		if strings.Contains(line, "Wi-Fi") || strings.Contains(line, "AirPort") {
			if i+1 < len(lines) {
				deviceLine := lines[i+1]
				if strings.Contains(deviceLine, "Device:") {
					parts := strings.Split(deviceLine, ":")
					if len(parts) >= 2 {
						return strings.TrimSpace(parts[1]), nil
					}
				}
			}
		}
	}
	
	return "en0", nil
}

func (p *NetworkSetupProvider) Scan(ctx context.Context) ([]Network, error) {
	cmd := exec.CommandContext(ctx, "sudo", "airport", "-s")
	output, err := cmd.Output()
	
	if err != nil {
		cmd = exec.CommandContext(ctx, "/System/Library/PrivateFrameworks/Apple80211.framework/Versions/Current/Resources/airport", "-s")
		output, err = cmd.Output()
		if err != nil {
			return nil, fmt.Errorf("failed to scan networks: %w", err)
		}
	}

	return p.parseAirportScan(string(output))
}

func (p *NetworkSetupProvider) parseAirportScan(output string) ([]Network, error) {
	var networks []Network
	lines := strings.Split(output, "\n")
	
	for _, line := range lines[1:] {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "WARNING") {
			continue
		}
		
		fields := strings.Fields(line)
		if len(fields) < 7 {
			continue
		}
		
		signal, _ := strconv.Atoi(fields[2])
		channel, _ := strconv.Atoi(fields[3])
		
		network := Network{
			SSID:     fields[0],
			BSSID:    fields[1],
			Signal:   signal,
			Channel:  channel,
			Security: strings.Join(fields[6:], " "),
		}
		
		networks = append(networks, network)
	}
	
	return networks, nil
}

func (p *NetworkSetupProvider) GetCurrentConnection(ctx context.Context) (*ConnectionInfo, error) {
	info := &ConnectionInfo{
		Connected: false,
		ExtraInfo: make(map[string]string),
	}
	
	// Use system_profiler for more reliable current network detection
	cmd := exec.CommandContext(ctx, "system_profiler", "SPAirPortDataType")
	output, err := cmd.Output()
	if err != nil {
		return info, nil
	}
	
	lines := strings.Split(string(output), "\n")
	var currentNetworkFound bool
	
	for _, line := range lines {
		line = strings.TrimSpace(line)
		
		// Look for "Current Network Information:"
		if strings.Contains(line, "Current Network Information:") {
			currentNetworkFound = true
			continue
		}
		
		if currentNetworkFound {
			// Parse various network information
			if strings.Contains(line, ":") {
				parts := strings.Split(line, ":")
				if len(parts) >= 2 {
					key := strings.TrimSpace(parts[0])
					value := strings.TrimSpace(parts[1])
					
					// Check for SSID (network name)
					if !strings.Contains(key, "PHY Mode") && !strings.Contains(key, "Channel") && 
					   !strings.Contains(key, "Country Code") && !strings.Contains(key, "Network Type") &&
					   !strings.Contains(key, "Security") && !strings.Contains(key, "Signal") &&
					   !strings.Contains(key, "Transmit Rate") && !strings.Contains(key, "MCS Index") &&
					   key != "" && value == "" && info.SSID == "" {
						// This looks like a network name line
						info.SSID = key
						info.Connected = true
					} else if strings.Contains(key, "Signal / Noise") {
						// Parse signal strength: "-68 dBm / -98 dBm"
						if strings.Contains(value, "dBm") {
							signalParts := strings.Split(value, "/")
							if len(signalParts) >= 1 {
								signalStr := strings.TrimSpace(signalParts[0])
								signalStr = strings.Replace(signalStr, "dBm", "", -1)
								signalStr = strings.TrimSpace(signalStr)
								if signal, err := strconv.Atoi(signalStr); err == nil {
									info.Signal = signal
								}
							}
						}
					} else if strings.Contains(key, "Channel") {
						// Parse channel: "36 (5GHz, 40MHz)"
						channelParts := strings.Split(value, "(")
						if len(channelParts) >= 1 {
							channelStr := strings.TrimSpace(channelParts[0])
							if channel, err := strconv.Atoi(channelStr); err == nil {
								info.Channel = channel
							}
						}
					} else if strings.Contains(key, "Security") {
						info.Security = value
					}
				}
			}
			
			// Stop parsing when we hit the next section
			if strings.Contains(line, "Other Local Wi-Fi Networks:") {
				break
			}
		}
	}
	
	if !info.Connected {
		// Fallback to networksetup method
		cmd = exec.CommandContext(ctx, "networksetup", "-getairportnetwork", p.wifiInterface)
		output, err = cmd.Output()
		if err != nil {
			return info, nil
		}
		
		outputStr := strings.TrimSpace(string(output))
		if strings.Contains(outputStr, "Current Wi-Fi Network:") {
			parts := strings.Split(outputStr, ":")
			if len(parts) >= 2 {
				info.SSID = strings.TrimSpace(parts[1])
				info.Connected = true
			}
		} else if !strings.Contains(outputStr, "not associated") {
			info.SSID = strings.TrimSpace(outputStr)
			if info.SSID != "" {
				info.Connected = true
			}
		}
	}
	
	if !info.Connected {
		return info, nil
	}
	
	cmd = exec.CommandContext(ctx, "networksetup", "-getinfo", "Wi-Fi")
	output, err = cmd.Output()
	if err == nil {
		lines := strings.Split(string(output), "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if strings.Contains(line, "IP address:") {
				parts := strings.Split(line, ":")
				if len(parts) >= 2 {
					info.IPAddress = strings.TrimSpace(parts[1])
				}
			} else if strings.Contains(line, "Subnet mask:") {
				parts := strings.Split(line, ":")
				if len(parts) >= 2 {
					info.SubnetMask = strings.TrimSpace(parts[1])
				}
			} else if strings.Contains(line, "Router:") {
				parts := strings.Split(line, ":")
				if len(parts) >= 2 {
					info.Router = strings.TrimSpace(parts[1])
				}
			}
		}
	}
	
	cmd = exec.CommandContext(ctx, "networksetup", "-getdnsservers", "Wi-Fi")
	output, err = cmd.Output()
	if err == nil {
		outputStr := strings.TrimSpace(string(output))
		if !strings.Contains(outputStr, "There aren't any") {
			dnsServers := strings.Split(outputStr, "\n")
			for _, dns := range dnsServers {
				dns = strings.TrimSpace(dns)
				if dns != "" {
					info.DNS = append(info.DNS, dns)
				}
			}
		}
	}
	
	cmd = exec.CommandContext(ctx, "/System/Library/PrivateFrameworks/Apple80211.framework/Versions/Current/Resources/airport", "-I")
	output, err = cmd.Output()
	if err == nil {
		lines := strings.Split(string(output), "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if strings.Contains(line, "BSSID:") {
				parts := strings.Split(line, ":")
				if len(parts) >= 7 {
					info.BSSID = strings.TrimSpace(strings.Join(parts[1:], ":"))
				}
			} else if strings.Contains(line, "channel:") {
				parts := strings.Split(line, ":")
				if len(parts) >= 2 {
					channel, _ := strconv.Atoi(strings.TrimSpace(parts[1]))
					info.Channel = channel
				}
			} else if strings.Contains(line, "agrCtlRSSI:") {
				parts := strings.Split(line, ":")
				if len(parts) >= 2 {
					signal, _ := strconv.Atoi(strings.TrimSpace(parts[1]))
					info.Signal = signal
				}
			}
		}
	}
	
	return info, nil
}

func (p *NetworkSetupProvider) Connect(ctx context.Context, ssid, password string) error {
	cmd := exec.CommandContext(ctx, "networksetup", "-setairportnetwork", p.wifiInterface, ssid, password)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to connect to %s: %w - %s", ssid, err, string(output))
	}
	return nil
}

func (p *NetworkSetupProvider) Disconnect(ctx context.Context) error {
	cmd := exec.CommandContext(ctx, "sudo", "airport", "-z")
	output, err := cmd.CombinedOutput()
	if err != nil {
		cmd = exec.CommandContext(ctx, "/System/Library/PrivateFrameworks/Apple80211.framework/Versions/Current/Resources/airport", "-z")
		output, err = cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("failed to disconnect: %w - %s", err, string(output))
		}
	}
	return nil
}

func (p *NetworkSetupProvider) GetCapabilities() Capabilities {
	return Capabilities{
		CanScan:       true,
		CanConnect:    true,
		CanDisconnect: true,
		Platform:      "darwin",
		Provider:      "networksetup",
	}
}