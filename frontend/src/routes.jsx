/**
 * Single source of truth for the app's route table.
 * The sidebar rail derives nav items from here (those with `nav: true`).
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
import Empty from './pages/Empty';

export const routes = [
  // Home is intentionally empty — reserved for a future landing page.
  // The "Dashboard" nav item below is what brings the user to the chart.
  {
    path: '/',
    label: 'Home',
    element: <Empty />,
    nav: false,
    end: true,
  },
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
