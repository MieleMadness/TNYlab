import { useCallback, useEffect, useRef, useState } from "react"
import { pb } from "./api"
import type { CameraCatalog } from "./camera-media"

/** Catalog requests contain names and permissions only; opening the home page never starts video. */
export function useCameras() {
	const [catalog, setCatalog] = useState<CameraCatalog | null>(null)
	const [loading, setLoading] = useState(true)
	const [error, setError] = useState(false)
	const request = useRef<AbortController | null>(null)

	const reload = useCallback(async () => {
		request.current?.abort()
		const controller = new AbortController()
		request.current = controller
		setLoading(true)
		setError(false)
		try {
			const result = await pb.send<CameraCatalog>("/api/beszel/cameras", {
				signal: controller.signal,
				requestKey: null,
			})
			if (!controller.signal.aborted) setCatalog(result)
		} catch {
			if (!controller.signal.aborted) {
				setCatalog(null)
				setError(true)
			}
		} finally {
			if (!controller.signal.aborted) setLoading(false)
		}
	}, [])

	useEffect(() => {
		reload()
		let userId = pb.authStore.record?.id
		const unsubscribe = pb.authStore.onChange(() => {
			if (pb.authStore.isValid && userId === pb.authStore.record?.id) return
			userId = pb.authStore.record?.id
			request.current?.abort()
			setCatalog(null)
			if (pb.authStore.isValid) reload()
			else setLoading(false)
		})
		return () => {
			request.current?.abort()
			unsubscribe()
		}
	}, [reload])

	return { catalog, loading, error, reload }
}
