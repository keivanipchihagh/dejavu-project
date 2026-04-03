import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import DejavuDashboard from "./App.jsx";

createRoot(document.getElementById("root")).render(
  <StrictMode>
    <DejavuDashboard />
  </StrictMode>
);
