# Senvor with Go

Export SENVOR_API_KEY in the server environment. Use a fresh test key (sv_test_…) from your project. Never commit a real key.

Entry point is main.go.

This uses Go's standard library (`net/http`), so there is nothing to install.

go run main.go

Check Deliveries for the test message. No email should arrive in the recipient inbox. For HTTP samples, reuse an idempotency key only for identical retries.

Before production, authenticate callers, validate input, choose a verified sender, and derive the recipient from trusted account data.

https://www.usesenvor.com/docs/send-with-go/
