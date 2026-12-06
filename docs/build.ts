import { cp, mkdir, rm } from "node:fs/promises";
import { join } from "node:path";

const source = new URL("./", import.meta.url).pathname;
const output = join(source, "_site");

await rm(output, { recursive: true, force: true });
await mkdir(output, { recursive: true });

for (const name of ["index.html", "styles.css", "main.js"]) {
  await cp(join(source, name), join(output, name));
}
await cp(join(source, "fonts"), join(output, "fonts"), { recursive: true });

console.log(`Built static site at ${output}`);
