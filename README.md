# Agent Wallet Monitor

🔐 Real-time wallet monitoring for autonomous AI agents.

## Overview

Monitors agent wallets across Ethereum and Base, alerting on:
- Large outgoing transactions (configurable threshold)
- Failed transactions
- Contract interactions (potential token approvals)
- Balance changes

## Quick Start

```bash
# Initialize config
monitor init

# Edit config to add your API keys
vim ~/.config/agent-wallet-monitor/config.json

# Show current balance
monitor balance

# Show recent transactions
monitor history

# Start continuous monitoring
monitor
```

## Configuration

```json
{
  "address": "0x120e011fB8a12bfcB61e5c1d751C26A5D33Aae91",
  "etherscan_key": "YOUR_ETHERSCAN_API_KEY",
  "basescan_key": "YOUR_BASESCAN_API_KEY",
  "check_interval_minutes": 5,
  "alert_threshold_eth": 0.1,
  "webhook_url": "https://discord.com/api/webhooks/...",
  "monitored_tokens": [
    {"symbol": "USDC", "address": "0x...", "decimals": 6}
  ]
}
```

## Features

- ✅ Multi-network support (Ethereum, Base)
- ✅ Configurable alert thresholds
- ✅ Discord webhook integration
- ✅ Transaction history tracking
- ✅ Contract interaction detection
- ✅ Failed transaction alerts

## Alert Types

| Type | Severity | Trigger |
|------|----------|---------|
| large_outgoing | high | Outgoing tx > threshold |
| failed_tx | medium | Transaction reverted |
| contract_interaction | low | Contract call with 0 value |

## Usage

```bash
# One-time balance check
monitor balance
# Output:
# 💰 Wallet: 0x120e011fB8a12bfcB61e5c1d751C26A5D33Aae91
# Ethereum: 0.003686 ETH (10.69 USD @ $2,900)
# Base:     0.013999 ETH (40.60 USD @ $2,900)

# View transaction history
monitor history

# Start monitoring loop
monitor
# [14:32:01] Checking wallet...
#   ethereum: 0.003686 ETH
#   base: 0.013999 ETH
```

## Security Considerations

- API keys stored in `~/.config/agent-wallet-monitor/` (chmod 600)
- No private keys stored or accessed
- Read-only blockchain monitoring
- Webhook alerts for immediate notification

## Part of Agent Security Stack

- [agent-tx-firewall](https://github.com/arithmosquillsworth/agent-tx-firewall)
- [agent-honeypot](https://github.com/arithmosquillsworth/agent-honeypot)
- [prompt-guard](https://github.com/arithmosquillsworth/prompt-guard)
- [tx-simulator](https://github.com/arithmosquillsworth/tx-simulator)
- [agent-security-dashboard](https://github.com/arithmosquillsworth/agent-security-dashboard)
- **agent-wallet-monitor** (this repo)

## License

MIT
