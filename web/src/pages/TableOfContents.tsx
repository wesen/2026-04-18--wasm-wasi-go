import { useEffect, useState } from "react";
import { Link } from "react-router-dom";

type HealthStatus = "pending" | "ok" | "down";

export function TableOfContents() {
  return (
    <main className="mx-auto max-w-3xl p-8">
      <h1 className="text-3xl font-semibold mb-2">WASM/WASI/Go Textbook</h1>
      <p className="text-neutral-600 mb-8">
        Live instrument panel. Every example compiles and runs for real — no
        simulation.
      </p>

      <section className="mb-10">
        <h2 className="text-lg font-medium mb-2">Phase 0 status</h2>
        <HealthBadge />
      </section>

      <section>
        <h2 className="text-lg font-medium mb-2">Chapters (placeholder)</h2>
        <ul className="list-disc pl-6 space-y-1">
          <li>
            <Link className="text-blue-600 underline" to="/ch/1-1-smallest-module">
              1.1 — The smallest module
            </Link>
          </li>
          <li>
            <span className="text-neutral-400">
              (further chapters land in Phases 1–8)
            </span>
          </li>
        </ul>
      </section>
    </main>
  );
}

function HealthBadge() {
  const [status, setStatus] = useState<HealthStatus>("pending");
  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        const r = await fetch("/api/health");
        if (!r.ok) throw new Error(String(r.status));
        const j = (await r.json()) as { ok?: boolean };
        if (!cancelled) setStatus(j.ok ? "ok" : "down");
      } catch {
        if (!cancelled) setStatus("down");
      }
    })();
    return () => {
      cancelled = true;
    };
  }, []);

  const cls =
    status === "ok"
      ? "bg-green-100 text-green-800"
      : status === "pending"
        ? "bg-yellow-100 text-yellow-800"
        : "bg-red-100 text-red-800";

  return (
    <span className={`inline-block rounded px-2 py-0.5 text-xs font-mono ${cls}`}>
      /api/health: {status}
    </span>
  );
}
