import { describe, expect, test } from "bun:test"
import { observeCameraLifecycle } from "../src/lib/camera-lifecycle"

class Page extends EventTarget {
	hidden = false
	setHidden(hidden: boolean) {
		this.hidden = hidden
		this.dispatchEvent(new Event("visibilitychange"))
	}
}

class Auth {
	isValid = true
	record: { id: string } | null = { id: "user-one" }
	listeners = new Set<() => void>()
	onChange(callback: () => void) {
		this.listeners.add(callback)
		return () => {
			this.listeners.delete(callback)
		}
	}
	emit() {
		for (const callback of this.listeners) callback()
	}
}

class Observer {
	static latest: Observer
	callback: (entries: { isIntersecting: boolean }[]) => void
	disconnected = false
	constructor(callback: (entries: { isIntersecting: boolean }[]) => void) {
		Observer.latest = this
		this.callback = callback
	}
	observe() {}
	disconnect() {
		this.disconnected = true
	}
	emit(visible: boolean) {
		this.callback([{ isIntersecting: visible }])
	}
}

function fixture(useObserver = true) {
	const page = new Page()
	const auth = new Auth()
	const pageVisible: boolean[] = []
	const inView: boolean[] = []
	let identityChanges = 0
	const dispose = observeCameraLifecycle(
		{} as Element,
		auth,
		{
			onPageVisible: (value) => pageVisible.push(value),
			onInView: (value) => inView.push(value),
			onIdentityChanged: () => {
				identityChanges++
			},
		},
		{
			page,
			Observer: useObserver ? (Observer as unknown as typeof IntersectionObserver) : undefined,
		}
	)
	return { page, auth, pageVisible, inView, dispose, identityChanges: () => identityChanges }
}

describe("camera visibility and account lifecycle", () => {
	test("notifies hidden/foreground transitions and offscreen tiles independently", () => {
		const f = fixture()
		expect(f.pageVisible).toEqual([true])
		Observer.latest.emit(true)
		f.page.setHidden(true)
		f.page.setHidden(false)
		Observer.latest.emit(false)
		expect(f.pageVisible).toEqual([true, false, true])
		expect(f.inView).toEqual([true, false])
		f.dispose()
	})

	test("preserves playback on session refresh but pauses for logout and account switch", () => {
		const f = fixture()
		f.auth.emit()
		expect(f.identityChanges()).toBe(0)
		f.auth.record = { id: "user-two" }
		f.auth.emit()
		expect(f.identityChanges()).toBe(1)
		f.auth.isValid = false
		f.auth.record = null
		f.auth.emit()
		expect(f.identityChanges()).toBe(2)
		f.dispose()
	})

	test("unmount removes subscriptions and ignores late observer callbacks", () => {
		const f = fixture()
		const observer = Observer.latest
		f.dispose()
		f.page.setHidden(true)
		f.auth.isValid = false
		f.auth.emit()
		observer.emit(true)
		expect(f.pageVisible).toEqual([true])
		expect(f.inView).toEqual([])
		expect(f.identityChanges()).toBe(0)
		expect(f.auth.listeners.size).toBe(0)
		expect(observer.disconnected).toBe(true)
	})

	test("an older browser without intersection observers still honors page visibility", () => {
		const f = fixture(false)
		expect(f.inView).toEqual([true])
		f.page.setHidden(true)
		expect(f.pageVisible.at(-1)).toBe(false)
		f.dispose()
	})
})
