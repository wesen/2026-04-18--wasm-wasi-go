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

type WasmEvent = {
  kind: string;
  offsetMs: number;
  payload?: Record<string, unknown>;
};

type RunResponse = {
  events: WasmEvent[];
  stdout: string;
  stderr: string;
  exitCode: number;
  trapped?: string;
};

type HostConfig = {
  allowStdout: boolean;
  allowStderr: boolean;
  allowClock: boolean;
  allowRandom: boolean;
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
  const [host, setHost] = useState<HostConfig>({
    allowStdout: true,
    allowStderr: true,
    allowClock: true,
    allowRandom: false,
  });

  const [compileResult, setCompileResult] = useState<CompileResponse | null>(
    null,
  );
  const [compileError, setCompileError] = useState<string | null>(null);
  const [compiling, setCompiling] = useState(false);

  const [runResult, setRunResult] = useState<RunResponse | null>(null);
  const [runError, setRunError] = useState<string | null>(null);
  const [running, setRunning] = useState(false);

  const compileAbort = useRef<AbortController | null>(null);

  const doCompile = useCallback(
    async (src: string): Promise<CompileResponse | null> => {
      compileAbort.current?.abort();
      const ctrl = new AbortController();
      compileAbort.current = ctrl;
      setCompiling(true);
      setCompileError(null);
      try {
        const r = await fetch("/api/compile", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ source: src, target, buildMode }),
          signal: ctrl.signal,
        });
        if (!r.ok) throw new Error(`${r.status}: ${await r.text()}`);
        const json = (await r.json()) as CompileResponse;
        setCompileResult(json);
        return json;
      } catch (e) {
        if ((e as Error).name === "AbortError") return null;
        setCompileError((e as Error).message);
        return null;
      } finally {
        setCompiling(false);
      }
    },
    [target, buildMode],
  );

  useEffect(() => {
    const id = setTimeout(() => {
      void doCompile(source);
    }, 400);
    return () => clearTimeout(id);
  }, [source, doCompile]);

  const doRun = useCallback(async () => {
    if (!compileResult || compileResult.exitCode !== 0) return;
    setRunning(true);
    setRunError(null);
    setRunResult(null);
    try {
      const r = await fetch("/api/run", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          wasmId: compileResult.wasmId,
          ...host,
        }),
      });
      if (!r.ok) throw new Error(`${r.status}: ${await r.text()}`);
      const json = (await r.json()) as RunResponse;
      setRunResult(json);
    } catch (e) {
      setRunError((e as Error).message);
    } finally {
      setRunning(false);
    }
  }, [compileResult, host]);

  return (
    <main className="mx-auto max-w-6xl p-6">
      <Link to="/" className="text-sm text-blue-600 underline">
        &larr; Table of contents
      </Link>
      <h1 className="mt-2 text-2xl font-semibold">Chapter: {slug}</h1>
      <p className="mt-1 text-sm text-neutral-600">
        Phase 2. Every keystroke invokes the real <code>go build</code>; the{" "}
        <b>run</b> button instantiates the resulting <code>.wasm</code> in{" "}
        <code>wazero</code> with the capabilities you toggle.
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
          </div>
          <textarea
            className="h-96 w-full resize-none rounded border p-2 font-mono text-xs"
            value={source}
            spellCheck={false}
            onChange={(e) => setSource(e.target.value)}
          />

          <div className="mt-2 text-xs text-neutral-600">
            {compiling && <span>compiling…</span>}
            {compileError && (
              <pre className="mt-1 whitespace-pre-wrap rounded border border-red-300 bg-red-50 p-2 text-red-900">
                {compileError}
              </pre>
            )}
            {compileResult && !compileError && (
              <div className="font-mono">
                go {compileResult.goVersion} · {compileResult.target}/
                {compileResult.buildMode} · exit {compileResult.exitCode} ·{" "}
                {formatBytes(compileResult.size)} ·{" "}
                {compileResult.durationMs} ms
              </div>
            )}
            {compileResult?.stderr && (
              <pre className="mt-1 whitespace-pre-wrap rounded border bg-neutral-50 p-2 font-mono">
                {compileResult.stderr}
              </pre>
            )}
          </div>
        </section>

        <section className="flex flex-col">
          <h2 className="mb-2 text-sm font-medium text-neutral-500">host</h2>
          <div className="mb-2 flex flex-wrap gap-3 text-xs">
            {(
              [
                ["allowStdout", "stdout"],
                ["allowStderr", "stderr"],
                ["allowClock", "clock"],
                ["allowRandom", "random"],
              ] as const
            ).map(([key, label]) => (
              <label key={key} className="flex items-center gap-1">
                <input
                  type="checkbox"
                  checked={host[key]}
                  onChange={(e) =>
                    setHost((h) => ({ ...h, [key]: e.target.checked }))
                  }
                />
                {label}
              </label>
            ))}
            <button
              className="ml-auto rounded bg-blue-600 px-2 py-0.5 text-white disabled:opacity-50"
              onClick={() => void doRun()}
              disabled={
                running ||
                compiling ||
                !compileResult ||
                compileResult.exitCode !== 0
              }
            >
              {running ? "running…" : "run"}
            </button>
          </div>

          <h2 className="mb-1 mt-2 text-sm font-medium text-neutral-500">
            behavior
          </h2>
          {runError && (
            <pre className="whitespace-pre-wrap rounded border border-red-300 bg-red-50 p-2 text-xs text-red-900">
              {runError}
            </pre>
          )}
          {runResult && (
            <div className="flex flex-col gap-2 text-xs">
              <div className="flex flex-wrap gap-3 font-mono">
                <span>
                  exit:{" "}
                  <b
                    className={
                      runResult.exitCode === 0
                        ? "text-green-700"
                        : "text-red-700"
                    }
                  >
                    {runResult.exitCode}
                  </b>
                </span>
                {runResult.trapped && (
                  <span className="text-red-700">
                    trapped: {runResult.trapped}
                  </span>
                )}
              </div>
              {runResult.stdout && (
                <div>
                  <div className="text-neutral-500">stdout</div>
                  <pre className="whitespace-pre-wrap rounded border bg-neutral-50 p-2 font-mono">
                    {runResult.stdout}
                  </pre>
                </div>
              )}
              {runResult.stderr && (
                <div>
                  <div className="text-neutral-500">stderr</div>
                  <pre className="whitespace-pre-wrap rounded border bg-neutral-50 p-2 font-mono">
                    {runResult.stderr}
                  </pre>
                </div>
              )}
              <div>
                <div className="text-neutral-500">events</div>
                <ol className="max-h-48 overflow-auto rounded border bg-neutral-50 p-2 font-mono">
                  {runResult.events.map((ev, i) => (
                    <li key={i} className="flex gap-2">
                      <span className="w-14 text-neutral-400">
                        {ev.offsetMs}ms
                      </span>
                      <span className="font-medium">{ev.kind}</span>
                      {ev.payload && (
                        <span className="text-neutral-600">
                          {JSON.stringify(ev.payload)}
                        </span>
                      )}
                    </li>
                  ))}
                </ol>
              </div>
            </div>
          )}
          {!runResult && !runError && !running && (
            <p className="text-xs italic text-neutral-500">
              click <b>run</b> after a successful compile
            </p>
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
