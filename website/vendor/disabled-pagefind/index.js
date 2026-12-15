// Starlight imports Pagefind at startup even with pagefind: false. Fail the build
// if a configuration change tries to invoke it instead of our docsSearch hook.
export function createIndex() {
  throw new Error('Pagefind is disabled. Use the OptiPod MiniSearch integration in astro.config.ts.');
}

// Starlight always calls close() in its finally block, even if createIndex throws.
export function close() {
  // No native process was started.
}
