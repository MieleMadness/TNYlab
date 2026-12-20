interface CameraAuthStore {
	isValid: boolean
	record: { id: string } | null
	onChange: (callback: () => void) => () => void
}

interface CameraLifecycleCallbacks {
	onPageVisible: (visible: boolean) => void
	onInView: (visible: boolean) => void
	onIdentityChanged: () => void
}

interface CameraLifecycleEnvironment {
	page: Pick<Document, "hidden" | "addEventListener" | "removeEventListener">
	Observer?: typeof IntersectionObserver
}

/** Registers the actual browser/auth events that suspend a camera tile. No stream is started here. */
export function observeCameraLifecycle(
	element: Element | null,
	auth: CameraAuthStore,
	callbacks: CameraLifecycleCallbacks,
	environment: CameraLifecycleEnvironment = { page: document, Observer: globalThis.IntersectionObserver }
): () => void {
	const { page, Observer } = environment
	let disposed = false
	const onVisibility = () => {
		if (!disposed) callbacks.onPageVisible(!page.hidden)
	}
	page.addEventListener("visibilitychange", onVisibility)
	onVisibility()
	const userId = auth.record?.id
	const unsubscribe = auth.onChange(() => {
		if (!disposed && (!auth.isValid || auth.record?.id !== userId)) callbacks.onIdentityChanged()
	})
	let observer: IntersectionObserver | undefined
	if (Observer && element) {
		observer = new Observer(
			([entry]) => {
				if (!disposed && entry) callbacks.onInView(entry.isIntersecting)
			},
			{ threshold: 0.01 }
		)
		observer.observe(element)
	} else {
		callbacks.onInView(true)
	}
	return () => {
		disposed = true
		page.removeEventListener("visibilitychange", onVisibility)
		observer?.disconnect()
		unsubscribe()
	}
}
