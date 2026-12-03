interface Env {
  BACKEND_ORIGIN?: string;
}

const DEFAULT_BACKEND = "https://remainwith-backend.resonant-uncharted28.workers.dev";

export const onRequest: PagesFunction<Env> = async (context) => {
  const incoming = new URL(context.request.url);
  const backendOrigin = (context.env.BACKEND_ORIGIN || DEFAULT_BACKEND).replace(/\/$/, "");
  const upstream = new URL(incoming.pathname + incoming.search, backendOrigin);

  const headers = new Headers(context.request.headers);
  headers.set("X-Forwarded-Host", incoming.host);
  headers.set("X-Forwarded-Proto", incoming.protocol.replace(":", ""));

  const init: RequestInit = {
    method: context.request.method,
    headers,
    redirect: "manual",
  };

  if (context.request.method !== "GET" && context.request.method !== "HEAD") {
    init.body = context.request.body;
  }

  return fetch(new Request(upstream.toString(), init));
};
