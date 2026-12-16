// Mock toggle. Public env var injected at build time (must have the NEXT_PUBLIC_ prefix to be readable in the browser).
// On Vercel, setting NEXT_PUBLIC_MOCK=1 runs the entire site in mock mode without a backend.
export const MOCK = process.env.NEXT_PUBLIC_MOCK === "1";
