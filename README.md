# Financial Tracking App

![Dashboard and portfolio with a TRY / USD toggle](docs/media/dashboard.gif)

[![Watch the demo video (about a minute, no sound)](docs/media/poster.png)](docs/media/demo.mp4)

Want to see every page? [Turkish walkthrough](docs/media/tour-tr.mp4) (about two and a half minutes, no sound).

Try it with sample data, no API keys: `docker compose up --build` ([quick start](#quick-start-demo)).

## Table of Contents

- 📖 [Introduction](#introduction)
- ✨ [Features](#features)
- 🤖 [AI: Add a Transaction From a Sentence](#ai-add-a-transaction-from-a-sentence)
- 🧭 [How It Works](#how-it-works)
- 🛠️ [Technologies Used](#technologies-used)
  - 🎨 [Frontend](#frontend)
  - ⚙️ [Backend](#backend)
  - 🔌 [Integrations](#integrations)
- 🚀 [Installation Instructions](#installation-instructions)
- 📂 [Complete Folder Structure](#complete-folder-structure)
- 👥 [Contributors](#contributors)
- 📄 [License](#license)

---

### Introduction

---

Financial Tracking App is a personal finance "control room". It brings everything you own and owe into one calm screen: cash accounts, income and expenses, credit cards, debts and an investment portfolio.

The app answers one simple question every day: **"What is my net worth right now, and how is it changing?"**

Every record is date-stamped, so your history is never overwritten. Investment prices and exchange rates are fetched automatically, and all totals are calculated in Turkish Lira (TRY) with an optional US Dollar (USD) view.

---

### Features

---

- **Dashboard:** Net worth, income, expenses and cash flow for any date range, with upcoming credit card payments.
- **Transactions:** Income, expense and transfer records, recurring rules (rent, salary, subscriptions) and a calendar view.
- **Assets in one place:**
  - Cash accounts in TRY or USD
  - Investments: stocks, funds, ETFs, private pension (BES), foreign currency and gold
  - Credit card statements and general debts (loans, personal debts)
- **Automatic pricing:** Turkish stocks and funds, US stocks/ETFs, currencies and gold are priced daily; values can also be refreshed instantly.
- **Passive income:** Dividend tracking per investment, with automatic US dividend import and optional posting to a cash account.
- **Reports:** Monthly overview, spending by category, net worth history and portfolio history.
- **Financial goals:** Savings or net worth targets with progress tracking.
- **Notifications:** In-app alerts for due dates and price alerts, plus a daily Telegram summary.
- **AI portfolio commentary:** A monthly portfolio review generated with your own Claude or Gemini API key.
- **Comfort features:** TRY / USD display toggle, Turkish / English interface, dark mode, installable as a mobile app (PWA).

---

### AI: Add a Transaction From a Sentence

---

Type a sentence in Turkish, such as `dün migros 450 tl kartla` ("yesterday, Migros, 450 TL, by card"), and the transaction form opens already filled in. Nothing is saved until you confirm, and fields the model is not sure about are highlighted instead of guessed. It uses your own Claude or Gemini API key; accuracy on a small test set is in [docs/evals/quick-add.md](docs/evals/quick-add.md).

<img src="docs/media/quick-add.gif" alt="A Turkish sentence filling the transaction form on a phone screen" width="300">

---

### How It Works

---

The idea is simple: you record what you have, the app keeps it up to date and turns it into a single net worth figure.

```mermaid
flowchart LR
    A["💵 Cash accounts"] --> N(("🏦 Net Worth"))
    B["📈 Investments"] --> N
    C["💳 Credit cards"] -->|subtracted| N
    D["🧾 Debts"] -->|subtracted| N
    N --> R["📊 Reports & history"]
    N --> G["🎯 Goals"]
```

A typical investment flow looks like this:

```mermaid
sequenceDiagram
    actor U as You
    participant App as Financial Tracking App
    participant P as Price sources

    U->>App: Add investment (e.g. VOO, US market)
    U->>App: Record a buy (quantity, price)
    App->>App: Move the amount out of the cash account
    App->>P: Fetch latest price
    P-->>App: Price in USD
    App->>App: Convert to TRY with the USD/TRY rate
    App-->>U: Updated portfolio value and net worth
```

Behind the scenes, the system has three parts: the web app you use, an API that stores your data, and a background worker that keeps prices and rates fresh.

```mermaid
flowchart TB
    User(["👤 User (browser / phone)"]) --> Web["🖥️ Web App<br/>Next.js"]
    Web --> API["⚙️ API<br/>Go"]
    API --> DB[("🗄️ PostgreSQL")]
    Worker["⏰ Background Worker<br/>daily & periodic jobs"] --> DB
    Worker --> Ext["🌐 Price & rate providers"]
    API --> Ext
    API --> Notify["📨 Telegram / AI providers"]
```

> 💡 _The background worker runs on a schedule: exchange rates every 10 minutes, market prices every evening, recurring transactions and due-date reminders every morning, and a net worth snapshot at the start of each month._

---

### Technologies Used

---

#### Frontend

- Next.js (App Router) & React
- TypeScript
- Tailwind CSS & Radix UI components
- Recharts for charts

#### Backend

- Go with the chi router
- PostgreSQL (hosted on Supabase)
- golang-migrate for database migrations
- Swagger for API documentation

#### Integrations

- **CollectAPI:** Turkish stocks, currencies and gold prices
- **Fonoloji:** Turkish investment fund (TEFAS) prices
- **Finnhub:** US stock/ETF prices and dividends
- **TCMB:** USD/TRY exchange rate
- **Telegram Bot API:** daily summaries and price alerts
- **Claude / Gemini:** optional AI portfolio commentary (user's own key)

---

### Installation Instructions

---

#### Quick start (demo)

The only requirement is Docker. No API keys, no accounts.

```cmd
git clone https://github.com/cemlevent54/financial-tracking-app.git
cd financial-tracking-app
docker compose up --build
```

Open `http://localhost:8000` and click **"Demo hesabıyla dene"** (Try the demo account). The demo user (`demo@example.com` / `demo12345`) comes with about six months of sample transactions, cards, a loan and a portfolio.

- All names, amounts and prices are **sample data**, not market data. In demo mode the app never calls a price provider.
- Starting it again keeps your changes. To rebuild the sample data: `docker compose run --rm seed --reset`. To remove everything: `docker compose down -v`.
- Optional: set `DEMO_CLAUDE_API_KEY` or `DEMO_GEMINI_API_KEY` before the first start to try the AI commentary and the sentence input.
- Ports 8080 (API) and 8000 (web) must be free; both are only reachable from your own machine.

#### Full setup

**0. Requirements**

- Go 1.26+
- Node.js 20+ and npm
- A PostgreSQL database (Supabase works out of the box)

**1. Clone the repository**

```git
git clone https://github.com/cemlevent54/financial-tracking-app.git
cd financial-tracking-app
```

**2. Configure the backend**

```cmd
cd backend
cp .env.example .env
```

Fill in `.env`. Each variable is explained with a comment in `.env.example`. At minimum you need the database URLs and a JWT secret; the price provider keys are optional but required for automatic pricing.

**3. Create the database tables**

```cmd
make migrate-up
```

**4. Start the API and the background worker**

```cmd
go run ./cmd/api
go run ./cmd/worker
```

The API runs on `http://localhost:8080` and its documentation is available at `http://localhost:8080/docs`.

**5. Start the frontend**

```cmd
cd frontend
cp .env.example .env.local
npm install
npm run dev
```

Open `http://localhost:8000`, create an account and start adding your accounts and investments.

> 💡 _For investments to be priced automatically, their investment type needs a pricing class ("Fiyatlama": Hisse, Fon, Döviz or Altın) and the investment needs a symbol code. Types set to "Elle" are valued by hand. You can manage investment types under Settings › Categories._

---

### Complete Folder Structure

---

```
financial-tracking-app/
├── backend/
│   ├── cmd/
│   │   ├── api/              # HTTP API entry point
│   │   ├── worker/           # Scheduled background jobs
│   │   ├── migrate/          # Database migration runner
│   │   ├── seed/             # Demo user and sample data
│   │   └── errcodes/         # Exports error codes to the frontend
│   ├── internal/
│   │   ├── modules/          # Features: accounts, transactions, investments, ...
│   │   ├── jobs/             # Price, rate, reminder and snapshot jobs
│   │   ├── http/             # Router, middleware, responses
│   │   └── apperr/           # Error code catalog (TR / EN)
│   ├── infrastructure/
│   │   ├── db/migrations/    # SQL migrations
│   │   └── externalapi/      # Price and rate provider clients
│   └── docs/                 # Swagger files
├── frontend/
│   ├── app/                  # Pages: dashboard, transactions, assets, reports, settings
│   ├── components/           # UI components
│   └── lib/                  # API client, i18n, helpers
├── e2e/                      # Playwright smoke tests and demo recording
├── docker-compose.yml        # Local demo, no API keys needed
└── docs/
    └── SPEC.md               # Detailed design, current state and open items (Turkish)
```

---

### Contributors

---

### 📌 Cem Levent Avcı

- 📧 [cemlevent54@gmail.com](mailto:cemlevent54@gmail.com)

Feel free to reach out for questions, collaboration or feedback.

---

### License

---

Released under the [MIT License](LICENSE).
