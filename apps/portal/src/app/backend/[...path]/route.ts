type Context = { params: Promise<{ path: string[] }> };

async function forward(request: Request, { params }: Context) {
  const { path } = await params;
  if (!["auth", "organizations"].includes(path[0]) || !path.every(part => /^[a-zA-Z0-9_-]+$/.test(part))) {
    return new Response("Not found", { status: 404 });
  }
  const headers = new Headers();
  for (const name of ["cookie", "content-type", "origin"]) {
    const value = request.headers.get(name);
    if (value) headers.set(name, value);
  }
  const body = request.method === "GET" ? undefined : await request.arrayBuffer();
  if (body && body.byteLength > 16 * 1024) return new Response("Request too large", { status: 413 });
  try {
    const base = process.env.API_INTERNAL_URL ?? "http://127.0.0.1:8083";
    const upstream = await fetch(base + "/" + path.join("/") + new URL(request.url).search, {
      method: request.method, headers, body, cache: "no-store", redirect: "manual",
    });
    const responseHeaders = new Headers({ "Cache-Control": "no-store" });
    for (const name of ["content-type", "set-cookie"]) {
      const value = upstream.headers.get(name);
      if (value) responseHeaders.set(name, value);
    }
    return new Response(upstream.body, { status: upstream.status, headers: responseHeaders });
  } catch {
    return new Response("Authentication service unavailable", { status: 503 });
  }
}

export { forward as GET, forward as POST, forward as PATCH, forward as PUT, forward as DELETE };
