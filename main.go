package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	version         = "0.1.0"
	etherscanAPI    = "https://api.etherscan.io/api"
	basescanAPI     = "https://api.basescan.org/api"
	beaconchainAPI  = "https://beaconcha.in"
)

// Config holds the monitor configuration
type Config struct {
	Address         string   `json:"address"`
	EtherscanKey    string   `json:"etherscan_key"`
	BasescanKey     string   `json:"basescan_key"`
	CheckInterval   int      `json:"check_interval_minutes"`
	AlertThreshold  float64  `json:"alert_threshold_eth"`
	WebhookURL      string   `json:"webhook_url,omitempty"`
	MonitoredTokens []Token  `json:"monitored_tokens"`
}

// Token represents an ERC-20 token to monitor
type Token struct {
	Symbol   string `json:"symbol"`
	Address  string `json:"address"`
	Decimals int    `json:"decimals"`
}

// Transaction represents an on-chain transaction
type Transaction struct {
	Hash      string `json:"hash"`
	From      string `json:"from"`
	To        string `json:"to"`
	Value     string `json:"value"`
	Gas       string `json:"gas"`
	GasPrice  string `json:"gasPrice"`
	TimeStamp string `json:"timeStamp"`
	IsError   string `json:"isError"`
	Network   string `json:"network"`
}

// Balance represents wallet balance at a point in time
type Balance struct {
	Timestamp time.Time `json:"timestamp"`
	Network   string    `json:"network"`
	Balance   float64   `json:"balance"`
	USDValue  float64   `json:"usd_value,omitempty"`
}

// Alert represents a security alert
type Alert struct {
	Timestamp   time.Time `json:"timestamp"`
	Type        string    `json:"type"`
	Severity    string    `json:"severity"`
	Message     string    `json:"message"`
	TxHash      string    `json:"tx_hash,omitempty"`
	Network     string    `json:"network"`
}

// Monitor manages wallet monitoring
type Monitor struct {
	Config      Config
	LastChecked time.Time
	Alerts      []Alert
	Balances    []Balance
}

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cmd := os.Args[1]

	switch cmd {
	case "init":
		initConfig()
	case "monitor":
		startMonitoring()
	case "balance":
		showBalance()
	case "history":
		showHistory()
	case "alert":
		showAlerts()
	case "version":
		fmt.Printf("agent-wallet-monitor v%s\n", version)
	default:
		printUsage()
	}
}

func printUsage() {
	fmt.Println("🔐 Agent Wallet Monitor")
	fmt.Println("========================")
	fmt.Println("")
	fmt.Println("Usage:")
	fmt.Println("  monitor init       - Create config file")
	fmt.Println("  monitor balance    - Show current balances")
	fmt.Println("  monitor history    - Show recent transactions")
	fmt.Println("  monitor alert      - Show security alerts")
	fmt.Println("  monitor            - Start continuous monitoring")
	fmt.Println("")
	fmt.Println("Config: ~/.config/agent-wallet-monitor/config.json")
}

func initConfig() {
	configDir := os.Getenv("HOME") + "/.config/agent-wallet-monitor"
	os.MkdirAll(configDir, 0755)

	config := Config{
		Address:        "0x120e011fB8a12bfcB61e5c1d751C26A5D33Aae91",
		CheckInterval:  5,
		AlertThreshold: 0.1,
		MonitoredTokens: []Token{
			{Symbol: "USDC", Address: "0xA0b86a33E6441e0A421e56C5f8489fDd0e12283C", Decimals: 6},
			{Symbol: "DAI", Address: "0x4F96Fe3b7A6Cf9725f59d353F723c1bDb64CA6Aa", Decimals: 18},
		},
	}

	data, _ := json.MarshalIndent(config, "", "  ")
	configPath := configDir + "/config.json"
	os.WriteFile(configPath, data, 0600)

	fmt.Printf("✅ Config created at %s\n", configPath)
	fmt.Println("⚠️  Add your Etherscan/Basescan API keys to the config")
}

func loadConfig() Config {
	configPath := os.Getenv("HOME") + "/.config/agent-wallet-monitor/config.json"
	data, err := os.ReadFile(configPath)
	if err != nil {
		fmt.Println("❌ Config not found. Run 'monitor init' first.")
		os.Exit(1)
	}

	var config Config
	json.Unmarshal(data, &config)
	return config
}

func startMonitoring() {
	config := loadConfig()
	monitor := &Monitor{Config: config}

	fmt.Printf("🔐 Starting wallet monitor for %s\n", config.Address)
	fmt.Printf("⏱️  Check interval: %d minutes\n", config.CheckInterval)
	fmt.Printf("🚨 Alert threshold: %.3f ETH\n\n", config.AlertThreshold)

	// Initial check
	monitor.checkAll()

	// Schedule checks
	ticker := time.NewTicker(time.Duration(config.CheckInterval) * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		monitor.checkAll()
	}
}

func (m *Monitor) checkAll() {
	fmt.Printf("\n[%s] Checking wallet...\n", time.Now().Format("15:04:05"))

	// Check Ethereum mainnet
	m.checkNetwork("ethereum", etherscanAPI, m.Config.EtherscanKey)

	// Check Base
	m.checkNetwork("base", basescanAPI, m.Config.BasescanKey)

	m.LastChecked = time.Now()
}

func (m *Monitor) checkNetwork(network, apiURL, apiKey string) {
	// Get balance
	balance := m.fetchBalance(network, apiURL, apiKey)
	if balance > 0 {
		m.Balances = append(m.Balances, Balance{
			Timestamp: time.Now(),
			Network:   network,
			Balance:   balance,
		})
		fmt.Printf("  %s: %.6f ETH\n", network, balance)
	}

	// Get recent transactions
	m.fetchTransactions(network, apiURL, apiKey)
}

func (m *Monitor) fetchBalance(network, apiURL, apiKey string) float64 {
	url := fmt.Sprintf("%s?module=account&action=balance&address=%s&tag=latest&apikey=%s",
		apiURL, m.Config.Address, apiKey)

	resp, err := http.Get(url)
	if err != nil {
		return 0
	}
	defer resp.Body.Close()

	var result struct {
		Status  string `json:"status"`
		Message string `json:"message"`
		Result  string `json:"result"`
	}

	body, _ := io.ReadAll(resp.Body)
	json.Unmarshal(body, &result)

	if result.Status != "1" {
		return 0
	}

	wei, _ := strconv.ParseFloat(result.Result, 64)
	return wei / 1e18
}

func (m *Monitor) fetchTransactions(network, apiURL, apiKey string) {
	url := fmt.Sprintf("%s?module=account&action=txlist&address=%s&startblock=0&endblock=99999999&sort=desc&apikey=%s",
		apiURL, m.Config.Address, apiKey)

	resp, err := http.Get(url)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	var result struct {
		Status  string        `json:"status"`
		Message string        `json:"message"`
		Result  []Transaction `json:"result"`
	}

	body, _ := io.ReadAll(resp.Body)
	json.Unmarshal(body, &result)

	if result.Status != "1" || len(result.Result) == 0 {
		return
	}

	// Check only most recent transactions
	cutoff := time.Now().Add(-time.Duration(m.Config.CheckInterval*2) * time.Minute)

	for _, tx := range result.Result[:min(5, len(result.Result))] {
		txTime, _ := strconv.ParseInt(tx.TimeStamp, 10, 64)
		tx.Network = network

		if time.Unix(txTime, 0).After(cutoff) {
			m.analyzeTransaction(tx)
		}
	}
}

func (m *Monitor) analyzeTransaction(tx Transaction) {
	// Parse value
	wei, _ := strconv.ParseFloat(tx.Value, 64)
	eth := wei / 1e18

	// Alert on large outgoing transactions
	if strings.EqualFold(tx.From, m.Config.Address) && eth > m.Config.AlertThreshold {
		alert := Alert{
			Timestamp: time.Now(),
			Type:      "large_outgoing",
			Severity:  "high",
			Message:   fmt.Sprintf("Outgoing transaction: %.6f ETH to %s", eth, tx.To),
			TxHash:    tx.Hash,
			Network:   tx.Network,
		}
		m.Alerts = append(m.Alerts, alert)
		fmt.Printf("  🚨 ALERT: %s\n", alert.Message)

		if m.Config.WebhookURL != "" {
			m.sendWebhook(alert)
		}
	}

	// Alert on failed transactions
	if tx.IsError == "1" {
		alert := Alert{
			Timestamp: time.Now(),
			Type:      "failed_tx",
			Severity:  "medium",
			Message:   fmt.Sprintf("Failed transaction: %s", tx.Hash[:20]),
			TxHash:    tx.Hash,
			Network:   tx.Network,
		}
		m.Alerts = append(m.Alerts, alert)
		fmt.Printf("  ⚠️  WARNING: %s\n", alert.Message)
	}

	// Alert on contract interactions (potential approvals)
	if tx.Value == "0" && !strings.EqualFold(tx.To, "") {
		alert := Alert{
			Timestamp: time.Now(),
			Type:      "contract_interaction",
			Severity:  "low",
			Message:   fmt.Sprintf("Contract interaction with %s", tx.To[:20]),
			TxHash:    tx.Hash,
			Network:   tx.Network,
		}
		m.Alerts = append(m.Alerts, alert)
		fmt.Printf("  ℹ️  INFO: %s\n", alert.Message)
	}
}

func (m *Monitor) sendWebhook(alert Alert) {
	data, _ := json.Marshal(alert)
	http.Post(m.Config.WebhookURL, "application/json", strings.NewReader(string(data)))
}

func showBalance() {
	config := loadConfig()
	monitor := &Monitor{Config: config}

	fmt.Printf("💰 Wallet: %s\n\n", config.Address)

	// Mainnet
	if balance := monitor.fetchBalance("ethereum", etherscanAPI, config.EtherscanKey); balance > 0 {
		fmt.Printf("Ethereum: %.6f ETH (%.2f USD @ $2,900)\n", balance, balance*2900)
	}

	// Base
	if balance := monitor.fetchBalance("base", basescanAPI, config.BasescanKey); balance > 0 {
		fmt.Printf("Base:     %.6f ETH (%.2f USD @ $2,900)\n", balance, balance*2900)
	}

	fmt.Println("\n⚠️  For accurate USD values, add price feed API")
}

func showHistory() {
	config := loadConfig()
	monitor := &Monitor{Config: config}

	fmt.Printf("📜 Recent Transactions for %s\n\n", config.Address)

	// Get Ethereum transactions
	monitor.fetchAndDisplayTransactions("ethereum", etherscanAPI, config.EtherscanKey)

	// Get Base transactions
	monitor.fetchAndDisplayTransactions("base", basescanAPI, config.BasescanKey)
}

func (m *Monitor) fetchAndDisplayTransactions(network, apiURL, apiKey string) {
	url := fmt.Sprintf("%s?module=account&action=txlist&address=%s&startblock=0&endblock=99999999&sort=desc&page=1&offset=5&apikey=%s",
		apiURL, m.Config.Address, apiKey)

	resp, err := http.Get(url)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	var result struct {
		Status  string        `json:"status"`
		Message string        `json:"message"`
		Result  []Transaction `json:"result"`
	}

	body, _ := io.ReadAll(resp.Body)
	json.Unmarshal(body, &result)

	if result.Status != "1" || len(result.Result) == 0 {
		return
	}

	fmt.Printf("\n%s:\n", network)
	for _, tx := range result.Result {
		wei, _ := strconv.ParseFloat(tx.Value, 64)
		eth := wei / 1e18
		txTime, _ := strconv.ParseInt(tx.TimeStamp, 10, 64)
		timeStr := time.Unix(txTime, 0).Format("2006-01-02 15:04")

		direction := "→"
		if strings.EqualFold(tx.To, m.Config.Address) {
			direction = "←"
		}

		status := "✓"
		if tx.IsError == "1" {
			status = "✗"
		}

		fmt.Printf("  %s %s %.6f ETH %s %s...\n", status, timeStr, eth, direction, tx.To[:16])
	}
}

func showAlerts() {
	config := loadConfig()
	monitor := &Monitor{Config: config}

	fmt.Printf("🚨 Security Alerts for %s\n\n", config.Address)

	// Recent alerts would be loaded from storage in a full implementation
	fmt.Println("No alerts in current session.")
	fmt.Println("Run 'monitor' to start continuous monitoring.")
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
