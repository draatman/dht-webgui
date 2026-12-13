#!/bin/sh
set -eu

MESSAGE=${1:-}
if [ -z "$MESSAGE" ]; then
	echo "Usage: $0 \"alert message\"" >&2
	exit 2
fi

sent=false
if [ -n "${DISCORD_WEBHOOK_URL:-}" ]; then
	curl -fsS -F "content=$MESSAGE" \
		"$DISCORD_WEBHOOK_URL" >/dev/null
	sent=true
fi

if [ -n "${TELEGRAM_BOT_TOKEN:-}" ] && [ -n "${TELEGRAM_CHAT_ID:-}" ]; then
	curl -fsS -G "https://api.telegram.org/bot${TELEGRAM_BOT_TOKEN}/sendMessage" \
		--data-urlencode "chat_id=${TELEGRAM_CHAT_ID}" \
		--data-urlencode "text=${MESSAGE}" >/dev/null
	sent=true
elif [ -n "${TELEGRAM_BOT_TOKEN:-}" ] || [ -n "${TELEGRAM_CHAT_ID:-}" ]; then
	echo "Both TELEGRAM_BOT_TOKEN and TELEGRAM_CHAT_ID are required." >&2
	exit 1
fi

if [ -n "${SMTP_TO:-}" ] && [ -n "${SMTP_FROM:-}" ]; then
	if ! command -v sendmail >/dev/null 2>&1; then
		echo "sendmail is not installed." >&2
		exit 1
	fi
	printf 'From: %s\nTo: %s\nSubject: bitmagnet alert\n\n%s\n' \
		"$SMTP_FROM" "$SMTP_TO" "$MESSAGE" | sendmail -t
	sent=true
elif [ -n "${SMTP_TO:-}" ] || [ -n "${SMTP_FROM:-}" ]; then
	echo "Both SMTP_TO and SMTP_FROM are required." >&2
	exit 1
fi

if [ "$sent" = false ]; then
	echo "No alert destination is configured." >&2
	exit 1
fi
