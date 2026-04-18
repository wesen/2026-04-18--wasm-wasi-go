import { useCallback, useEffect, useRef, useState } from "react";
import { Link, useParams } from "react-router-dom";
import { browserRunWasm } from "../browserRun";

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

type DoneFrame = {
  kind: "done";
  stdout: string;
  stderr: string;
  exitCode: number;
  trapped: string;
};

type ExportInfo = {
  name: string;
  params: string[]; // "i32"|"i64"|"f32"|"f64"
  results: string[];
};

type InstanceInfo = {
  instanceId: string;
  exports: ExportInfo[];
  initEvents: WasmEvent[];
};

type InvokeLogEntry = {
  at: number; // Date.now()
  name: string;
  result: number[] | null;
  trapped?: string;
  events: WasmEvent[];
  stdout: string;
  stderr: string;
};

type Preopen = {
  guest: string;
  files: Record<string, string>;
  readOnly?: boolean;
};

type HostConfig = {
  allowStdout: boolean;
  allowStderr: boolean;
  allowClock: boolean;
  allowRandom: boolean;
  args: string[];
  env: Record<string, string>;
  preopens: Preopen[];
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

type ChapterBundle = {
  meta: {
    slug: string;
    title: string;
    part: number;
    order: number;
    summary: string;
  };
  introMd: string;
  starterGo?: string;
  starterFiles?: Record<string, string>;
  host: {
    target: Target;
    buildMode: BuildMode;
    allowStdout: boolean;
    allowStderr: boolean;
    allowClock: boolean;
    allowRandom: boolean;
    args?: string[];
    env?: Record<string, string>;
    preopens?: Preopen[];
  };
};

export function Chapter() {
  const { slug } = useParams();

  const [bundle, setBundle] = useState<ChapterBundle | null>(null);
  // Single-file: source holds the text, files is null.
  // Multi-file: files is a { name: contents } map; source mirrors
  // files[activeFile] so the debounced compile doesn't need to know.
  const [source, setSource] = useState<string>(DEFAULT_SOURCE);
  const [files, setFiles] = useState<Record<string, string> | null>(null);
  const [activeFile, setActiveFile] = useState<string | null>(null);
  const [target, setTarget] = useState<Target>("wasip1");
  const [buildMode, setBuildMode] = useState<BuildMode>("command");
  const [host, setHost] = useState<HostConfig>({
    allowStdout: true,
    allowStderr: true,
    allowClock: true,
    allowRandom: false,
    args: [],
    env: {},
    preopens: [],
  });

  // Load the chapter bundle on slug change. If the slug is unknown, keep the
  // default starter so the page degrades to a free playground.
  useEffect(() => {
    if (!slug) return;
    let cancelled = false;
    (async () => {
      try {
        const r = await fetch(`/api/chapters/${slug}`);
        if (!r.ok) return;
        const j = (await r.json()) as ChapterBundle;
        if (cancelled) return;
        setBundle(j);
        if (j.starterFiles && Object.keys(j.starterFiles).length > 0) {
          setFiles(j.starterFiles);
          const names = Object.keys(j.starterFiles).sort();
          const first = names.includes("main.go") ? "main.go" : names[0];
          setActiveFile(first);
          setSource(j.starterFiles[first]);
        } else {
          setFiles(null);
          setActiveFile(null);
          setSource(j.starterGo ?? DEFAULT_SOURCE);
        }
        setTarget(j.host.target);
        setBuildMode(j.host.buildMode);
        setHost({
          allowStdout: j.host.allowStdout,
          allowStderr: j.host.allowStderr,
          allowClock: j.host.allowClock,
          allowRandom: j.host.allowRandom,
          args: j.host.args ?? [],
          env: j.host.env ?? {},
          preopens: j.host.preopens ?? [],
        });
      } catch {
        /* fall back to the default playground */
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [slug]);

  const [compileResult, setCompileResult] = useState<CompileResponse | null>(
    null,
  );
  const [compileError, setCompileError] = useState<string | null>(null);
  const [compiling, setCompiling] = useState(false);

  const [events, setEvents] = useState<WasmEvent[]>([]);
  const [done, setDone] = useState<DoneFrame | null>(null);
  const [runError, setRunError] = useState<string | null>(null);
  const [running, setRunning] = useState(false);
  const [coalesceWasi, setCoalesceWasi] = useState(true);

  const [mod, setMod] = useState<Module | null>(null);
  const [sizemap, setSizemap] = useState<SizeReport | null>(null);

  const [instance, setInstance] = useState<InstanceInfo | null>(null);
  const [invokeLog, setInvokeLog] = useState<InvokeLogEntry[]>([]);

  const compileAbort = useRef<AbortController | null>(null);
  const runAbort = useRef<AbortController | null>(null);

  const fetchInspections = useCallback(async (wasmId: string) => {
    try {
      const [iRes, sRes] = await Promise.all([
        fetch(`/api/wasm/${wasmId}/inspect`),
        fetch(`/api/wasm/${wasmId}/sizemap`),
      ]);
      if (iRes.ok) setMod((await iRes.json()) as Module);
      if (sRes.ok) setSizemap((await sRes.json()) as SizeReport);
    } catch {
      /* ignore inspector errors */
    }
  }, []);

  const doCompile = useCallback(
    async (src: string) => {
      compileAbort.current?.abort();
      const ctrl = new AbortController();
      compileAbort.current = ctrl;
      setCompiling(true);
      setCompileError(null);
      try {
        // Multi-file chapters send the whole files map so the compile
        // service writes every file to the scratch dir. `src` is the live
        // buffer for the active tab; we overlay it onto files[activeFile].
        const body: Record<string, unknown> = { target, buildMode };
        if (files && activeFile) {
          body.files = { ...files, [activeFile]: src };
        } else {
          body.source = src;
        }
        const r = await fetch("/api/compile", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(body),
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
      } catch (e) {
        if ((e as Error).name === "AbortError") return;
        setCompileError((e as Error).message);
      } finally {
        setCompiling(false);
      }
    },
    [target, buildMode, fetchInspections, files, activeFile],
  );

  useEffect(() => {
    const id = setTimeout(() => {
      void doCompile(source);
    }, 400);
    return () => clearTimeout(id);
  }, [source, doCompile]);

  // Instance lifecycle: tear down the current instance on compile change or
  // BuildMode flip back to command. We deliberately keep creation *on demand*
  // (first invoke click), not eagerly, so compile iteration stays cheap.
  const teardownInstance = useCallback(async () => {
    if (!instance) return;
    try {
      await fetch(`/api/instance/${instance.instanceId}`, { method: "DELETE" });
    } catch {
      /* instance may have already been reaped */
    }
    setInstance(null);
    setInvokeLog([]);
  }, [instance]);

  useEffect(() => {
    void teardownInstance();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [compileResult?.wasmId, buildMode]);

  const ensureInstance = useCallback(async (): Promise<InstanceInfo | null> => {
    if (instance) return instance;
    if (!compileResult || compileResult.exitCode !== 0) return null;
    try {
      const r = await fetch("/api/instance", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          wasmId: compileResult.wasmId,
          allowStdout: host.allowStdout,
          allowStderr: host.allowStderr,
          allowClock: host.allowClock,
          allowRandom: host.allowRandom,
          preopens: host.preopens,
        }),
      });
      if (!r.ok) {
        setRunError(`${r.status}: ${await r.text()}`);
        return null;
      }
      const json = (await r.json()) as {
        instanceId: string;
        exports: ExportInfo[];
        events: WasmEvent[];
      };
      const info: InstanceInfo = {
        instanceId: json.instanceId,
        exports: json.exports,
        initEvents: json.events,
      };
      setInstance(info);
      return info;
    } catch (e) {
      setRunError((e as Error).message);
      return null;
    }
  }, [instance, compileResult, host]);

  const doInvoke = useCallback(
    async (name: string, params?: number[]) => {
      const info = await ensureInstance();
      if (!info) return;
      try {
        const r = await fetch(`/api/instance/${info.instanceId}/invoke`, {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ name, params }),
        });
        if (!r.ok) {
          setRunError(`${r.status}: ${await r.text()}`);
          return;
        }
        const res = (await r.json()) as {
          Result: number[] | null;
          Events: WasmEvent[];
          Stdout: string;
          Stderr: string;
          Trapped: string;
          Exit: number | null;
        };
        setInvokeLog((prev) =>
          prev.concat({
            at: Date.now(),
            name,
            result: res.Result,
            trapped: res.Trapped || undefined,
            events: res.Events ?? [],
            stdout: res.Stdout ?? "",
            stderr: res.Stderr ?? "",
          }),
        );
      } catch (e) {
        setRunError((e as Error).message);
      }
    },
    [ensureInstance],
  );

  const doRun = useCallback(async () => {
    if (!compileResult || compileResult.exitCode !== 0) return;
    runAbort.current?.abort();
    const ctrl = new AbortController();
    runAbort.current = ctrl;
    setRunning(true);
    setRunError(null);
    setEvents([]);
    setDone(null);

    // GOOS=js target: instantiate in the browser via wasm_exec.js. We skip
    // the server-side wazero path entirely — the whole point of Ch. 3.2 is
    // that the host is genuinely different, not an emulation.
    if (compileResult.target === "js") {
      try {
        const done = await browserRunWasm(compileResult.wasmId, (ev) => {
          setEvents((prev) => prev.concat(ev as WasmEvent));
        });
        setDone(done);
      } catch (e) {
        setRunError((e as Error).message);
      } finally {
        setRunning(false);
      }
      return;
    }

    try {
      const r = await fetch("/api/run/stream", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          wasmId: compileResult.wasmId,
          allowStdout: host.allowStdout,
          allowStderr: host.allowStderr,
          allowClock: host.allowClock,
          allowRandom: host.allowRandom,
          args: host.args,
          env: host.env,
          preopens: host.preopens,
        }),
        signal: ctrl.signal,
      });
      if (!r.ok || !r.body) {
        throw new Error(`${r.status}: ${await r.text()}`);
      }
      const reader = r.body.getReader();
      const decoder = new TextDecoder();
      let buf = "";
      while (true) {
        const { value, done: streamDone } = await reader.read();
        if (streamDone) break;
        buf += decoder.decode(value, { stream: true });
        const lines = buf.split("\n");
        buf = lines.pop() ?? "";
        for (const line of lines) {
          if (!line) continue;
          const frame = JSON.parse(line);
          if (frame.kind === "done") {
            setDone(frame as DoneFrame);
          } else if (frame.kind === "error") {
            setRunError(frame.error ?? "unknown error");
          } else if (frame.kind === "prelude") {
            /* ignore */
          } else {
            setEvents((prev) => prev.concat(frame as WasmEvent));
          }
        }
      }
    } catch (e) {
      if ((e as Error).name !== "AbortError") {
        setRunError((e as Error).message);
      }
    } finally {
      setRunning(false);
    }
  }, [compileResult, host]);

  const displayedEvents = coalesceWasi ? coalesce(events) : events;

  useEffect(() => {
    if (target === "js" && buildMode === "reactor") {
      // Go's reactor build (-buildmode=c-shared) is wasip1-only. Nudge
      // users back to command if they ever reach the invalid combo.
      setBuildMode("command");
    }
  }, [target, buildMode]);

  return (
    <main className="mx-auto max-w-7xl p-6">
      <Link to="/" className="text-sm text-blue-600 underline">
        &larr; Table of contents
      </Link>
      <h1 className="mt-2 text-2xl font-semibold">
        {bundle ? bundle.meta.title : `Chapter: ${slug}`}
      </h1>
      {bundle?.meta.summary && (
        <p className="mt-1 text-sm text-neutral-600">{bundle.meta.summary}</p>
      )}
      {bundle?.introMd && (
        <details className="mt-2 text-sm text-neutral-700">
          <summary className="cursor-pointer text-neutral-500">
            show/hide intro
          </summary>
          <div className="mt-2 whitespace-pre-wrap rounded border border-dashed border-neutral-300 bg-neutral-50 p-3 font-serif">
            {bundle.introMd}
          </div>
        </details>
      )}
      <div className="mt-2 rounded border border-dashed border-neutral-300 bg-neutral-50 p-2 text-xs font-mono">
        <span className="text-neutral-500">DOM sink · </span>
        <span id="textbook-dom">(js/wasm can write here via syscall/js)</span>
      </div>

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
          {files && activeFile && (
            <div className="flex flex-wrap gap-1 border-b border-neutral-300">
              {Object.keys(files)
                .sort()
                .map((name) => (
                  <button
                    key={name}
                    className={
                      "rounded-t border border-b-0 px-2 py-0.5 font-mono text-xs " +
                      (name === activeFile
                        ? "bg-white border-neutral-300"
                        : "bg-neutral-100 border-transparent text-neutral-500 hover:bg-neutral-200")
                    }
                    onClick={() => {
                      // Persist the active buffer back into files so the
                      // other tab's contents are preserved when we switch.
                      setFiles((prev) =>
                        prev
                          ? { ...prev, [activeFile]: source }
                          : prev,
                      );
                      setActiveFile(name);
                      setSource(files[name]);
                    }}
                  >
                    {name}
                  </button>
                ))}
            </div>
          )}
          <textarea
            className={
              "h-96 w-full resize-none border p-2 font-mono text-xs " +
              (files ? "rounded-b" : "rounded")
            }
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

        {/* MODULE pane */}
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
                <div className="font-mono text-neutral-500">
                  memory: min={mod.memories[0].min} pages
                  {mod.memories[0].hasMax &&
                    ` · max=${mod.memories[0].max} pages`}
                </div>
              )}
              {sizemap && <SizemapPanel r={sizemap} />}
            </div>
          )}
        </section>

        {/* HOST + BEHAVIOR pane */}
        <section className="flex flex-col lg:col-span-2">
          <div className="mb-2 flex flex-wrap items-center gap-3 text-xs">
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
                  checked={host[key] as boolean}
                  onChange={(e) =>
                    setHost((h) => ({ ...h, [key]: e.target.checked }))
                  }
                />
                {label}
              </label>
            ))}
            <label className="ml-2 flex items-center gap-1 text-neutral-500">
              <input
                type="checkbox"
                checked={coalesceWasi}
                onChange={(e) => setCoalesceWasi(e.target.checked)}
              />
              coalesce wasi_call bursts
            </label>
            {buildMode === "command" && (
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
            )}
          </div>

          <PreopensEditor
            preopens={host.preopens}
            onChange={(preopens) => setHost((h) => ({ ...h, preopens }))}
          />

          {buildMode === "reactor" ? (
            <ReactorPanel
              instance={instance}
              invokeLog={invokeLog}
              onInvoke={doInvoke}
              onTeardown={teardownInstance}
              disabled={!compileResult || compileResult.exitCode !== 0}
              writablePreopens={host.preopens
                .filter((p) => p.writable)
                .map((p) => p.guest)}
            />
          ) : (
            <>
              <h2 className="mb-1 text-sm font-medium text-neutral-500">
                timeline ({events.length} event{events.length === 1 ? "" : "s"})
              </h2>
              {runError && (
                <pre className="whitespace-pre-wrap rounded border border-red-300 bg-red-50 p-2 text-xs text-red-900">
                  {runError}
                </pre>
              )}
              <Timeline events={events} />
            </>
          )}
          <div className="mt-3">
            <div className="grid grid-cols-1 gap-3 md:grid-cols-2">
              <div>
                <div className="text-xs text-neutral-500">events</div>
                <ol className="max-h-64 overflow-auto rounded border bg-neutral-50 p-2 font-mono text-xs">
                  {displayedEvents.map((ev, i) => (
                    <li key={i} className="flex gap-2">
                      <span className="w-14 text-neutral-400">
                        {ev.offsetMs}ms
                      </span>
                      <span className={kindColor(ev.kind)}>{ev.kind}</span>
                      {ev.payload && (
                        <span className="truncate text-neutral-600">
                          {summarize(ev)}
                        </span>
                      )}
                    </li>
                  ))}
                </ol>
              </div>
              <div className="flex flex-col gap-2">
                {done && (
                  <div className="flex flex-wrap gap-3 text-xs font-mono">
                    <span>
                      exit:{" "}
                      <b
                        className={
                          done.exitCode === 0 ? "text-green-700" : "text-red-700"
                        }
                      >
                        {done.exitCode}
                      </b>
                    </span>
                    {done.trapped && (
                      <span className="text-red-700">
                        trapped: {done.trapped}
                      </span>
                    )}
                  </div>
                )}
                {done?.stdout && (
                  <div className="text-xs">
                    <div className="text-neutral-500">stdout</div>
                    <pre className="whitespace-pre-wrap rounded border bg-neutral-50 p-2 font-mono">
                      {done.stdout}
                    </pre>
                  </div>
                )}
                {done?.stderr && (
                  <div className="text-xs">
                    <div className="text-neutral-500">stderr</div>
                    <pre className="whitespace-pre-wrap rounded border bg-neutral-50 p-2 font-mono">
                      {done.stderr}
                    </pre>
                  </div>
                )}
                {!done && !runError && !running && (
                  <p className="text-xs italic text-neutral-500">
                    click <b>run</b> after a successful compile
                  </p>
                )}
              </div>
            </div>
          </div>
        </section>
      </div>
    </main>
  );
}

function Timeline({ events }: { events: WasmEvent[] }) {
  if (events.length === 0) {
    return (
      <div className="h-8 w-full rounded border bg-neutral-50" />
    );
  }
  const maxOffset = Math.max(1, ...events.map((e) => e.offsetMs));
  return (
    <div className="relative h-8 w-full rounded border bg-neutral-50">
      {events.map((e, i) => (
        <div
          key={i}
          className={`absolute top-0 h-full w-[3px] ${kindStripeColor(e.kind)}`}
          style={{ left: `${(e.offsetMs / maxOffset) * 100}%` }}
          title={`${e.offsetMs}ms · ${e.kind}${e.payload ? " · " + summarize(e) : ""}`}
        />
      ))}
      <div className="pointer-events-none absolute bottom-0 right-1 text-[10px] text-neutral-400">
        {maxOffset}ms
      </div>
    </div>
  );
}

function kindColor(kind: string): string {
  switch (kind) {
    case "stdout":
    case "stderr":
      return "text-blue-700 font-medium";
    case "wasi_call":
      return "text-neutral-500";
    case "trap":
      return "text-red-700 font-medium";
    case "exit":
      return "text-green-700 font-medium";
    default:
      return "text-neutral-800 font-medium";
  }
}

function kindStripeColor(kind: string): string {
  switch (kind) {
    case "stdout":
      return "bg-blue-500";
    case "stderr":
      return "bg-rose-500";
    case "wasi_call":
      return "bg-neutral-300";
    case "trap":
      return "bg-red-600";
    case "exit":
      return "bg-green-600";
    case "instantiate_start":
    case "instantiate_ok":
    case "start_call":
    case "initialize_call":
      return "bg-amber-500";
    case "export_call":
    case "export_return":
      return "bg-purple-500";
    default:
      return "bg-neutral-400";
  }
}

function summarize(ev: WasmEvent): string {
  const p = ev.payload ?? {};
  if (ev.kind === "wasi_call" && typeof p.name === "string") return p.name;
  if (ev.kind === "stdout" || ev.kind === "stderr") {
    if (p.denied) return `(denied ${p.bytes}B)`;
    if (typeof p.chunk === "string") {
      const c = p.chunk.replace(/\n$/, "");
      return c.length > 40 ? `"${c.slice(0, 37)}…"` : `"${c}"`;
    }
  }
  if (ev.kind === "export_call" || ev.kind === "export_return") {
    return String(p.name ?? "");
  }
  try {
    return JSON.stringify(p);
  } catch {
    return "";
  }
}

// coalesce collapses consecutive wasi_call events with the same function name
// into a single "wasi_call ×N" row. Useful because fmt.Println drives dozens
// of calls during Go runtime init; the reader wants to see the *shape* of
// the sequence, not every frame.
function coalesce(events: WasmEvent[]): WasmEvent[] {
  const out: WasmEvent[] = [];
  for (const ev of events) {
    const last = out[out.length - 1];
    if (
      last &&
      last.kind === "wasi_call" &&
      ev.kind === "wasi_call" &&
      last.payload?.name === ev.payload?.name
    ) {
      const count = (last.payload?.count as number | undefined) ?? 1;
      out[out.length - 1] = {
        ...last,
        payload: { ...last.payload, count: count + 1 },
      };
    } else {
      out.push(ev);
    }
  }
  return out.map((ev) => {
    const c = ev.payload?.count as number | undefined;
    if (c && c > 1 && ev.kind === "wasi_call") {
      return {
        ...ev,
        payload: {
          ...ev.payload,
          name: `${ev.payload?.name} ×${c}`,
        },
      };
    }
    return ev;
  });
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
  const ratio =
    r.userBytes === 0 ? "∞" : (r.runtimeBytes / r.userBytes).toFixed(1);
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

function ReactorPanel({
  instance,
  invokeLog,
  onInvoke,
  onTeardown,
  disabled,
  writablePreopens,
}: {
  instance: InstanceInfo | null;
  invokeLog: InvokeLogEntry[];
  onInvoke: (name: string, params?: number[]) => void | Promise<void>;
  onTeardown: () => void | Promise<void>;
  disabled: boolean;
  writablePreopens: string[];
}) {
  return (
    <div className="text-xs">
      <div className="mb-2 flex items-center gap-3">
        <h2 className="text-sm font-medium text-neutral-500">reactor</h2>
        {instance ? (
          <span className="font-mono text-neutral-600">
            instance {instance.instanceId.slice(0, 8)}…
          </span>
        ) : (
          <span className="italic text-neutral-500">
            (instance is created on the first invoke)
          </span>
        )}
        {instance && (
          <button
            className="ml-auto rounded border px-2 py-0.5 hover:bg-neutral-100"
            onClick={() => void onTeardown()}
          >
            tear down instance
          </button>
        )}
      </div>
      <div className="mb-3 flex flex-col gap-2">
        {(instance?.exports ?? []).map((exp) => (
          <ExportCallRow
            key={exp.name}
            exp={exp}
            disabled={disabled}
            onInvoke={onInvoke}
          />
        ))}
        {!instance && !disabled && (
          <p className="italic text-neutral-500">
            click a button below to instantiate the reactor and call an export.
            the centerpiece chapter starter exports <code>inc</code> and{" "}
            <code>get</code>.
          </p>
        )}
      </div>
      {instance && <MemoryStrip instanceId={instance.instanceId} />}
      {instance &&
        writablePreopens.map((guest) => (
          <PreopenViewer
            key={guest}
            instanceId={instance.instanceId}
            guest={guest}
            refreshKey={invokeLog.length}
          />
        ))}
      {invokeLog.length > 0 && (
        <div>
          <div className="text-neutral-500">
            invocation log ({invokeLog.length} call
            {invokeLog.length === 1 ? "" : "s"}) — state persists between calls
          </div>
          <ol className="max-h-64 overflow-auto rounded border bg-neutral-50 p-2 font-mono">
            {invokeLog.map((e, i) => (
              <li key={i} className="flex items-start gap-2">
                <span className="w-6 text-neutral-400">#{i + 1}</span>
                <span className="w-16">{e.name}()</span>
                {e.trapped ? (
                  <span className="text-red-700">trap: {e.trapped}</span>
                ) : (
                  <span className="text-green-700">
                    → [{(e.result ?? []).join(", ")}]
                  </span>
                )}
                {e.stdout && (
                  <span className="truncate text-blue-700">
                    stdout: {JSON.stringify(e.stdout)}
                  </span>
                )}
              </li>
            ))}
          </ol>
        </div>
      )}
    </div>
  );
}

function PreopenViewer({
  instanceId,
  guest,
  refreshKey,
}: {
  instanceId: string;
  guest: string;
  refreshKey: number;
}) {
  const [files, setFiles] = useState<Record<string, string>>({});
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        const r = await fetch(
          `/api/instance/${instanceId}/preopen?guest=${encodeURIComponent(guest)}`,
        );
        if (!r.ok) throw new Error(`${r.status}: ${await r.text()}`);
        const j = (await r.json()) as { files: Record<string, string> };
        if (!cancelled) setFiles(j.files ?? {});
      } catch (e) {
        if (!cancelled) setError((e as Error).message);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [instanceId, guest, refreshKey]);

  const names = Object.keys(files).sort();
  return (
    <div className="mt-3 rounded border bg-neutral-50 p-2 text-xs">
      <div className="mb-2 font-mono text-neutral-500">
        preopen <span className="font-semibold">{guest}</span> (after {refreshKey}{" "}
        call{refreshKey === 1 ? "" : "s"})
      </div>
      {error && <pre className="text-red-700">{error}</pre>}
      {names.length === 0 && !error && (
        <p className="italic text-neutral-500">(no files)</p>
      )}
      {names.map((name) => (
        <div key={name} className="mb-2">
          <div className="font-mono text-neutral-500">
            {name} ({files[name].length} bytes)
          </div>
          <pre className="whitespace-pre-wrap rounded border bg-white p-2 font-mono">
            {files[name]}
          </pre>
        </div>
      ))}
    </div>
  );
}

function MemoryStrip({ instanceId }: { instanceId: string }) {
  const [offset, setOffset] = useState<string>("0");
  const [length, setLength] = useState<string>("256");
  const [bytes, setBytes] = useState<Uint8Array | null>(null);
  const [totalSize, setTotalSize] = useState<number>(0);
  const [baseOffset, setBaseOffset] = useState<number>(0);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const read = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const url = `/api/instance/${instanceId}/memory?offset=${encodeURIComponent(offset)}&length=${encodeURIComponent(length)}`;
      const r = await fetch(url);
      if (!r.ok) throw new Error(`${r.status}: ${await r.text()}`);
      const j = (await r.json()) as {
        offset: number;
        length: number;
        totalSize: number;
        bytesB64: string;
      };
      // atob returns a binary string; convert to Uint8Array
      const bin = atob(j.bytesB64);
      const u8 = new Uint8Array(bin.length);
      for (let i = 0; i < bin.length; i++) u8[i] = bin.charCodeAt(i);
      setBytes(u8);
      setBaseOffset(j.offset);
      setTotalSize(j.totalSize);
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setLoading(false);
    }
  }, [instanceId, offset, length]);

  return (
    <div className="mt-3 rounded border bg-neutral-50 p-2 text-xs">
      <div className="mb-2 flex flex-wrap items-center gap-2">
        <span className="text-sm font-medium text-neutral-500">
          linear memory
        </span>
        {totalSize > 0 && (
          <span className="font-mono text-neutral-500">
            total: {totalSize.toLocaleString()} bytes
          </span>
        )}
        <label className="flex items-center gap-1">
          <span className="font-mono text-neutral-500">offset</span>
          <input
            type="number"
            className="w-24 rounded border px-1 py-0.5 font-mono"
            value={offset}
            onChange={(e) => setOffset(e.target.value)}
          />
        </label>
        <label className="flex items-center gap-1">
          <span className="font-mono text-neutral-500">length</span>
          <input
            type="number"
            className="w-20 rounded border px-1 py-0.5 font-mono"
            value={length}
            onChange={(e) => setLength(e.target.value)}
          />
        </label>
        <button
          className="rounded bg-blue-600 px-2 py-0.5 text-white disabled:opacity-50"
          onClick={() => void read()}
          disabled={loading}
        >
          {loading ? "reading…" : "read"}
        </button>
      </div>
      {error && (
        <pre className="whitespace-pre-wrap rounded border border-red-300 bg-red-50 p-2 text-red-900">
          {error}
        </pre>
      )}
      {bytes && <HexDump bytes={bytes} baseOffset={baseOffset} />}
      {!bytes && !error && (
        <p className="italic text-neutral-500">
          call an export that returns a pointer, then read from that offset.
        </p>
      )}
    </div>
  );
}

function HexDump({
  bytes,
  baseOffset,
}: {
  bytes: Uint8Array;
  baseOffset: number;
}) {
  const rows: { offset: number; hex: string[]; ascii: string }[] = [];
  for (let i = 0; i < bytes.length; i += 16) {
    const chunk = bytes.slice(i, i + 16);
    const hex = Array.from(chunk).map((b) =>
      b.toString(16).padStart(2, "0"),
    );
    let ascii = "";
    for (const b of chunk) {
      ascii += b >= 32 && b < 127 ? String.fromCharCode(b) : ".";
    }
    rows.push({ offset: baseOffset + i, hex, ascii });
  }
  return (
    <div className="overflow-auto max-h-64 rounded border bg-white p-2 font-mono">
      {rows.map((row, i) => (
        <div key={i} className="flex gap-3 whitespace-pre">
          <span className="text-neutral-400">
            {row.offset.toString(16).padStart(8, "0")}
          </span>
          <span className="flex-shrink-0">
            {row.hex
              .concat(Array(16 - row.hex.length).fill("  "))
              .map((h, j) => (
                <span key={j} className={j % 2 === 0 ? "mr-0.5" : "mr-2"}>
                  {h}
                </span>
              ))}
          </span>
          <span className="text-neutral-700">{row.ascii}</span>
        </div>
      ))}
    </div>
  );
}

function ExportCallRow({
  exp,
  disabled,
  onInvoke,
}: {
  exp: ExportInfo;
  disabled: boolean;
  onInvoke: (name: string, params?: number[]) => void | Promise<void>;
}) {
  const [values, setValues] = useState<string[]>(() => exp.params.map(() => "0"));

  const setAt = (i: number, v: string) =>
    setValues((prev) => prev.map((x, j) => (i === j ? v : x)));

  const encoded = (): number[] | undefined => {
    if (exp.params.length === 0) return undefined;
    return exp.params.map((type, i) => {
      const raw = values[i] ?? "0";
      if (type === "f32" || type === "f64") {
        // wazero expects the IEEE-754 bits in a uint64. Use a typed-array
        // punt for f64; approximate for f32 by casting through Float32.
        const f = Number(raw);
        if (type === "f32") {
          const buf = new ArrayBuffer(4);
          new Float32Array(buf)[0] = f;
          return new Uint32Array(buf)[0];
        }
        const buf = new ArrayBuffer(8);
        new Float64Array(buf)[0] = f;
        const u32 = new Uint32Array(buf);
        // Number is 53-bit; bits above 32 may lose precision but we're not
        // aiming for exact f64 round-tripping here.
        return u32[1] * 2 ** 32 + u32[0];
      }
      const n = Number(raw);
      return Number.isFinite(n) ? Math.trunc(n) : 0;
    });
  };

  const sig = `(${exp.params.join(", ") || "—"}) → (${exp.results.join(", ") || "—"})`;

  return (
    <div className="flex flex-wrap items-center gap-2">
      <button
        className="rounded border bg-white px-2 py-0.5 font-mono hover:bg-blue-50 disabled:opacity-50"
        disabled={disabled}
        onClick={() => void onInvoke(exp.name, encoded())}
      >
        {exp.name}()
      </button>
      {exp.params.map((type, i) => (
        <label
          key={i}
          className="flex items-center gap-1 text-[11px] text-neutral-500"
        >
          <span className="font-mono">p{i}:{type}</span>
          <input
            type="number"
            step={type === "f32" || type === "f64" ? "any" : "1"}
            className="w-16 rounded border px-1 py-0.5 font-mono"
            value={values[i] ?? "0"}
            onChange={(e) => setAt(i, e.target.value)}
          />
        </label>
      ))}
      <span className="text-[11px] text-neutral-400 font-mono">{sig}</span>
    </div>
  );
}

function PreopensEditor({
  preopens,
  onChange,
}: {
  preopens: Preopen[];
  onChange: (p: Preopen[]) => void;
}) {
  const addPreopen = () =>
    onChange([
      ...preopens,
      { guest: "/data", files: { "hello.txt": "world\n" } },
    ]);
  const updatePreopen = (i: number, p: Preopen) =>
    onChange(preopens.map((cur, j) => (i === j ? p : cur)));
  const removePreopen = (i: number) =>
    onChange(preopens.filter((_, j) => j !== i));

  return (
    <div className="mb-2 rounded border bg-neutral-50 p-2 text-xs">
      <div className="mb-1 flex items-center gap-2">
        <span className="text-neutral-500">preopens</span>
        <button
          className="rounded border px-2 py-0.5 hover:bg-neutral-100"
          onClick={addPreopen}
        >
          + add
        </button>
        {preopens.length === 0 && (
          <span className="italic text-neutral-400">
            (none — filesystem calls return ENOENT / denied)
          </span>
        )}
      </div>
      {preopens.map((p, i) => (
        <div key={i} className="mb-2 flex flex-col gap-1 border-l-2 border-neutral-300 pl-2">
          <div className="flex items-center gap-2">
            <span className="text-neutral-500">guest path</span>
            <input
              className="flex-1 rounded border px-1 py-0.5 font-mono"
              value={p.guest}
              onChange={(e) =>
                updatePreopen(i, { ...p, guest: e.target.value })
              }
            />
            <label className="flex items-center gap-1">
              <input
                type="checkbox"
                checked={p.readOnly ?? false}
                onChange={(e) =>
                  updatePreopen(i, { ...p, readOnly: e.target.checked })
                }
              />
              read-only
            </label>
            <button
              className="rounded border px-2 py-0.5 hover:bg-red-50"
              onClick={() => removePreopen(i)}
            >
              remove
            </button>
          </div>
          <PreopenFiles
            files={p.files}
            onChange={(files) => updatePreopen(i, { ...p, files })}
          />
        </div>
      ))}
    </div>
  );
}

function PreopenFiles({
  files,
  onChange,
}: {
  files: Record<string, string>;
  onChange: (f: Record<string, string>) => void;
}) {
  const entries = Object.entries(files);
  const addFile = () => {
    const name = `file${entries.length + 1}.txt`;
    onChange({ ...files, [name]: "" });
  };
  const updateFile = (oldName: string, nextName: string, contents: string) => {
    const next = { ...files };
    if (oldName !== nextName) delete next[oldName];
    next[nextName] = contents;
    onChange(next);
  };
  const removeFile = (name: string) => {
    const next = { ...files };
    delete next[name];
    onChange(next);
  };

  return (
    <div>
      <div className="mb-1 flex items-center gap-2">
        <span className="text-neutral-500">files</span>
        <button
          className="rounded border px-2 py-0.5 hover:bg-neutral-100"
          onClick={addFile}
        >
          + file
        </button>
      </div>
      {entries.map(([name, contents]) => (
        <div key={name} className="mb-1 grid grid-cols-[160px_1fr_auto] gap-1">
          <input
            className="rounded border px-1 py-0.5 font-mono"
            value={name}
            onChange={(e) => updateFile(name, e.target.value, contents)}
          />
          <textarea
            className="h-16 resize-none rounded border px-1 py-0.5 font-mono"
            value={contents}
            onChange={(e) => updateFile(name, name, e.target.value)}
          />
          <button
            className="rounded border px-2 py-0.5 hover:bg-red-50"
            onClick={() => removeFile(name)}
          >
            ×
          </button>
        </div>
      ))}
    </div>
  );
}

function formatBytes(n: number): string {
  if (n === 0) return "0 B";
  const units = ["B", "KB", "MB", "GB"];
  const i = Math.min(units.length - 1, Math.floor(Math.log2(n) / 10));
  return `${(n / Math.pow(1024, i)).toFixed(i === 0 ? 0 : 2)} ${units[i]}`;
}
