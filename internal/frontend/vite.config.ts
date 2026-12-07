import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import path from "path";
import { tanstackRouter } from "@tanstack/router-plugin/vite";
import basicSsl from "@vitejs/plugin-basic-ssl";
import type { Plugin } from "vite";

// The editors only use yaml, json and plaintext. These language services would add about 9 MB of workers to the grendeld binary; their syntax highlighting is registered elsewhere and stays.
const unusedMonacoLanguageServices =
  /\/monaco-editor\/esm\/vs\/languages\/features\/(css|html|typescript)\/register\.js$/;

function dropUnusedMonacoLanguageServices(): Plugin {
  return {
    name: "drop-unused-monaco-language-services",
    enforce: "pre",
    load(id) {
      if (unusedMonacoLanguageServices.test(id)) return "export {};";
    },
  };
}

// https://vite.dev/config/
export default defineConfig(() => {
  return {
    plugins: [
      tanstackRouter({ target: "react", autoCodeSplitting: true }),
      react(),
      basicSsl(),
      dropUnusedMonacoLanguageServices(),
    ],
    resolve: {
      alias: {
        "@": path.resolve(__dirname, "./src"),
      },
    },
    server: {
      proxy: {
        "/v1": {
          target: "https://127.0.0.1:8080",
          secure: false,
          ws: true,
        },
      },
    },
    base: "/ui/",
    build: {
      // The directory grendeld embeds sits outside the Vite root, so emptying it has to be asked for. Only ui/ is cleared, which leaves the committed .gitkeep beside it
      outDir: "../api/build/ui",
      emptyOutDir: true,
      // routes are split, so this only guards the entry chunk; a vendor chunk was measured and made the first load larger
      chunkSizeWarningLimit: 700,
    },
  };
});
