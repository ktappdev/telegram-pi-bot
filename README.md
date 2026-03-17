# telegram-pi-bot

A Go Telegram bot that forwards **all messages** to the `pi` CLI with verbose output.

## Setup

1. **Get a Telegram Bot Token:**
   - Message [@BotFather](https://t.me/BotFather) on Telegram
   - Send `/newbot` and follow the prompts
   - Copy the bot token

2. **Copy the example config:**
   ```bash
   cp config.yaml.example config.yaml
   ```

3. **Edit `config.yaml`:**
   ```yaml
   telegram:
     bot_token: "1234567890:AAB..."
   pii:
     path: "/opt/homebrew/bin/pi"
     args: ["-np", "-ne", "-p", "--thinking", "medium", "--model", "QwenCodingPlan/qwen3.5-plus", "--verbose"]
   ```

4. **Start the bot:**
   ```bash
   go run ./cmd/server
   ```

## Usage

Send ANY message to your bot on Telegram - it executes `pi` and replies with the output.

## Shell Alias

```bash
alias openthing="pi -np -ne -p --thinking medium --model QwenCodingPlan/qwen3.5-plus --verbose"
```

## Notes

- No slash command - every message is processed
- Verbose output with `--verbose` flag
- Runs locally with polling (no public URL needed)

