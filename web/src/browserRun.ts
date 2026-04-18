// browserRun instantiates a GOOS=js wasm binary directly in the browser
// via the Go-bundled wasm_exec.js shim, mirroring the event shape emitted
// by the wazero-backed /api/run/stream endpoint. The pedagogical point of
// Ch. 3.2 is that the same Go source can target either host, and the
// module's relationship to its host is observably different — so the
// frontend renders the same <Timeline> over events that come from two
// radically different execution paths.

export type BrowserEvent =
  | {
      kind:
        | "instantiate_start"
        | "instantiate_ok"
        | "start_call"
        | "stdout"
        | "stderr"
        | "exit"
        | "trap";
      offsetMs: number;
      payload?: Record<string, unknown>;
    };

export type BrowserDoneFrame = {
  kind: "done";
  stdout: string;
  stderr: string;
  exitCode: number;
  trapped: string;
};

let wasmExecLoaded: Promise<void> | null = null;

function ensureWasmExec(): Promise<void> {
  if (wasmExecLoaded) return wasmExecLoaded;
  if (typeof (window as unknown as { Go?: unknown }).Go === "function") {
    wasmExecLoaded = Promise.resolve();
    return wasmExecLoaded;
  }
  wasmExecLoaded = new Promise((resolve, reject) => {
    const script = document.createElement("script");
    script.src = "/assets/wasm_exec.js";
    script.onload = () => resolve();
    script.onerror = () =>
      reject(new Error("failed to load /assets/wasm_exec.js"));
    document.head.appendChild(script);
  });
  return wasmExecLoaded;
}

type GoShim = {
  importObject: WebAssembly.Imports;
  run(inst: WebAssembly.Instance): Promise<void>;
};

export async function browserRunWasm(
  wasmId: string,
  onEvent: (ev: BrowserEvent) => void,
): Promise<BrowserDoneFrame> {
  await ensureWasmExec();

  const start = performance.now();
  const offset = () => Math.round(performance.now() - start);

  onEvent({ kind: "instantiate_start", offsetMs: offset() });

  const res = await fetch(`/api/wasm/${wasmId}`);
  if (!res.ok) {
    throw new Error(`fetch wasm: ${res.status}`);
  }
  const bytes = await res.arrayBuffer();

  const GoCtor = (
    window as unknown as { Go: new () => GoShim }
  ).Go;
  const go = new GoCtor();
  const { instance } = await WebAssembly.instantiate(bytes, go.importObject);
  onEvent({ kind: "instantiate_ok", offsetMs: offset() });

  // Capture console.log / console.error for the duration of the run. The
  // wasm_exec.js shim routes Go's fmt.Println output through console.log,
  // and runtime panics through console.error.
  let stdoutBuf = "";
  let stderrBuf = "";
  const origLog = console.log;
  const origErr = console.error;
  console.log = (...args: unknown[]) => {
    const chunk = args.map((a) => String(a)).join(" ") + "\n";
    stdoutBuf += chunk;
    onEvent({
      kind: "stdout",
      offsetMs: offset(),
      payload: { chunk },
    });
    origLog.apply(console, args);
  };
  console.error = (...args: unknown[]) => {
    const chunk = args.map((a) => String(a)).join(" ") + "\n";
    stderrBuf += chunk;
    onEvent({
      kind: "stderr",
      offsetMs: offset(),
      payload: { chunk },
    });
    origErr.apply(console, args);
  };

  onEvent({ kind: "start_call", offsetMs: offset() });
  let trapped = "";
  let exitCode = 0;
  try {
    await go.run(instance);
    onEvent({
      kind: "exit",
      offsetMs: offset(),
      payload: { code: 0 },
    });
  } catch (e) {
    trapped = (e as Error).message;
    exitCode = 1;
    onEvent({
      kind: "trap",
      offsetMs: offset(),
      payload: { reason: trapped },
    });
  } finally {
    console.log = origLog;
    console.error = origErr;
  }

  return {
    kind: "done",
    stdout: stdoutBuf,
    stderr: stderrBuf,
    exitCode,
    trapped,
  };
}
