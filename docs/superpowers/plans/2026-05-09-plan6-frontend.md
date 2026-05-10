# Plan 6: React Frontend (Phase 12) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build the complete React frontend with dark terminal theme, sidebar navigation, i18n, and all pages (auth, dashboard, instances, evolution, agents, backtesting, settings).

**Architecture:** React 18 + TypeScript SPA with Vite. Tailwind CSS v4 for styling. shadcn/ui for base components. Zustand for client state. TanStack Query for server state. React Router v6 for navigation.

**Tech Stack:** React 18, TypeScript, Vite, Tailwind CSS v4, shadcn/ui, motion/react, Recharts, Zustand, TanStack Query, React Router v6, lucide-react

**Spec reference:** `docs/superpowers/specs/2026-05-09-quantsaas-design.md` section 10

---

## File Structure

```
web-frontend/
├── index.html
├── package.json
├── vite.config.ts
├── tsconfig.json
├── tailwind.config.ts (or CSS @theme)
├── src/
│   ├── main.tsx
│   ├── App.tsx
│   ├── index.css                    # Global styles, @theme tokens, scrollbar
│   ├── app/
│   │   ├── AuthProvider.tsx         # JWT persistence + validation
│   │   └── router.tsx               # React Router config
│   ├── stores/
│   │   ├── authStore.ts             # Zustand auth store
│   │   └── systemStore.ts           # System status store
│   ├── shared/
│   │   ├── services/
│   │   │   ├── api.ts               # Base fetch wrapper with auth
│   │   │   ├── instances.ts         # Instance API calls
│   │   │   ├── dashboard.ts         # Dashboard API calls
│   │   │   ├── evolution.ts         # Evolution API calls
│   │   │   ├── auth.ts              # Auth API calls
│   │   │   └── system.ts            # System status API calls
│   │   ├── ui/
│   │   │   ├── Card.tsx             # Glassmorphism card
│   │   │   ├── StatusBadge.tsx      # Status pill component
│   │   │   └── Skeleton.tsx         # Loading skeletons
│   │   └── config/
│   │       ├── navigation.ts        # Nav items config
│   │       └── features.ts          # Feature flags
│   ├── i18n/
│   │   ├── index.ts                 # i18n provider + useI18n hook
│   │   ├── zh.json                  # Chinese translations
│   │   └── en.json                  # English translations
│   ├── layouts/
│   │   ├── AppShell.tsx             # Main layout (sidebar + topbar + content)
│   │   ├── Sidebar.tsx              # Left navigation
│   │   ├── Topbar.tsx               # Top status bar
│   │   └── AuthScaffold.tsx         # Auth page layout (centered card)
│   └── features/
│       ├── auth/
│       │   ├── LoginPage.tsx
│       │   └── RegisterPage.tsx
│       ├── dashboard/
│       │   └── DashboardPage.tsx
│       ├── strategies/
│       │   ├── TemplatesPage.tsx
│       │   ├── InstanceListPage.tsx
│       │   └── InstanceCreatePage.tsx
│       ├── evolution/
│       │   └── EvolutionPage.tsx
│       ├── agents/
│       │   └── AgentsPage.tsx
│       ├── backtesting/
│       │   └── BacktestingPage.tsx
│       └── settings/
│           └── SettingsPage.tsx
```

---

### Task 1: Project Scaffolding + Theme

**Files:** All foundational config and styling files.

- [ ] **Step 1: Create Vite React TypeScript project**

```bash
cd /Users/apple/Projects/KeLeQuantSaas
npm create vite@latest web-frontend -- --template react-ts
cd web-frontend
npm install
```

- [ ] **Step 2: Install all dependencies**

```bash
npm install @tanstack/react-query zustand react-router-dom recharts lucide-react motion
npm install -D tailwindcss @tailwindcss/vite
```

- [ ] **Step 3: Configure Tailwind CSS v4**

Update `vite.config.ts` to use `@tailwindcss/vite` plugin.

Create `src/index.css` with Tailwind import and custom theme:
```css
@import "tailwindcss";

@theme {
  --color-qs-bg: #0f1115;
  --color-qs-surface: rgba(255, 255, 255, 0.04);
  --color-qs-accent: #2dd4bf;
  --color-qs-danger: #f87171;
  --color-qs-warn: #fbbf24;
  --color-qs-safe: #34d399;
  --font-sans: 'Inter', sans-serif;
  --font-mono: 'JetBrains Mono', monospace;
}

body {
  background-color: #020617;
  color: #e2e8f0;
  font-family: var(--font-sans);
}

/* Custom scrollbar */
.custom-scrollbar::-webkit-scrollbar { width: 6px; }
.custom-scrollbar::-webkit-scrollbar-track { background: transparent; }
.custom-scrollbar::-webkit-scrollbar-thumb { background: #334155; border-radius: 3px; }
```

Add Google Fonts (Inter + JetBrains Mono) to `index.html`.

- [ ] **Step 4: Verify dev server starts**

```bash
cd web-frontend && npm run dev
```

- [ ] **Step 5: Commit**

```bash
git add . && git commit -m "feat(frontend): scaffold React + Vite + Tailwind v4 project with dark theme"
```

---

### Task 2: i18n + Stores + API Service Layer

**Files:** Core infrastructure that all pages depend on.

- [ ] **Step 1: Create i18n system**

`src/i18n/zh.json` and `src/i18n/en.json` with translations for:
- nav items, common labels (save, cancel, loading, error)
- auth (login, register, email, password)
- dashboard (total_assets, active_position, long_term_holding, available_funds)
- instance status (running, paused, error)
- evolution (candidate, current_best, parameter_optimization)

`src/i18n/index.ts`: React context + `useI18n()` hook returning `{ t, locale, setLocale }`.

- [ ] **Step 2: Create auth store**

`src/stores/authStore.ts` (Zustand):
- State: token, user (id, email, role, plan), loading
- Actions: login(token, user), logout(), initialize() -- restore from localStorage + validate via GET /api/v1/auth/me
- On logout: clear localStorage, redirect to /login

- [ ] **Step 3: Create system status store**

`src/stores/systemStore.ts`:
- State: agentConnected, apiConfigured, engineStatus
- Poll GET /api/v1/agents/status every 30s

- [ ] **Step 4: Create API service layer**

`src/shared/services/api.ts`:
- `apiFetch(path, options)` -- base wrapper that adds Authorization header from authStore, handles 401 (auto-logout)
- Throws `ApiRequestError` on non-2xx responses

`src/shared/services/auth.ts`: register, login, getMe
`src/shared/services/instances.ts`: listInstances, createInstance, startInstance, stopInstance, deleteInstance, getInstanceLots, getInstanceTrades
`src/shared/services/dashboard.ts`: getDashboard
`src/shared/services/evolution.ts`: createTask, listTasks, promoteChallenger, getChampion, getChallengers
`src/shared/services/system.ts`: getAgentStatus

- [ ] **Step 5: Commit**

```bash
git add . && git commit -m "feat(frontend): add i18n, auth store, system store, and API service layer"
```

---

### Task 3: Shared UI Components + Navigation Config

**Files:** Reusable components and config.

- [ ] **Step 1: Create Card component**

`src/shared/ui/Card.tsx`: Glassmorphism card with `border border-white/[0.04] bg-slate-900/20 backdrop-blur rounded-xl`. Accepts className and children.

- [ ] **Step 2: Create StatusBadge component**

`src/shared/ui/StatusBadge.tsx`: Maps status string to color + i18n label. Running=teal, Stopped=gray, Error=red. Pill shape with dot indicator.

- [ ] **Step 3: Create Skeleton components**

`src/shared/ui/Skeleton.tsx`: CardSkeleton, ChartSkeleton, TableSkeleton with animate-pulse.

- [ ] **Step 4: Create navigation config**

`src/shared/config/navigation.ts`: navItems array with to, labelKey, icon (lucide), placement, feature.
Items: Dashboard(/), Templates(/templates), Instances(/instances), Evolution(/evolution), Agents(/agents), Backtesting(/backtesting), Settings(/settings, footer).

`src/shared/config/features.ts`: hasFeature() function based on app_role.

- [ ] **Step 5: Commit**

```bash
git add . && git commit -m "feat(frontend): add shared UI components (Card, StatusBadge, Skeleton) and nav config"
```

---

### Task 4: Layouts (AppShell + AuthScaffold)

**Files:** Main application layout with sidebar and topbar.

- [ ] **Step 1: Create AuthScaffold**

`src/layouts/AuthScaffold.tsx`: Centered layout with dark background for login/register pages. Renders children in a centered card.

- [ ] **Step 2: Create Sidebar**

`src/layouts/Sidebar.tsx`:
- Brand area (Activity icon in coral, "QuantSaaS" text)
- Nav items from config, filtered by hasFeature()
- Active state: teal text + border + glow bg
- Inactive: slate-500
- Settings at bottom (footer placement)
- Responsive: w-64 desktop, w-16 mobile (icons only)

- [ ] **Step 3: Create Topbar**

`src/layouts/Topbar.tsx`:
- Right side: agent status indicator (green dot=online, gray=offline), engine status, user email + logout button

- [ ] **Step 4: Create AppShell**

`src/layouts/AppShell.tsx`:
- Flex layout: Sidebar (fixed left) + main area (Topbar + scrollable content)
- Auth gate: redirect to /login if not authenticated
- Content area: max-w-[1800px] centered, padding

- [ ] **Step 5: Commit**

```bash
git add . && git commit -m "feat(frontend): add AppShell layout with sidebar, topbar, and auth scaffold"
```

---

### Task 5: Router + Auth Pages

**Files:** Routing setup, login, and register pages.

- [ ] **Step 1: Create AuthProvider**

`src/app/AuthProvider.tsx`: On mount, restore token from localStorage, call getMe() to validate. Render children when done loading.

- [ ] **Step 2: Create Router**

`src/app/router.tsx`:
- /login, /register -> AuthScaffold layout
- / and all app routes -> AppShell layout (with auth gate)
- Lazy-loaded page components

- [ ] **Step 3: Create LoginPage**

`src/features/auth/LoginPage.tsx`:
- Glassmorphism card, 400px wide
- Brand icon (Activity, coral) + title
- Email + password inputs (dark bg, teal focus border)
- Submit button (teal bg, full width)
- Error display below button
- Link to register page
- Calls auth service, stores token via authStore

- [ ] **Step 4: Create RegisterPage**

`src/features/auth/RegisterPage.tsx`:
- Similar to login, adds confirm password field
- Calls register then auto-login

- [ ] **Step 5: Wire up App.tsx and main.tsx**

`src/main.tsx`: Render App with QueryClientProvider + I18nProvider
`src/App.tsx`: Render AuthProvider + RouterProvider

- [ ] **Step 6: Verify dev server renders login page**

```bash
cd web-frontend && npm run dev
```

- [ ] **Step 7: Commit**

```bash
git add . && git commit -m "feat(frontend): add router, auth provider, login and register pages"
```

---

### Task 6: Dashboard Page

**Files:** Main dashboard with instance list + overview.

- [ ] **Step 1: Create DashboardPage**

`src/features/dashboard/DashboardPage.tsx`:
- Left panel: instance card list (clickable, active=teal border)
- Right panel: StrategyOverviewCard (total assets, distribution), PnL chart placeholder
- Uses TanStack Query for data fetching (refetchInterval: 60s)
- URL param ?instance=:id for direct selection
- All numbers in font-mono

- [ ] **Step 2: Commit**

```bash
git add . && git commit -m "feat(frontend): add dashboard page with instance selector and overview"
```

---

### Task 7: Strategy + Instance Pages

**Files:** Template listing, instance list, instance creation.

- [ ] **Step 1: Create TemplatesPage**

`src/features/strategies/TemplatesPage.tsx`: Card grid of strategy templates with name, description, "Create Instance" button.

- [ ] **Step 2: Create InstanceListPage**

`src/features/strategies/InstanceListPage.tsx`: Table/list of all instances with status badge, total equity, actions (dashboard link, delete).

- [ ] **Step 3: Create InstanceCreatePage**

`src/features/strategies/InstanceCreatePage.tsx`: Two-step form (select template -> configure instance). Redirects to dashboard on success.

- [ ] **Step 4: Commit**

```bash
git add . && git commit -m "feat(frontend): add strategy templates, instance list, and instance creation pages"
```

---

### Task 8: Evolution + Agents + Backtesting + Settings

**Files:** Remaining feature pages.

- [ ] **Step 1: Create EvolutionPage**

`src/features/evolution/EvolutionPage.tsx`: Two tabs (optimize + library). Optimize: task control panel + progress. Library: gene record cards with promote button.

- [ ] **Step 2: Create AgentsPage**

`src/features/agents/AgentsPage.tsx`: Connection status card + setup guide steps.

- [ ] **Step 3: Create BacktestingPage**

`src/features/backtesting/BacktestingPage.tsx`: Trigger form + result display with NAV chart (Recharts).

- [ ] **Step 4: Create SettingsPage**

`src/features/settings/SettingsPage.tsx`: Account info, language switcher, basic settings.

- [ ] **Step 5: Commit**

```bash
git add . && git commit -m "feat(frontend): add evolution, agents, backtesting, and settings pages"
```

---

### Task 9: Build Verification + Static File Serving

- [ ] **Step 1: Build frontend**

```bash
cd web-frontend && npm run build
```
Expected: Produces `web-frontend/dist/`

- [ ] **Step 2: Add static file serving to SaaS**

In `cmd/saas/main.go` or routes, add:
```go
router.NoRoute(gin.WrapH(http.FileServer(http.Dir("web-frontend/dist"))))
```
Or use `router.Static("/", "web-frontend/dist")` with appropriate SPA fallback.

- [ ] **Step 3: Verify full build**

```bash
go build ./... && cd web-frontend && npm run build
```

- [ ] **Step 4: Commit**

```bash
git add . && git commit -m "chore: Plan 6 complete -- React frontend built and verified"
```

---

## Summary

After completing this plan:
- Full React SPA with 9 pages
- Dark terminal theme (glassmorphism, teal accent, JetBrains Mono)
- Sidebar navigation with feature gating
- i18n (zh + en)
- JWT auth with auto-restore
- TanStack Query for server state (polling)
- Zustand for client state
- Recharts for NAV curves
- Static file serving from Go backend

**Next plan:** Plan 7 covers Docker deployment (Phase 13).
