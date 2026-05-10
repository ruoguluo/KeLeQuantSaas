import { createBrowserRouter, RouterProvider } from 'react-router-dom'
import { AuthScaffold } from '../layouts/AuthScaffold'
import { AppShell } from '../layouts/AppShell'
import { LoginPage } from '../features/auth/LoginPage'
import { RegisterPage } from '../features/auth/RegisterPage'

function Placeholder({ label }: { label: string }) {
  return <div className="text-slate-400">{label} — Coming soon</div>
}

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
      { index: true, element: <Placeholder label="Dashboard" /> },
      { path: 'templates', element: <Placeholder label="Templates" /> },
      { path: 'instances', element: <Placeholder label="Instances" /> },
      { path: 'instances/new', element: <Placeholder label="New Instance" /> },
      { path: 'evolution', element: <Placeholder label="Evolution" /> },
      { path: 'agents', element: <Placeholder label="Agents" /> },
      { path: 'backtesting', element: <Placeholder label="Backtesting" /> },
      { path: 'settings', element: <Placeholder label="Settings" /> },
    ],
  },
])

export function AppRouter() {
  return <RouterProvider router={router} />
}
