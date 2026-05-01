import { Route, Routes } from 'react-router-dom';
import AppProviders from './AppProviders';
import AppLayout from './pages/AppLayout';
import NotFound from './pages/NotFound';
import { routes } from './routes';

export default function App() {
  return (
    <AppProviders>
      <Routes>
        <Route element={<AppLayout />}>
          {routes.map((r) => (
            <Route key={r.path} path={r.path} element={r.element} />
          ))}
          <Route path="*" element={<NotFound />} />
        </Route>
      </Routes>
    </AppProviders>
  );
}
