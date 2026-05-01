import { QueryClientProvider } from '@tanstack/react-query';
import { Navigate, Route, Routes } from 'react-router-dom';
import { queryClient } from './lib/queryClient';
import { AuthProvider, useAuth } from './context/AuthContext';
import { ThemeProvider } from './context/ThemeContext';
import { ToastsProvider } from './context/ToastsContext';
import ToastsStack from './features/toasts/ToastsStack';
import AppProviders from './AppProviders';
import AppLayout from './pages/AppLayout';
import NotFound from './pages/NotFound';
import Landing from './pages/Landing/Landing';
import { routes } from './routes';

export default function App() {
  // Top-level shell: anything that auth-protected pages need (theme,
  // toasts, react-query, the auth context itself) lives here. The
  // domain providers (MarketContext, BacktestsContext, ...) only mount
  // once the user is logged in so their on-mount fetches don't fire
  // 401-then-recover loops while the landing page is showing.
  return (
    <QueryClientProvider client={queryClient}>
      <ThemeProvider>
        <ToastsProvider>
          <AuthProvider>
            <AuthRoutes />
            <ToastsStack />
          </AuthProvider>
        </ToastsProvider>
      </ThemeProvider>
    </QueryClientProvider>
  );
}

function AuthRoutes() {
  const { user, isLoading } = useAuth();
  // Hydrate is fast (synchronous read from localStorage). A flicker
  // here would just be the brief moment between the initial render
  // and the useEffect firing — render nothing for that one paint to
  // avoid showing landing momentarily to a logged-in user.
  if (isLoading) return null;
  if (!user) return <Landing />;
  return (
    <AppProviders>
      <Routes>
        <Route element={<AppLayout />}>
          {/* `/` is the landing page for logged-out users; logged-in
              users get bounced to /dashboard so the landing UI is never
              visible from inside the app. */}
          <Route path="/" element={<Navigate to="/dashboard" replace />} />
          {routes.map((r) => (
            <Route key={r.path} path={r.path} element={r.element} />
          ))}
          <Route path="*" element={<NotFound />} />
        </Route>
      </Routes>
    </AppProviders>
  );
}
