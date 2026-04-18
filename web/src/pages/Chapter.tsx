import { Link, useParams } from "react-router-dom";

export function Chapter() {
  const { slug } = useParams();
  return (
    <main className="mx-auto max-w-5xl p-8">
      <Link to="/" className="text-sm text-blue-600 underline">
        &larr; Table of contents
      </Link>
      <h1 className="mt-2 text-2xl font-semibold">Chapter: {slug}</h1>
      <p className="mt-4 text-neutral-600">
        Placeholder. Phase 1 wires in the compile service; Phase 2 wires in
        wazero. Once those land this page becomes the four-pane layout:
      </p>
      <ol className="mt-3 list-decimal pl-6 text-neutral-600 space-y-1">
        <li>Go source (Monaco)</li>
        <li>Compiled module structure (inspector)</li>
        <li>Host/runtime view (capability toggles)</li>
        <li>Observable behavior (timeline + stdio)</li>
      </ol>
    </main>
  );
}
