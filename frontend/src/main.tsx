import React from "react";
import { createRoot } from "react-dom/client";
import App from "./App";

/**
 * Renderer entry — STRUCTURE STUB ONLY.
 * Owned by the frontend worker (see docs/workers/frontend.md).
 */
const root = document.getElementById("root");
if (!root) throw new Error("Missing #root element");
createRoot(root).render(<App />);
