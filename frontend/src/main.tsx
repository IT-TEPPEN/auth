import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { RouterProvider } from "react-router";
import "@fontsource-variable/inter";
import "@/app/globals.css";
import { createRouter } from "@/router";

async function start() {
  // npm run dev:mock answers /api in the browser with mock data (src/mocks).
  if (import.meta.env.VITE_API_MOCK === "true") {
    const { startMockWorker } = await import("@/mocks/browser");
    await startMockWorker();
  }
  createRoot(document.getElementById("root")!).render(
    <StrictMode>
      <RouterProvider router={createRouter()} />
    </StrictMode>
  );
}

start();
