import { fileURLToPath } from "node:url";

// Static export: `NEXT_EXPORT=1 next build` outputs a pure static directory to web/out, which can be dropped
// directly into the nginx web root. In development (next dev), omit this variable to keep the /api reverse proxy and HMR.
const isExport = process.env.NEXT_EXPORT === "1";
// Vercel demo: the entire site uses mock data with no backend, so no /api reverse proxy is needed.
const isMock = process.env.NEXT_PUBLIC_MOCK === "1";

/** @type {import('next').NextConfig} */
const nextConfig = {
  // Prevent parent directory lockfiles from affecting root directory inference and asset path generation.
  turbopack: { root: fileURLToPath(new URL(".", import.meta.url)) },
  reactCompiler: true,
  // Allow accessing dev assets (HMR) from LAN IP addresses; add or remove as needed.
  // During dev, allow any IPv4 origin to access /_next/* and HMR (unaffected by LAN IP changes).
  // Note: Next forbids bare "*" for security, so segmented wildcards are required; "*.*.*.*" matches any IPv4 address.
  allowedDevOrigins: ["*.*.*.*"],
  compiler: {
    removeConsole: process.env.NODE_ENV === "production",
  },
  ...(isExport
    ? {
        // Pure static export: no Node runtime; unoptimized images; each route outputs <route>/index.html.
        output: "export",
        images: { unoptimized: true },
        trailingSlash: true,
      }
    : isMock
      ? {
          // Vercel mock demo: no backend, so no /api reverse proxy needed.
          images: { unoptimized: true },
        }
      : {
          // Development: reverse proxy /api/* to the Go backend (default :8787, overridable via AUTOPENTEST_API).
          async rewrites() {
            const backend = process.env.AUTOPENTEST_API ?? "http://localhost:8787";
            return [{ source: "/api/:path*", destination: `${backend}/api/:path*` }];
          },
        }),
};

export default nextConfig;
