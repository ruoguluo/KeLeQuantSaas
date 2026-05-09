# QuantSaaS Consolidated Design Specification

**Date:** 2026-05-09
**Status:** Approved
**Scope:** Full system architecture, strategy engine, GA evolution, frontend, and deployment

---

## 1. System Identity

A quantitative trading SaaS for BTC spot accumulation on **Binance**. The system manages long-term BTC accumulation (macro engine) and short-term position rebalancing (micro engine) through a Sigmoid dynamic balance mechanism with GA-evolved parameters.

Target: **Binance spot BTCUSDT**

---

## 2. Three-Tier Architecture

### 2.1 Physical Deployment

| Tier | Binary | Role | Responsibility | Prohibitions |
|------|--------|------|----------------|-------------|
| **SaaS** (cloud) | Single Go binary, `app_role: saas` | Decision brain | Execute `Step()`, manage instances, dispatch trade commands via WebSocket | No GA evolution, no API key storage |
| **Lab** (local) | Same Go binary, `app_role: lab` | Evolution engine | Run GA evolution and backtesting against its own Postgres | No trade command dispatch, no instance management |
| **Agent** (local) | Separate minimal binary `cmd/agent` | Trade executor | Receive commands, call Binance API, report results | No strategy code, no database access, no decision-making |
| **Dev** | Same Go binary, `app_role: dev` | Development | All capabilities enabled | No restrictions |

### 2.2 Single Binary, Role Gating

SaaS and Lab use the same compiled binary. Features are gated at the HTTP route layer by `app_role` config. Lab deploys contain all SaaS code (WebSocket hub, cron scheduler, etc.) but those routes return 403 when `app_role != saas && app_role != dev`.

Agent is a separate `cmd/agent/main.go` binary containing zero strategy code.

### 2.3 Lab Database Isolation

Lab connects to its **own Postgres instance**, not the SaaS production database. This prevents GA workloads from degrading production trading performance.

**Data sync between Lab and SaaS:**

| Direction | Data | Mechanism | Timing |
|-----------|------|-----------|--------|
| SaaS -> Lab | K-line history | REST API bulk export or DB dump | Before evolution epoch starts |
| SaaS -> Lab | Current champion gene record | REST API | Before evolution epoch starts |
| SaaS -> Lab | Strategy template metadata | REST API | Before evolution epoch starts |
| Lab -> SaaS | Challenger gene records (with scores) | REST API | After evolution epoch completes |
| Lab -> SaaS | Evolution task status/results | REST API | During and after evolution |

### 2.4 Agent Zero-Autonomy Policy

The Agent has no decision-making capability. If SaaS goes down, positions are frozen until SaaS recovers. This risk is accepted because:
- Macro engine (DeadBTC) is long-only hold -- no stop-loss needed
- Micro engine Sigmoid naturally limits position size
- ColdSealed BTC is untouchable by design
- SaaS deployment should have proper redundancy (health checks, auto-restart, monitoring)

---

## 3. Data Architecture

### 3.1 Single Postgres Per Tier

Each tier (SaaS, Lab) has its own Postgres instance. No database sharding. Redis is used only as cache (champion gene, sessions), never for signal transmission.

### 3.2 Data Ownership

| Data | Source of Truth | Notes |
|------|----------------|-------|
| Strategy decision logic | `Step()` implementation (SaaS-side execution) | Backtest and live share the same `Step()` |
| Champion params / templates | SaaS DB | Evolution produces, instances consume |
| Users & subscriptions | SaaS DB | |
| Running instance state | SaaS DB | Maintained by Agent DeltaReport |
| Exchange API credentials | Agent local config file (`config.agent.yaml`) | Never enters SaaS |
| Trade records & portfolio snapshots | SaaS DB | Agent reports, SaaS persists |
| GA tasks & gene records | SaaS DB (synced from Lab) | Lab produces, SaaS stores |
| K-line history | SaaS DB (synced to Lab) | Sync service maintains |

### 3.3 GORM Models (Code-First, AutoMigrate)

All database schema is defined as Go structs. No SQL migration files.

- **User** -- user account, subscription plan
- **StrategyTemplate** -- strategy metadata (ID, Name, Version, IsSpot, Manifest JSON)
- **StrategyInstance** -- instance binding (template + user + state: RUNNING/STOPPED/ERROR)
- **PortfolioState** -- account snapshot (USDTBalance, DeadBTC, FloatBTC, ColdSealedBTC, TotalEquity, LastProcessedBarTime)
- **RuntimeState** -- strategy runtime state (JSON blob, persisted after each `Step()`)
- **SpotLot** -- position lot (LotType: DEAD_STACK/FLOATING/COLD_SEALED, Amount, CostPrice, CreatedAt, IsColdSealed)
- **TradeRecord** -- filled trade (ClientOrderID, Action, Engine, Symbol, FilledQty, FilledPrice, Fee)
- **SpotExecution** -- execution tracking (pending -> filled/failed state machine)
- **AuditLog** -- audit trail (EventType + Payload JSON)
- **GeneRecord** -- gene library (StrategyID, Role: challenger/champion/retired, ParamPack JSON, ScoreTotal, MaxDrawdown)
- **EvolutionTask** -- evolution job (Status, Progress, Config JSON)
- **KLine** -- historical K-line (Symbol, Interval, OpenTime, OHLCV; unique index on Symbol+Interval+OpenTime)

---

## 4. K-Line Data Pipeline

### 4.1 Resolution

**1-hour bars** for Binance BTCUSDT. This provides ~70K rows for full BTC history, balancing granularity with storage efficiency.

### 4.2 Sync Service

A dedicated background goroutine within the SaaS binary:

1. **On startup:** Check the latest KLine in DB. If empty, backfill all available history from Binance public API (`GET /api/v3/klines`). If partially filled, backfill the gap.
2. **Continuous:** Every minute, check if a new completed 1h bar is available. If so, fetch and insert it.
3. **Idempotent:** Uses the unique index (Symbol+Interval+OpenTime) to prevent duplicates.

Binance rate limits: 1200 requests/minute for public API. Historical backfill uses batch requests (max 1000 bars per request), so full BTC history (~70K bars) requires ~70 requests.

### 4.3 Cron Tick Bar Resolution

The cron scheduler runs every minute, but each instance tick only triggers `Step()` when a new completed 1h bar exists with `OpenTime > PortfolioState.LastProcessedBarTime`. This prevents duplicate processing of the same bar.

---

## 5. Strategy Engine

### 5.1 Core Contract

`Step()` is a **pure function**: `Step(StrategyInput) -> StrategyOutput`

Iron rules:
- No network requests, database reads, file I/O, or `time.Now()` inside `Step()`
- No `if isBacktest` branches
- Strategy package imports no network/database packages
- Only consumes `[]float64` (closes) and `[]int64` (timestamps), not `quant.Bar`

### 5.2 Asset Three-State Model

| State | Name | Behavior |
|-------|------|----------|
| **DeadBTC** | Long-term holding | Macro engine buys into this. Only released to Floating via explicit rules. |
| **FloatBTC** | Active trading position | Micro engine buys/sells this via Sigmoid rebalancing. |
| **ColdSealedBTC** | Permanently locked | Never released under any condition. |

Key formulas:
```
TotalEquity = (DeadBTC + FloatBTC + ColdSealedBTC) * Price + USDTBalance
SpendableUSDT = USDTBalance - TotalEquity * micro_reserve_pct
CurrentMicroWeight = FloatBTC * Price / TotalEquity
```

### 5.3 Market State: Multi-Factor Regime Scoring

Three orthogonal factors, each scored [-1, +1]:

| Factor | Metric | Bullish (+1) | Bearish (-1) |
|--------|--------|-------------|--------------|
| **Trend** | Price vs EMA(120d) and EMA(200d) | Price > both, EMA120 > EMA200 | Price < both, EMA120 < EMA200 |
| **Volatility** | StdDev(30d log returns) vs StdDev(90d log returns) | Vol30 < Vol90 (calming) | Vol30 > Vol90 (expanding) |
| **Momentum** | ROC(30d) | ROC > 0 | ROC < 0 |

Composite = equal-weighted average of three factors (each 1/3 weight). State mapping:

| Composite Range | State | TimeDilationMultiplier | BetaMultiplier | IsQuiet |
|----------------|-------|----------------------|----------------|---------|
| > +0.5 | **Bull** | 0.8 | 0.7 | false |
| -0.3 to +0.5 | **Neutral** | 1.0 | 1.0 | false |
| -0.3 to -0.7 | **Bear** | 1.5 | 1.5 | false |
| < -0.7 | **Panic** | 2.0 | 2.5 | false |
| Vol30/Vol90 < 0.5 AND abs(ROC) < 2% | **Quiet** | 1.0 | 1.0 | **true** |

Quiet overrides score-based state when volatility is extremely low, zeroing out micro dust orders.

Factor weights and threshold values are tunable constants (not GA-evolved).

### 5.4 Macro Engine: Momentum-Based DCA

Philosophy: **Buy more in bull markets** (ride momentum), conserve cash in bear.

**Base budget per tick:**
```
MonthlyBudget = MonthlyInject + (SpendableUSDT * monthly_deploy_pct)
PerTickBudget = MonthlyBudget / expected_ticks_per_month  (720 for 1h bars)
```

**Market state modulation:**

| State | Macro Buy Rate | Rationale |
|-------|---------------|-----------|
| Bull | 150% of base | Deploy into strength |
| Neutral | 100% | Standard pace |
| Bear | 60% of base | Conserve cash |
| Panic | 40% of base | Preserve dry powder |
| Quiet | 100% | Low vol doesn't change macro thesis |

**Trend deviation bonus:**
```
DeviationBonus = PerTickBudget * max(0, (Price - EMA200) / EMA200) * deviation_multiplier
```
Bonus buying when price is above EMA200 (confirming uptrend strength).

**Deadline floor:**
If `SpendableUSDT / TotalEquity > deadline_ratio`, force minimum deployment regardless of other signals. Prevents capital sitting idle indefinitely.

**Iron rule:** Macro engine only produces BUY intents. Never SELL. Orders < 10.1 USDT are discarded.

### 5.5 Micro Engine: Sigmoid Dynamic Balance

#### Signal: Three-Factor Composite

```
Signal = w_revert * X_revert + w_momentum * X_momentum + w_vol * X_vol
```

| Feature | Formula | Positive = Sell Pressure |
|---------|---------|--------------------------|
| X_revert | `(Price - EMA(ema_revert)) / max(StdDev(std_period), sigma_floor)` | Price above average |
| X_momentum | `(EMA(ema_short) - EMA(ema_long)) / EMA(ema_long)` | Strong uptrend |
| X_vol | `MAV_short / MAV_long - 1.0` | Expanding volatility |

#### Sigmoid Target Weight

```
EffectiveBeta = max(0.01, beta * BetaMultiplier)
InventoryBias = clamp(CurrentMicroWeight, 0, 1) - 0.5
Exponent = EffectiveBeta * Signal + gamma * InventoryBias
TargetWeight = 1 / (1 + exp(Exponent)), clamped to [0, 1]
```

Design philosophy: Signal is external force (market), InventoryBias is spring restoration force, Beta is spring stiffness, Gamma controls whether the spring is active.

#### Order Calculation

```
DeltaWeight = TargetWeight - CurrentMicroWeight
TheoreticalUSD = DeltaWeight * TotalEquity
```

#### Wedge Filter (Dust Prevention)

```
VolatilityRatio = clip(MAV_short(16) / MAV_long(112), 0.1, 3.0)
```

- `|TheoreticalUSD| >= 10.1`: Execute at full amount
- `|TheoreticalUSD| in (0, 10.1)` AND not Quiet AND (|DeltaWeight| >= threshold OR VolatilityRatio >= threshold): Force minimum order (10.1 USDT with correct sign)
- Otherwise: OrderUSD = 0

### 5.6 DeadBTC Release Rules

#### Soft Release (Normal)

Requirements (ALL must be true):
- Lot age >= `release_age_months` (SpawnPoint param, e.g., 6 months)
- Current price >= `lot.CostPrice * release_profit_multiplier` (chromosome param)
- Lot is not ColdSealed
- Release amount <= `release_max_pct` of total eligible DeadBTC per tick
- Release amount fills micro shortfall only (no over-release)

#### Hard Release (Emergency)

Triggered when micro engine produces SELL intent but FloatBTC is insufficient:
- Ignores age threshold
- Still requires ColdSealed exemption
- Releases exact shortfall amount only
- Must write AuditLog with `EventType: HARD_RELEASE`

#### Release is SaaS-side only

DeadBTC -> FloatBTC conversion only updates the SaaS accounting. No TradeCommand is sent to Agent. Must write AuditLog.

### 5.7 Step() Execution Order

1. Data window sufficiency check (insufficient -> return empty output)
2. Compute TotalEquity, SpendableUSDT, CurrentMicroWeight from closes + portfolio snapshot
3. Call `ComputeMarketState()` -> market state hyperparameters
4. Call macro engine -> macro order intent (BUY only)
5. Call micro engine (Sigmoid) -> micro order intent (BUY or SELL)
6. Call release rules -> DeadBTC release intent
7. Update RuntimeState (LastProcessedBar, any persisted strategy state)
8. Assemble and return StrategyOutput

---

## 6. Chromosome (GA-Evolved Parameters)

### 6.1 Evolved Fields

| Field | Type | Range | Default | Semantic |
|-------|------|-------|---------|----------|
| `w_revert` | float64 | [-3, 3] | 0.5 | Mean reversion signal weight |
| `w_momentum` | float64 | [-3, 3] | 0.3 | Momentum signal weight |
| `w_vol` | float64 | [-3, 3] | 0.2 | Volatility signal weight |
| `ema_revert` | int | [10, 100] | 21 | Mean reversion EMA period (bars) |
| `std_period` | int | [10, 100] | 21 | StdDev window for z-score (bars) |
| `ema_short` | int | [5, 50] | 12 | Momentum short EMA (bars) |
| `ema_long` | int | [20, 200] | 26 | Momentum long EMA (bars) |
| `sigma_floor` | float64 | [0.0001, 0.05] | 0.005 | Minimum StdDev floor |
| `beta` | float64 | [0.1, 10] | 2.0 | Sigmoid aggressiveness |
| `gamma` | float64 | [0, 5] | 0.5 | Inventory bias strength |
| `monthly_deploy_pct` | float64 | [0.02, 0.30] | 0.10 | Macro: monthly capital deployment fraction |
| `deviation_multiplier` | float64 | [0, 5] | 1.0 | Macro: trend-deviation bonus multiplier |
| `release_profit_multiplier` | float64 | [1.05, 2.0] | 1.3 | DeadBTC: required profit ratio for release |
| `release_max_pct` | float64 | [0.01, 0.30] | 0.10 | DeadBTC: max release fraction per tick |
| `micro_reserve_pct` | float64 | [0.05, 0.50] | 0.25 | Fraction of equity reserved from micro trading |

### 6.2 Structural Constraints

- `ema_short < ema_long` (enforced by `ClampChromosome`)

### 6.3 SpawnPoint (Epoch-Level, Not Evolved)

| Field | Type | Default | Semantic |
|-------|------|---------|----------|
| `initial_capital` | float64 | 1000.0 | Starting USDT |
| `monthly_inject` | float64 | 500.0 | Monthly DCA injection (USDT) |
| `deadline_ratio` | float64 | 0.40 | Idle cash ratio that triggers forced deployment |
| `fee_rate` | float64 | 0.001 | Trading fee (0.1%) |
| `global_stop_loss` | float64 | 0.88 | Max portfolio drawdown before halt |
| `release_age_months` | int | 6 | DeadBTC minimum holding period |

SpawnPoint is frozen at Epoch start, shared by the entire population, does not enter the genome fingerprint.

---

## 7. GA Evolution Engine

### 7.1 Core Parameters

| Parameter | Default | Description |
|-----------|---------|-------------|
| PopSize | 300 | Population size |
| MaxGenerations | 25 | Max generations per epoch |
| EliteCount | 8 | Top N preserved unchanged |
| TournamentSize | 3 | Tournament selection participants |
| MutationProbability | 0.15 | Per-dimension mutation chance |
| MutationScale | 1.0 | Gaussian noise multiplier |
| MutationProbabilityMax | 0.55 | Mutation probability ceiling |
| MutationScaleMax | 3.0 | Mutation scale ceiling |
| MutationRampFactor | 1.25 | Ramp multiplier per stagnant generation |
| EarlyStopPatience | 5 | Stagnant generations before ramp |
| EarlyStopMinDelta | 0.001 | Minimum improvement threshold |

### 7.2 EvolvableStrategy Interface (8 Verbs)

The engine interacts with strategies through an opaque interface. `Gene = any`. Engine never reads chromosome fields directly.

| Verb | Signature | Purpose |
|------|-----------|---------|
| StrategyID | `() string` | Strategy identifier |
| Sample | `(rng) Gene` | Random gene from legal space |
| Mutate | `(gene, prob, scale, rng) Gene` | Additive Gaussian mutation |
| Crossover | `(p1, p2, rng) Gene` | Uniform crossover (50% per dimension) |
| Fingerprint | `(gene) uint64` | FNV-1a hash at 1e-6 precision |
| Evaluate | `(ctx, gene, plan) (float64, []CrucibleResult)` | Multi-window fitness |
| DecodeElite | `(json) Gene` | Deserialize from DB |
| EncodeResult | `(gene, spawn) json` | Serialize for DB |

### 7.3 Multi-Window Crucible Fitness

| Window | Eval Period | Weight | Warmup |
|--------|------------|--------|--------|
| 6m | Latest 183 days | 0.10 | 1200 days before eval start |
| 2y | Latest 730 days | 0.20 | 1200 days before eval start |
| 5y | Latest 1825 days | 0.30 | 1200 days before eval start |
| full | All available data | 0.40 | N/A (starts from beginning) |

**Fitness formula per window:**
```
Alpha = ROI_strategy - ROI_GhostDCA
SliceScore = Alpha - 1.5 * max(0, MaxDD_strategy - MaxDD_GhostDCA)
If MaxDD_strategy >= 0.88: SliceScore = -99999 (fatal)
```

**Aggregate:** `ScoreTotal = 0.40*full + 0.30*5y + 0.20*2y + 0.10*6m`

**Cascading short-circuit:** Evaluate 6m -> 2y -> 5y -> full. Fatal in any window immediately returns -99999.

### 7.4 Ghost DCA Baseline

Passive benchmark: buy all initial capital on day 1, then buy with full monthly injection on each month boundary. ROI calculated via Modified Dietz method (strips out injection NAV jumps).

### 7.5 Gene Role State Machine

`challenger` (evolution output) -> `champion` (human-approved, drives live) -> `retired` (archived)

Promotion is a DB transaction: old champion -> retired, selected challenger -> champion. Redis champion cache invalidated immediately.

---

## 8. WebSocket Communication Protocol

### 8.1 Connection Lifecycle

1. Agent calls SaaS REST `/api/v1/auth/login` to get JWT
2. Agent opens WebSocket to SaaS `/ws/agent`
3. Agent sends `auth` message (with JWT)
4. SaaS validates, responds `auth_result`
5. Agent sends initial `delta_report` (balance snapshot, no client_order_id)
6. Normal message loop begins

### 8.2 Message Types

| Type | Direction | Trigger |
|------|-----------|---------|
| `auth` | Agent -> SaaS | Immediately after connection |
| `auth_result` | SaaS -> Agent | After auth validation |
| `heartbeat` | Agent -> SaaS | Every 30 seconds |
| `heartbeat_ack` | SaaS -> Agent | After heartbeat received |
| `command` | SaaS -> Agent | After `Step()` produces trade intent |
| `command_ack` | Agent -> SaaS | Immediately on command receipt (before execution) |
| `delta_report` | Agent -> SaaS | After trade execution; or reconnection balance snapshot |
| `report_ack` | SaaS -> Agent | After SaaS processes DeltaReport |

### 8.3 TradeCommand Fields

| Field | Values | Description |
|-------|--------|-------------|
| `client_order_id` | `inst{id}-{engine}-{ts}` | Unique ID for dedup and audit |
| `action` | `BUY` / `SELL` | Trade direction |
| `engine` | `MACRO` / `MICRO` | Which engine produced this |
| `symbol` | `BTCUSDT` | Trading pair |
| `amount_usdt` | string | For BUY: USDT amount to spend |
| `qty_asset` | string | For SELL: BTC quantity to sell |
| `lot_type` | `DEAD_STACK` / `FLOATING` | Position accounting category |

### 8.4 Reconnection

Exponential backoff: 1s initial, double each attempt, max 5 minutes. On reconnect, Agent sends initial DeltaReport (balance snapshot). SaaS self-heals on next tick.

Unauthenticated connections auto-close after 10 seconds.

---

## 9. REST API Routes

### Public (no JWT)

| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/v1/auth/register` | User registration |
| POST | `/api/v1/auth/login` | User login, returns JWT |

### Authenticated (JWT required)

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/v1/strategies` | List strategy templates |
| GET | `/api/v1/strategies/:id` | Template details |
| GET | `/api/v1/instances` | User's instances |
| POST | `/api/v1/instances` | Create instance |
| POST | `/api/v1/instances/:id/start` | Start instance |
| POST | `/api/v1/instances/:id/stop` | Stop instance |
| DELETE | `/api/v1/instances/:id` | Delete instance |
| GET | `/api/v1/instances/:id/lots` | Instance position details |
| GET | `/api/v1/instances/:id/trades` | Instance trade history |
| GET | `/api/v1/dashboard` | Account overview |
| GET | `/api/v1/agents/status` | Agent connection status |

### Lab-Only (JWT + lab/dev role)

| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/v1/evolution/tasks` | Create evolution task |
| GET | `/api/v1/evolution/tasks` | Task status + challenger list |
| POST | `/api/v1/evolution/tasks/:id/promote` | Promote challenger to champion |
| POST | `/api/v1/backtests` | Trigger backtest |
| GET | `/api/v1/backtests/:id` | Backtest results |
| GET | `/api/v1/genome/champion` | Current champion gene pack |
| GET | `/api/v1/genome/challengers` | Historical challengers |

### WebSocket

| Path | Description |
|------|-------------|
| `/ws/agent` | Agent long-lived connection |

---

## 10. Frontend

### 10.1 Tech Stack

- React 18 + TypeScript + Vite
- Tailwind CSS v4 (with `@theme` custom tokens)
- shadcn/ui (dark theme)
- motion/react (minimal use)
- Recharts (NAV curves, portfolio charts)
- Zustand (auth store, system status store)
- TanStack Query (server state, polling)
- React Router v6 (sidebar navigation)
- lucide-react (icons)
- Custom i18n (useI18n hook + zh.json + en.json)

### 10.2 Visual Theme: Restrained Dark Terminal

**Philosophy:** Data-first. Clean dark background with glassmorphism cards. No heavy animations. Terminal-like efficiency.

- Background: `#020617` (deep navy-black)
- Subtle static gradient accents (no floating particles, no animated orbs, no geometric decorations)
- Noise texture at very low opacity for depth
- Glassmorphism cards: `backdrop-blur`, `border border-white/[0.04]`, `bg-slate-900/20`

**Color palette:**

| Role | Color | Usage |
|------|-------|-------|
| Accent | `#2dd4bf` (teal) | Active nav, borders, progress bars |
| Warm | `#ff8c6b` (coral) | Brand icon, warnings |
| Info | `#0ea5e9` (sky blue) | Chart secondary lines |
| Success | `#34d399` (green) | Profit, healthy status |
| Danger | `#f87171` (red) | Loss, error status |
| Warning | `#fbbf24` (yellow) | Warning status |
| Text primary | `#e2e8f0` | Main text |
| Text secondary | `#94a3b8` | Labels |

**Typography:** Inter (UI), JetBrains Mono (all numbers, amounts, timestamps, code).

### 10.3 Navigation & Pages

Sidebar navigation (7 pages):

| Path | Page | Description |
|------|------|-------------|
| `/` | Dashboard | Instance cards + NAV curve + strategy journey |
| `/templates` | Strategy Templates | Available strategy template cards |
| `/instances` | Instance List | All instances with status, actions |
| `/evolution` | Evolution Lab | GA task control + gene library (tabs) |
| `/agents` | Agent Management | Connection status + setup guide |
| `/backtesting` | Backtesting | Trigger + results with charts |
| `/settings` | Settings | Account settings |

Feature-gated: Evolution and Backtesting routes only render when `app_role` supports them.

### 10.4 Data Updates

Polling via TanStack Query:
- Instance list: 60s interval
- Equity curves: 60s interval
- Evolution task progress: 5s interval (when active)
- System status: 30s interval

No frontend WebSocket connection.

### 10.5 i18n

Built from start with both `zh.json` and `en.json` language packs. All user-facing strings go through `t()` function. No hardcoded text.

### 10.6 UI Terminology Rules

Internal terms must be translated to user-friendly language:

| Internal | User-Facing (zh) | User-Facing (en) |
|----------|-----------------|------------------|
| DeadBTC | Long-term holding | Long-term Holdings |
| FloatBTC | Active position | Active Position |
| ColdSealed | Locked assets | Locked Assets |
| TotalEquity | Total assets | Total Assets |
| SpendableUSDT | Available funds | Available Funds |
| RUNNING | Running | Running |
| STOPPED | Paused | Paused |
| ERROR | Error | Error |
| challenger | Candidate params | Candidate |
| champion | Current optimal | Current Best |
| GA evolution | Parameter optimization | Optimization |

Greek letters must always include text explanation (e.g., "beta (aggressiveness)").

---

## 11. Immutable Technical Rules

1. **Compound interest prerequisite:** Any strategy mechanism must demonstrably support compound growth.
2. **Strategy isomorphism:** Backtest and live call the same `Step()`. No `if isBacktest` branches.
3. **Strategy purity:** No timers, network requests, DB reads, file I/O inside `Step()`.
4. **ACL OHLC stripping:** Spot strategy kernel code must not depend on `quant.Bar`. Degradation to `[]float64` happens in the ACL outer layer.
5. **API key physical isolation:** Binance credentials exist only in `config.agent.yaml`, never enter SaaS.
6. **GORM AutoMigrate as sole schema source:** No SQL migration files.
7. **Dimensionless computation:** Use log returns or ratios. No cross-asset absolute price comparison.
8. **Position three-state:** DeadStack / FloatStack / ColdSealed are semantically distinct. Never mixed.
9. **DeadBTC release is SaaS-side only:** No TradeCommand to Agent. Audit log required.
10. **Single database per tier, no sharding:** Redis for cache only.
11. **UI zero-math:** No raw Greek letters, state machine terms, or formula fragments in user-facing strings.

---

## 12. Deployment

### 12.1 Docker

- `saas.Dockerfile`: Multi-stage Go build, Alpine final image
- `docker-compose.yml`: postgres:15 + redis:7-alpine + saas (APP_ROLE via env var)
- Agent runs as native binary on user's machine (needs local config file)

### 12.2 .gitignore

Must include: `config.agent.yaml`, `*.env`, `*.exe`, `bin/`

---

## 13. Optional: AI Signal Layer (Phase 13)

Deferred. Not part of initial build. When implemented:
- LLM (Claude Haiku) scores market/news/sentiment into [-1, 1] per dimension
- AISignal = w1*S_market + w2*S_news + w3*S_sentiment, added to Sigmoid Exponent
- w1, w2, w3, AIBeta are chromosome params (GA-searched)
- 4-hour cache in Redis; failure degrades to [0, 0, 0] silently
- LLM call happens in cron outer layer, before `Step()` (preserving purity)
