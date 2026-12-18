// Copies the built SPA into the Go server's embed directory so `go build`
// produces a single binary that serves the web UI.
import { cpSync, existsSync, mkdirSync, readdirSync, rmSync } from "node:fs"
import { dirname, join, resolve } from "node:path"
import { fileURLToPath } from "node:url"

const webRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..")
const src = join(webRoot, "build", "client")
const dest = resolve(webRoot, "..", "server", "internal", "web", "dist")

if (!existsSync(join(src, "index.html"))) {
  console.error(`No build found at ${src}; run \`react-router build\` first.`)
  process.exit(1)
}

mkdirSync(dest, { recursive: true })
for (const entry of readdirSync(dest)) {
  if (entry !== ".gitkeep")
    rmSync(join(dest, entry), { recursive: true, force: true })
}
cpSync(src, dest, { recursive: true })
console.log(`Copied ${src} -> ${dest}`)
