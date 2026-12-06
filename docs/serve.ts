import { serve } from "bun";
import { extname, resolve, sep } from "node:path";
const port = Number(process.env.DOCS_PORT ?? 4173);
const root = resolve(new URL("./_site/", import.meta.url).pathname);
const types = {
  ".css": "text/css; charset=utf-8",
  ".html": "text/html; charset=utf-8",
  ".js": "text/javascript; charset=utf-8",
  ".woff2": "font/woff2",
};

serve({
  port,
  async fetch(request) {
    const pathname = decodeURIComponent(new URL(request.url).pathname);
    const target = resolve(root, `.${pathname === "/" ? "/index.html" : pathname}`);
    if (target !== root && !target.startsWith(root + sep)) {
      return new Response("Forbidden", { status: 403 });
    }
    const file = Bun.file(target);
    if (!(await file.exists())) return new Response("Not found", { status: 404 });
    return new Response(file, {
      headers: { "content-type": types[extname(target)] ?? "application/octet-stream" },
    });
  },
});

console.log(`Serving ${root} at http://localhost:${port}`);
