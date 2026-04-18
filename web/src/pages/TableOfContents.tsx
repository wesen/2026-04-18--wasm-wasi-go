import { useEffect, useState } from "react";
import { Link } from "react-router-dom";

type HealthStatus = "pending" | "ok" | "down";

type ChapterMeta = {
  slug: string;
  title: string;
  part: number;
  order: number;
  summary: string;
};

export function TableOfContents() {
  const [chapters, setChapters] = useState<ChapterMeta[]>([]);
  const [loadError, setLoadError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        const r = await fetch("/api/chapters");
        if (!r.ok) throw new Error(String(r.status));
        const j = (await r.json()) as { chapters: ChapterMeta[] };
        if (!cancelled) setChapters(j.chapters ?? []);
      } catch (e) {
        if (!cancelled) setLoadError((e as Error).message);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, []);

  const parts = groupByPart(chapters);

  return (
    <main className="mx-auto max-w-3xl p-8">
      <h1 className="text-3xl font-semibold mb-2">WASM/WASI/Go Textbook</h1>
      <p className="text-neutral-600 mb-8">
        Live instrument panel. Every example compiles and runs for real — no
        simulation.
      </p>

      <section className="mb-10">
        <h2 className="text-lg font-medium mb-2">Status</h2>
        <HealthBadge />
      </section>

      <section>
        <h2 className="text-lg font-medium mb-2">Chapters</h2>
        {loadError && (
          <pre className="text-xs text-red-700">{loadError}</pre>
        )}
        {parts.length === 0 && !loadError && (
          <p className="text-neutral-500 italic">loading…</p>
        )}
        {parts.map(({ part, items }) => (
          <div key={part} className="mb-4">
            <h3 className="mb-1 text-sm font-medium text-neutral-500">
              Part {part}
            </h3>
            <ul className="list-disc pl-6 space-y-1">
              {items.map((c) => (
                <li key={c.slug}>
                  <Link className="text-blue-600 underline" to={`/ch/${c.slug}`}>
                    {c.title}
                  </Link>
                  {c.summary && (
                    <span className="ml-2 text-neutral-500">— {c.summary}</span>
                  )}
                </li>
              ))}
            </ul>
          </div>
        ))}
      </section>
    </main>
  );
}

function groupByPart(
  chapters: ChapterMeta[],
): { part: number; items: ChapterMeta[] }[] {
  const byPart = new Map<number, ChapterMeta[]>();
  for (const c of chapters) {
    const arr = byPart.get(c.part) ?? [];
    arr.push(c);
    byPart.set(c.part, arr);
  }
  const parts = Array.from(byPart.keys()).sort((a, b) => a - b);
  return parts.map((p) => ({
    part: p,
    items: (byPart.get(p) ?? []).sort((a, b) => a.order - b.order),
  }));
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
