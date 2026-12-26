import { readFileSync, readdirSync } from "node:fs"
import { join, resolve } from "node:path"
import type { Plugin } from "vite"

const read = (file: string) => readFileSync(file, "utf8").trimEnd()
const section = (name: string, body: string) => "\n===== " + name + " =====\n\n" + body + "\n"

// These npm tarballs omit the license. Use the full text at the published
// gitHead or its verified equivalent. New versions require a fresh review.
const fallback: Record<string, string> = {
	"@radix-ui/number@1.1.1": "radix.txt",
	"@radix-ui/react-compose-refs@1.1.2": "radix.txt",
	"@radix-ui/react-context@1.1.2": "radix.txt",
	"@radix-ui/react-direction@1.1.1": "radix.txt",
	"@radix-ui/react-id@1.1.1": "radix.txt",
	"@radix-ui/react-use-callback-ref@1.1.1": "radix.txt",
	"@radix-ui/react-use-escape-keydown@1.1.1": "radix.txt",
	"@radix-ui/react-use-layout-effect@1.1.1": "radix.txt",
	"@radix-ui/react-use-previous@1.1.1": "radix.txt",
	"@radix-ui/react-use-size@1.1.1": "radix.txt",
	"input-otp@1.4.2": "input-otp.txt",
	"react-remove-scroll-bar@2.3.8": "react-remove-scroll-bar.txt",
}

// Resolve the package instance used in each emitted chunk, including nested
// installations. CSS imports are transformed by Tailwind before chunking.
export function notices(): Plugin {
	return {
		name: "tnylab-notices",
		apply: "build",
		generateBundle(_, bundle) {
			const packages = new Set<string>()
			for (const chunk of Object.values(bundle)) {
				if (chunk.type !== "chunk") continue
				for (const [id, info] of Object.entries(chunk.modules)) {
					if (!info.renderedLength) continue
					// Vite injects runtime helpers under virtual module IDs, so they
					// do not pass through the node_modules path matcher below.
					if (id.replace(/^\0/, "").startsWith("vite/")) {
						packages.add(resolve("node_modules", "vite"))
					}
					const dir = id
						.replace(/^\0/, "")
						.replaceAll("\\", "/")
						.match(/^(.+\/node_modules\/(?:@[^/]+\/)?[^/?]+)/)
					if (dir) packages.add(resolve(dir[1]))
				}
			}
			if (!packages.size) this.error("No bundled packages found")
			for (const [, name] of read("src/index.css").matchAll(/@import\s+["']([\w@/-]+)["']/g)) {
				packages.add(resolve("node_modules", name))
			}
			const missing = []
			const entries = []
			for (const dir of packages) {
				const { name, version } = JSON.parse(read(join(dir, "package.json")))
				const key = name + "@" + version
				const files = readdirSync(dir).filter((file) =>
					/^(licen[cs]e|notices?|copying|copyright|authors)([.-]|$)/i.test(file)
				)
				const texts = files.sort().map((file) => read(join(dir, file)))
				if (!files.some((file) => /^(licen[cs]e|copying)/i.test(file))) {
					if (fallback[key]) texts.push(read(join("package-notices", fallback[key])))
					else missing.push(key)
				}
				if (name === "@shikijs/engine-oniguruma") {
					if (version !== "3.13.0") this.error("Review the updated embedded Oniguruma binary")
					texts.push(read("package-notices/oniguruma.txt"))
				}
				if (!name || !version || !texts.join("").trim()) missing.push(key)
				entries.push(section(key, texts.join("\n\n")))
			}
			if (missing.length) this.error("Missing package license text for " + missing.sort().join(", "))
			const root = resolve("../..")
			const files = ["LICENSE", "THIRD-PARTY-NOTICES.md"]
			// Only embed the license texts explicitly linked in the tracked index.
			const assets = new Set<string>()
			for (const match of read(join(root, "THIRD-PARTY-NOTICES.md")).matchAll(
				/\((licenses\/assets\/[\w.-]+\.txt)\)/g
			)) {
				assets.add(match[1])
			}
			if (!assets.size) this.error("Missing bundled asset notices")
			files.push(...assets)
			const source =
				files
					.sort()
					.map((file) => section(file, read(join(root, file))))
					.join("") + entries.sort().join("")
			this.emitFile({ type: "asset", fileName: "static/notices.txt", source })
		},
	}
}
