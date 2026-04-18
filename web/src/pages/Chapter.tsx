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

type Section = {
  id: number;
  name: string;
  offset: number;
  size: number;
  pctSize: number;
};

type Import = {
  module: string;
  name: string;
  kind: string;
  signature?: string;
};

type Export = {
  name: string;
  kind: string;
  signature?: string;
};

type Memory = {
  min: number;
  max: number;
  hasMax: boolean;
};

type Module = {
  totalBytes: number;
  sections: Section[];
  imports: Import[];
  exports: Export[];
  memories: Memory[];
  importNamespaces: Record<string, number>;
};

type SizeBucket = {
  package: string;
  bytes: number;
  count: number;
};

type SizeReport = {
  totalBytes: number;
  codeBytes: number;
  attributedBytes: number;
  buckets: SizeBucket[];
  userBytes: number;
  runtimeBytes: number;
  unnamedBytes: number;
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

  const [mod, setMod] = useState<Module | null>(null);
  const [sizemap, setSizemap] = useState<SizeReport | null>(null);

  const compileAbort = useRef<AbortController | null>(null);

  const fetchInspections = useCallback(async (wasmId: string) => {
    try {
      const [iRes, sRes] = await Promise.all([
        fetch(`/api/wasm/${wasmId}/inspect`),
        fetch(`/api/wasm/${wasmId}/sizemap`),
      ]);
      if (iRes.ok) setMod((await iRes.json()) as Module);
      if (sRes.ok) setSizemap((await sRes.json()) as SizeReport);
    } catch {
      /* ignore inspector errors — they're secondary to compile/run */
    }
  }, []);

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
        if (json.exitCode === 0 && json.wasmId) {
          void fetchInspections(json.wasmId);
        } else {
          setMod(null);
          setSizemap(null);
        }
        return json;
      } catch (e) {
        if ((e as Error).name === "AbortError") return null;
        setCompileError((e as Error).message);
        return null;
      } finally {
        setCompiling(false);
      }
    },
    [target, buildMode, fetchInspections],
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
        body: JSON.stringify({ wasmId: compileResult.wasmId, ...host }),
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
    <main className="mx-auto max-w-7xl p-6">
      <Link to="/" className="text-sm text-blue-600 underline">
        &larr; Table of contents
      </Link>
      <h1 className="mt-2 text-2xl font-semibold">Chapter: {slug}</h1>
      <p className="mt-1 text-sm text-neutral-600">
        Phase 3. Four panes: source, module structure, host, behavior. Every
        compile is a real <code>go build</code> and every run uses{" "}
        <code>wazero</code>.
      </p>

      <div className="mt-6 grid grid-cols-1 gap-4 lg:grid-cols-2">
        {/* SOURCE pane */}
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
                {compileResult.goVersion} · {compileResult.target}/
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

        {/* MODULE STRUCTURE pane */}
        <section className="flex flex-col">
          <h2 className="mb-2 text-sm font-medium text-neutral-500">
            compiled module
          </h2>
          {!mod && (
            <p className="text-xs italic text-neutral-500">
              (inspector waits for a successful compile)
            </p>
          )}
          {mod && (
            <div className="flex flex-col gap-3 text-xs">
              <div>
                <div className="mb-1 text-neutral-500">
                  sections ({mod.sections.length}, total{" "}
                  {formatBytes(mod.totalBytes)})
                </div>
                <SectionsBar sections={mod.sections} />
              </div>
              <div className="grid grid-cols-2 gap-3">
                <div>
                  <div className="text-neutral-500">
                    imports ({mod.imports.length})
                  </div>
                  <ul className="max-h-40 overflow-auto rounded border bg-neutral-50 p-1 font-mono">
                    {Object.entries(mod.importNamespaces).map(([ns, n]) => (
                      <li key={ns}>
                        <span className="text-neutral-500">{ns}</span>
                        <span className="ml-1">({n})</span>
                      </li>
                    ))}
                  </ul>
                </div>
                <div>
                  <div className="text-neutral-500">
                    exports ({mod.exports.length})
                  </div>
                  <ul className="max-h-40 overflow-auto rounded border bg-neutral-50 p-1 font-mono">
                    {mod.exports.map((e) => (
                      <li key={`${e.kind}:${e.name}`}>
                        <span className="text-neutral-400">{e.kind}</span>{" "}
                        <span>{e.name}</span>
                      </li>
                    ))}
                  </ul>
                </div>
              </div>
              {mod.memories.length > 0 && (
                <div className="text-neutral-500 font-mono">
                  memory: min={mod.memories[0].min} pages
                  {mod.memories[0].hasMax &&
                    ` · max=${mod.memories[0].max} pages`}
                </div>
              )}
              {sizemap && <SizemapPanel r={sizemap} />}
            </div>
          )}
        </section>

        {/* HOST + BEHAVIOR pane spanning both columns */}
        <section className="flex flex-col lg:col-span-2">
          <div className="mb-2 flex flex-wrap gap-3 text-xs">
            <span className="text-neutral-500">host:</span>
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

          <h2 className="mb-1 text-sm font-medium text-neutral-500">behavior</h2>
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

function SectionsBar({ sections }: { sections: Section[] }) {
  const colors: Record<string, string> = {
    code: "bg-blue-500",
    data: "bg-indigo-500",
    type: "bg-emerald-500",
    function: "bg-emerald-400",
    import: "bg-amber-500",
    export: "bg-amber-400",
    memory: "bg-pink-500",
    global: "bg-pink-400",
    table: "bg-rose-400",
    element: "bg-rose-500",
    start: "bg-purple-500",
  };
  return (
    <div className="flex h-5 w-full overflow-hidden rounded border text-[10px] font-mono">
      {sections.map((s, i) => {
        const prefix = s.name.split(":")[0];
        const cls = colors[prefix] ?? "bg-neutral-400";
        return (
          <div
            key={i}
            className={`${cls} flex items-center justify-center text-white/90`}
            style={{ width: `${s.pctSize}%` }}
            title={`${s.name}: ${s.size.toLocaleString()} B (${s.pctSize.toFixed(1)}%)`}
          >
            {s.pctSize > 6 ? prefix : ""}
          </div>
        );
      })}
    </div>
  );
}

function SizemapPanel({ r }: { r: SizeReport }) {
  const top = r.buckets.slice(0, 10);
  const max = Math.max(...top.map((b) => b.bytes), 1);
  const ratio = r.userBytes === 0 ? "∞" : (r.runtimeBytes / r.userBytes).toFixed(1);
  return (
    <div className="text-xs">
      <div className="mb-1 text-neutral-500">
        size by package · runtime {formatBytes(r.runtimeBytes)} vs. user{" "}
        {formatBytes(r.userBytes)} ({ratio}×)
      </div>
      <div className="flex h-4 w-full overflow-hidden rounded border">
        <div
          className="bg-rose-500"
          style={{
            width: `${(r.runtimeBytes / (r.runtimeBytes + r.userBytes)) * 100}%`,
          }}
          title={`runtime: ${formatBytes(r.runtimeBytes)}`}
        />
        <div
          className="bg-emerald-500"
          style={{
            width: `${(r.userBytes / (r.runtimeBytes + r.userBytes)) * 100}%`,
          }}
          title={`user: ${formatBytes(r.userBytes)}`}
        />
      </div>
      <ol className="mt-2 max-h-48 overflow-auto rounded border bg-neutral-50 p-1 font-mono">
        {top.map((b) => (
          <li key={b.package} className="flex items-center gap-2">
            <span className="w-40 truncate" title={b.package}>
              {b.package}
            </span>
            <span className="w-16 text-right text-neutral-500">
              {formatBytes(b.bytes)}
            </span>
            <div className="h-2 flex-1 overflow-hidden rounded bg-neutral-200">
              <div
                className="h-full bg-neutral-500"
                style={{ width: `${(b.bytes / max) * 100}%` }}
              />
            </div>
          </li>
        ))}
      </ol>
    </div>
  );
}

function formatBytes(n: number): string {
  if (n === 0) return "0 B";
  const units = ["B", "KB", "MB", "GB"];
  const i = Math.min(units.length - 1, Math.floor(Math.log2(n) / 10));
  return `${(n / Math.pow(1024, i)).toFixed(i === 0 ? 0 : 2)} ${units[i]}`;
}
