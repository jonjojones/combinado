import { defineConfig } from "orval";

export default defineConfig({
  agreements: {
    input: "../../api/openapi.yaml",
    output: { target: "./src/api.gen.ts", client: "fetch", mode: "single" },
  },
});
