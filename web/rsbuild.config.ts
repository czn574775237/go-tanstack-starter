import { readFile, writeFile } from "node:fs/promises";
import { resolve } from "node:path";
import { defineConfig, type RsbuildPlugin } from "@rsbuild/core";
import { pluginReact } from "@rsbuild/plugin-react";
import { tanstackStart } from "@tanstack/react-start/plugin/rsbuild";

/** Start emits absolute /assets/* links; Go serves the shell at any route, so make them relative. */
function relativeShellAssets(): RsbuildPlugin {
  return {
    name: "relative-shell-assets",
    setup(api) {
      api.onAfterBuild(async () => {
        const shell = resolve("dist/client/_shell.html");
        const html = await readFile(shell, "utf8");
        await writeFile(
          shell,
          html.replace(
            /(<link\b[^>]*\bhref|<script\b[^>]*\bsrc)="\//g,
            '$1="./',
          ),
        );
      });
    },
  };
}

export default defineConfig({
  plugins: [
    pluginReact(),
    tanstackStart({ spa: { enabled: true } }),
    relativeShellAssets(),
  ],
  server: { port: 3000 },
});
