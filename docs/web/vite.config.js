import { defineConfig } from "vite";

// Bundles the scripts of the documentation site into docs/assets/web, where mkdocs.yml picks them up.
export default defineConfig({
  // The site lives below a path, and the chunks load each other relative to themselves.
  base: "./",
  build: {
    outDir: "../assets/web",
    emptyOutDir: true,
    // Mermaid loads its parts on demand, and some of them are large.
    chunkSizeWarningLimit: 2000,
    // The licences of everything that is bundled. Not .md: MkDocs would make it a page.
    license: { fileName: "licenses.txt" },
    rollupOptions: {
      input: "src/site.js",
      output: {
        // mkdocs.yml names these two; the chunks carry a hash.
        entryFileNames: "site.js",
        assetFileNames: "[name][extname]",
        chunkFileNames: "chunks/[name]-[hash].js",
      },
    },
  },
});
