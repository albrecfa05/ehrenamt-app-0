import { defineConfig } from "@hey-api/openapi-ts";

export default defineConfig({
  input: "../backend/api/openapi.yaml",
  output: { path: "src/api/gen" },
  plugins: ["@hey-api/client-fetch", "@hey-api/typescript", "@hey-api/sdk", "@tanstack/react-query"],
});
