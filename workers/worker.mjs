// Re-export the generated Go/WASM worker entrypoint.
// Generated file: ./build/worker.mjs (created by workers-assets-gen + build)
export { default } from "./build/worker.mjs";

// Minimal Durable Object used by Phase 1 PoC.
// This is a TypeScript/JS adapter by necessity of workers-go DO pattern.
export class Counter {
  constructor(state, env) {
    this.state = state;
    this.env = env;
  }

  async fetch(request) {
    const url = new URL(request.url);
    let value = (await this.state.storage.get("value")) || 0;

    switch (url.pathname) {
      case "/increment":
        value = Number(value) + 1;
        break;
      case "/decrement":
        value = Number(value) - 1;
        break;
      case "/":
        break;
      default:
        return new Response("Not found", { status: 404 });
    }

    await this.state.storage.put("value", value);
    return new Response(String(value), {
      status: 200,
      headers: { "content-type": "text/plain; charset=utf-8" },
    });
  }
}
