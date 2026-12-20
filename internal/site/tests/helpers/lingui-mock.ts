import { mock } from "bun:test"

// Bun does not run Lingui's build-time macro transform. Keep one complete shim
// for these unit tests: per-file partial mocks share a module registry and can
// leave later imports without an export, depending on which test loads first.
mock.module("@lingui/core/macro", () => ({
	t: (value: string | TemplateStringsArray | { message: string }) =>
		typeof value === "string" ? value : "message" in value ? value.message : (value[0] ?? ""),
	plural: (_count: number, forms: { other?: string }) => forms.other ?? "",
}))
