import path from "node:path";
import { fileURLToPath } from "node:url";

const __dirname = path.dirname(fileURLToPath(import.meta.url));

const isStaticExport =
  process.env.NEXT_EXPORT === "1" || process.env.CF_PAGES === "1";

/** @type {import('next').NextConfig} */
const nextConfig = {
  output: isStaticExport ? "export" : "standalone",
  ...(isStaticExport
    ? { images: { unoptimized: true } }
    : { outputFileTracingRoot: path.join(__dirname, "../../") }),
  transpilePackages: [
    "@qel/core",
    "@qel/design-system",
    "@qel/visual-stream",
    "@qel/thought-graph",
  ],
};

export default nextConfig;
