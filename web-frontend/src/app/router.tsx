import { createBrowserRouter, RouterProvider } from 'react-router-dom'
import { AuthScaffold } from '../layouts/AuthScaffold'
import { AppShell } from '../layouts/AppShell'
import { LoginPage } from '../features/auth/LoginPage'
import { RegisterPage } from '../features/auth/RegisterPage'
import { DashboardPage } from '../features/dashboard/DashboardPage'
import { TemplatesPage } from '../features/strategies/TemplatesPage'
import { InstanceListPage } from '../features/strategies/InstanceListPage'
import { InstanceCreatePage } from '../features/strategies/InstanceCreatePage'
import { EvolutionPage } from '../features/evolution/EvolutionPage'
import { AgentsPage } from '../features/agents/AgentsPage'
import { BacktestingPage } from '../features/backtesting/BacktestingPage'
import { SettingsPage } from '../features/settings/SettingsPage'

const router = createBrowserRouter([
  {
    element: <AuthScaffold />,
    children: [
      { path: '/login', element: <LoginPage /> },
      { path: '/register', element: <RegisterPage /> },
    ],
  },
  {
    path: '/',
    element: <AppShell />,
    children: [
      { index: true, element: <DashboardPage /> },
      { path: 'templates', element: <TemplatesPage /> },
      { path: 'instances', element: <InstanceListPage /> },
      { path: 'instances/new', element: <InstanceCreatePage /> },
      { path: 'evolution', element: <EvolutionPage /> },
      { path: 'agents', element: <AgentsPage /> },
      { path: 'backtesting', element: <BacktestingPage /> },
      { path: 'settings', element: <SettingsPage /> },
    ],
  },
])

export function AppRouter() {
  return <RouterProvider router={router} />
}
