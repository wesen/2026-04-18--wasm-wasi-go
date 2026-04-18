import { useCallback, useEffect, useRef, useState } from "react";
import { Link, useParams } from "react-router-dom";

type Target = "wasip1" | "js";
type BuildMode = "command" | "reactor";

type CompileResponse = {
  wasmId: string;
  size: number;
  stderr: string;
  exitCode: number;
  target: Target;
  buildMode: BuildMode;
  durationMs: number;
  goVersion: string;
};

const DEFAULT_SOURCE = `package main

import "fmt"

func main() {
\tfmt.Println("hello from wasm")
}
`;

export function Chapter() {
  const { slug } = useParams();

  const [source, setSource] = useState<string>(DEFAULT_SOURCE);
  const [target, setTarget] = useState<Target>("wasip1");
  const [buildMode, setBuildMode] = useState<BuildMode>("command");
  const [result, setResult] = useState<CompileResponse | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [pending, setPending] = useState(false);

  const abortRef = useRef<AbortController | null>(null);

  const compile = useCallback(async () => {
    abortRef.current?.abort();
    const ctrl = new AbortController();
    abortRef.current = ctrl;
    setPending(true);
    setError(null);
    try {
      const r = await fetch("/api/compile", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ source, target, buildMode }),
        signal: ctrl.signal,
      });
      if (!r.ok) {
        const msg = await r.text();
        throw new Error(`${r.status}: ${msg}`);
      }
      const json = (await r.json()) as CompileResponse;
      setResult(json);
    } catch (e) {
      if ((e as Error).name === "AbortError") return;
      setError((e as Error).message);
    } finally {
      setPending(false);
    }
  }, [source, target, buildMode]);

  useEffect(() => {
    const id = setTimeout(() => {
      void compile();
    }, 400);
    return () => clearTimeout(id);
  }, [compile]);

  return (
    <main className="mx-auto max-w-6xl p-6">
      <Link to="/" className="text-sm text-blue-600 underline">
        &larr; Table of contents
      </Link>
      <h1 className="mt-2 text-2xl font-semibold">Chapter: {slug}</h1>
      <p className="mt-1 text-sm text-neutral-600">
        Phase 1 playground. Every keystroke invokes the real{" "}
        <code>go build</code> on the server and returns the real{" "}
        <code>.wasm</code> (or the real compile error).
      </p>

      <div className="mt-6 grid grid-cols-1 gap-4 lg:grid-cols-2">
        <section className="flex flex-col">
          <div className="mb-2 flex items-center gap-2 text-sm">
            <label className="flex items-center gap-1">
              <span className="text-neutral-500">target</span>
              <select
                className="rounded border px-1 py-0.5"
                value={target}
                onChange={(e) => setTarget(e.target.value as Target)}
              >
                <option value="wasip1">wasip1</option>
                <option value="js">js</option>
              </select>
            </label>
            <label className="flex items-center gap-1">
              <span className="text-neutral-500">buildMode</span>
              <select
                className="rounded border px-1 py-0.5"
                value={buildMode}
                onChange={(e) => setBuildMode(e.target.value as BuildMode)}
                disabled={target !== "wasip1"}
              >
                <option value="command">command</option>
                <option value="reactor">reactor</option>
              </select>
            </label>
            <button
              className="ml-auto rounded bg-blue-600 px-2 py-0.5 text-white disabled:opacity-50"
              onClick={() => void compile()}
              disabled={pending}
            >
              {pending ? "compiling…" : "compile"}
            </button>
          </div>
          <textarea
            className="h-96 w-full resize-none rounded border p-2 font-mono text-xs"
            value={source}
            spellCheck={false}
            onChange={(e) => setSource(e.target.value)}
          />
        </section>

        <section className="flex flex-col">
          <h2 className="mb-2 text-sm font-medium text-neutral-500">
            compile output
          </h2>
          {error && (
            <pre className="mb-2 whitespace-pre-wrap rounded border border-red-300 bg-red-50 p-2 text-xs text-red-900">
              {error}
            </pre>
          )}
          {result && (
            <div className="flex flex-col gap-2 text-xs">
              <dl className="grid grid-cols-[max-content_1fr] gap-x-3 gap-y-1 font-mono">
                <dt className="text-neutral-500">go version</dt>
                <dd>{result.goVersion}</dd>
                <dt className="text-neutral-500">target</dt>
                <dd>
                  {result.target} / {result.buildMode}
                </dd>
                <dt className="text-neutral-500">exit code</dt>
                <dd
                  className={
                    result.exitCode === 0 ? "text-green-700" : "text-red-700"
                  }
                >
                  {result.exitCode}
                </dd>
                <dt className="text-neutral-500">size</dt>
                <dd>{formatBytes(result.size)}</dd>
                <dt className="text-neutral-500">duration</dt>
                <dd>{result.durationMs} ms</dd>
                <dt className="text-neutral-500">wasmId</dt>
                <dd className="truncate">
                  {result.wasmId ? (
                    <a
                      className="text-blue-600 underline"
                      href={`/api/wasm/${result.wasmId}`}
                    >
                      {result.wasmId}
                    </a>
                  ) : (
                    "—"
                  )}
                </dd>
              </dl>
              {result.stderr && (
                <pre className="whitespace-pre-wrap rounded border bg-neutral-50 p-2 font-mono">
                  {result.stderr}
                </pre>
              )}
              {result.exitCode === 0 && !result.stderr && (
                <p className="text-neutral-500 italic">
                  (clean build — no stderr)
                </p>
              )}
            </div>
          )}
        </section>
      </div>
    </main>
  );
}

function formatBytes(n: number): string {
  if (n === 0) return "0 B";
  const units = ["B", "KB", "MB", "GB"];
  const i = Math.min(units.length - 1, Math.floor(Math.log2(n) / 10));
  return `${(n / Math.pow(1024, i)).toFixed(i === 0 ? 0 : 2)} ${units[i]}`;
}
