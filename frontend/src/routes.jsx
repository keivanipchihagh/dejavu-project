/**
 * Single source of truth for the app's in-app route table (everything
 * the user sees AFTER login). The sidebar rail derives nav items from
 * here (those with `nav: true`).
 *
 * `/` is NOT in this table — App.jsx routes it directly:
 *   - unauthenticated → Landing
 *   - authenticated   → redirect to /dashboard
 *
 * To add a page later:
 *   1. drop a folder under src/pages/
 *   2. import + register it here
 *   3. set `nav: true` and pick an icon if it should appear in the rail
 */

import {
  DashboardIcon,
  StrategyIcon,
  IndicatorIcon,
  BacktestIcon,
  AlertsNavIcon,
} from './icons';

import Dashboard from './pages/Dashboard/Dashboard';

export const routes = [
  {
    path: '/dashboard',
    label: 'Dashboard',
    icon: DashboardIcon,
    element: <Dashboard />,
    nav: true,
  },
  // The following are scaffolded for the rail UI. They render the dashboard
  // for now; replace with real pages as you build them.
  {
    path: '/strategies',
    label: 'Strategies',
    icon: StrategyIcon,
    element: <Dashboard />,
    nav: true,
  },
  {
    path: '/indicators',
    label: 'Indicators',
    icon: IndicatorIcon,
    element: <Dashboard />,
    nav: true,
  },
  {
    path: '/backtests',
    label: 'Backtests',
    icon: BacktestIcon,
    element: <Dashboard />,
    nav: true,
  },
  {
    path: '/alerts',
    label: 'Alerts',
    icon: AlertsNavIcon,
    element: <Dashboard />,
    nav: true,
  },
];
