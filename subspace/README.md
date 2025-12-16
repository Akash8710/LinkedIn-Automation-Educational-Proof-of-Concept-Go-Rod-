LinkedIn Automation – Educational Proof of Concept (Go + Rod)

⚠️ Important Disclaimer
This project is created strictly for educational and technical evaluation purposes only.
It does NOT automate LinkedIn in production, does NOT bypass security systems, and does NOT send real connection requests or messages.

Automating LinkedIn violates LinkedIn’s Terms of Service.
This repository demonstrates automation engineering concepts, anti-bot awareness, and clean Go architecture in a safe, controlled manner.

Demo Video : https://drive.google.com/file/d/15TDvXfGI7kDvuUALd_G0rBIcF_V6L3Cr/view?usp=drive_link

📌 Project Overview

This project is a technical proof-of-concept demonstrating how browser automation tools can be designed to simulate human-like behavior, manage sessions, enforce rate limits, and detect security challenges — without abusing real platforms.

It is designed to showcase:

Advanced Go (Golang) skills

Rod browser automation

Anti-bot detection awareness

Modular, maintainable architecture

Ethical automation practices

🎯 Assignment Objectives Covered

✔ Human-like browser interaction
✔ Login typing simulation
✔ CAPTCHA / 2FA detection
✔ Read-only profile search
✔ Duplicate detection
✔ Rate limiting & counters
✔ Persistence (state tracking)
✔ Browser fingerprint masking
✔ Simulated messaging (logged only)

🧱 Project Structure
linkedin-automation/
├── cmd/
│   └── main.go                 # Application entry point
├── internal/
│   ├── auth/                   # Login & security detection
│   │   ├── login.go
│   │   └── detect.go
│   ├── browser/                # Browser setup & fingerprint masking
│   │   └── browser.go
│   ├── config/                 # Environment & config loading
│   │   └── config.go
│   ├── stealth/                # Human-like behavior simulation
│   │   ├── mouse.go
│   │   ├── typing.go
│   │   ├── scrolling.go
│   │   └── timing.go
│   ├── search/                 # Read-only people search
│   │   └── people_search.go
│   ├── connect/                # Connection logic (simulated)
│   │   └── connect.go
│   ├── messaging/              # Message templates & tracking
│   │   └── messaging.go
│   ├── storage/                # Persistence & counters
│   │   └── sqlite.go
│   └── logger/                 # Structured logging
│       └── logger.go
├── configs/
│   └── config.yaml
├── .env.example
├── go.mod
├── go.sum
└── README.md

🔐 Authentication System (Educational Mode)

Credentials are loaded from environment variables

Login fields are filled using human-like typing

System detects:

CAPTCHA

2FA / OTP

Account challenges

If a challenge is detected:

Automation stops safely

No bypass attempts are made

Session cookies are persisted for reuse

✔ No real login automation beyond typing simulation

🔍 Search & Targeting (Read-Only)

Search profiles by:

Job title (e.g., Software Developer)

Company

Location

Keywords

Handles pagination

Extracts profile URLs

Deduplicates profiles using persistent storage

Does not perform aggressive crawling

🤝 Connection & Messaging (Simulated)

Navigates to profile pages

Detects “Connect” button

Uses polite message templates

Dynamic placeholders supported (name, role, etc.)

Messages are:

Logged

Tracked

NOT actually sent

🕵️ Anti-Bot & Stealth Techniques
Mandatory Techniques (Implemented)

Human-like mouse movement

Bézier curves

Variable speed

Micro-corrections

Randomized timing

Typing delays

Think time

Action spacing

Browser fingerprint masking

Randomized User-Agent

Viewport variation

navigator.webdriver mitigation

Additional Techniques

Random scrolling behavior

Typing rhythm variation

Hover & idle mouse movement

Rate limiting & throttling

Activity scheduling

Session persistence

📊 Rate Limiting & Persistence

Daily/hourly counters

Duplicate profile prevention

Cool-down enforcement

SQLite-based persistence

Prevents over-automation behavior

🚨 Safety & Ethics

✅ No CAPTCHA bypass
✅ No security exploitation
✅ No real mass messaging
✅ No data scraping abuse

This project demonstrates how automation systems should be designed responsibly, not how to misuse platforms.

▶️ How to Run
1. Clone Repository
git clone https://github.com/yourusername/linkedin-automation.git
cd linkedin-automation

2. Setup Environment Variables
cp .env.example .env


Add dummy credentials (for testing UI flow only).

3. Run
go run cmd/main.go

🧠 Learning Outcomes

Advanced browser automation in Go

Anti-bot detection awareness

Clean modular architecture

Ethical automation principles

Real-world automation design patterns

📜 License

This project is licensed for educational and demonstration use only.
Not intended for commercial or production deployment.

🏁 Final Note

This repository is a technical demonstration, not a LinkedIn bot.

“Good automation engineers know how systems work — great ones know when to stop.”

