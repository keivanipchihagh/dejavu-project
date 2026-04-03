import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import "./styles/global.css";
import DejavuDashboard from "./App.jsx";

createRoot(document.getElementById("root")).render(
  <StrictMode>
    <DejavuDashboard />
  </StrictMode>
);
