import { defineConfig } from "vite";
import tailwindcss from "@tailwindcss/vite";

export default defineConfig({
  plugins: [tailwindcss()],
  build: {
    outDir: "../internal/webui/dist",
    emptyOutDir: true,
    modulePreload: false,
    rolldownOptions: {
      onwarn(warn, report) {
        if (
          warn.code !== "MODULE_LEVEL_DIRECTIVE" ||
          !warn.message.includes("use client")
        )
          report(warn);
      },
      output: {
        codeSplitting: false,
        entryFileNames: "lore.js",
        assetFileNames: "lore.[ext]",
      },
    },
  },
});
