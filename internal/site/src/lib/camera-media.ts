/** Browser-side camera transport. No DVR URLs or long-lived credentials enter this module. */
export type CameraQuality = "preview" | "main"
export type CameraStatus = "connecting" | "live" | "reconnecting" | "unsupported" | "source-error" | "error"

export interface CameraInfo {
	id: string
	name: string
	location: string
	hasMainStream: boolean
}

export interface CameraCatalog {
	enabled: boolean
	cameras: CameraInfo[]
}

export const cameraCodecs = ["avc1.640029", "avc1.64002A", "avc1.640033", "avc1.4D4028", "avc1.42E01E"]

export function supportedCameraCodecs(supported: (mime: string) => boolean): string {
	return cameraCodecs.filter((codec) => supported(`video/mp4; codecs="${codec}"`)).join(",")
}

export function cameraRetryDelay(attempt: number): number {
	return Math.min(30_000, 2_000 * 2 ** Math.min(Math.max(attempt, 0), 4))
}

/** A slow decoder must not grow an unbounded queue or drop arbitrary MP4 fragments. */
export class CameraFragmentQueue {
	private fragments: ArrayBuffer[] = []
	private bytes = 0
	readonly maxBytes: number

	constructor(maxBytes = 8 * 1024 * 1024) {
		this.maxBytes = maxBytes
	}

	get byteLength() {
		return this.bytes
	}

	push(fragment: ArrayBuffer): boolean {
		if (fragment.byteLength > this.maxBytes - this.bytes) return false
		if (fragment.byteLength) {
			this.fragments.push(fragment)
			this.bytes += fragment.byteLength
		}
		return true
	}

	peek(): ArrayBuffer | undefined {
		return this.fragments[0]
	}

	shift() {
		const fragment = this.fragments.shift()
		if (fragment) this.bytes -= fragment.byteLength
		return fragment
	}

	clear() {
		this.fragments = []
		this.bytes = 0
	}
}

type MediaSourceWindow = Window & { ManagedMediaSource?: typeof MediaSource }

export function cameraMediaSource(): typeof MediaSource | undefined {
	if (typeof window === "undefined") return undefined
	return (window as MediaSourceWindow).ManagedMediaSource || window.MediaSource
}

/** The URL must be the current application's ticketed camera endpoint. */
interface CameraPlayerOptions {
	getURL: (signal: AbortSignal) => Promise<string>
	onStatus: (status: CameraStatus) => void
}

/**
 * Plays go2rtc's MSE WebSocket protocol through TNYlab's restricted relay.
 * Cleanup aborts a pending ticket request as well as an established stream.
 * Protocol reference: AlexxIT/go2rtc v1.11.0, internal/mp4/ws.go.
 */
export function playCamera(video: HTMLVideoElement, options: CameraPlayerOptions): () => void {
	const MediaSourceClass = cameraMediaSource()
	if (!MediaSourceClass) {
		options.onStatus("unsupported")
		return () => {}
	}
	const codecs = supportedCameraCodecs((mime) => MediaSourceClass.isTypeSupported(mime))
	if (!codecs) {
		options.onStatus("unsupported")
		return () => {}
	}

	let disposed = false
	let retries = 0
	let retryTimer: ReturnType<typeof setTimeout> | undefined
	let stopSession = () => {}

	function connect() {
		if (disposed || !MediaSourceClass) return
		options.onStatus(retries ? "reconnecting" : "connecting")
		const request = new AbortController()
		const queue = new CameraFragmentQueue()
		const media = new MediaSourceClass()
		let socket: WebSocket | undefined
		let buffer: SourceBuffer | undefined
		let objectURL: string | undefined
		let stopped = false
		let decoded = false
		const startedAt = Date.now()
		let firstFrameAt = 0
		let lastData = Date.now()
		let lastFrame = Date.now()
		let lastTime = -1
		let watchdog: ReturnType<typeof setInterval> | undefined

		function active() {
			return !disposed && !stopped
		}

		function stop() {
			if (stopped) return
			stopped = true
			request.abort()
			clearInterval(watchdog)
			media.removeEventListener("sourceopen", open)
			video.removeEventListener("timeupdate", frame)
			video.removeEventListener("playing", frame)
			video.removeEventListener("error", brokenVideo)
			if (socket) {
				socket.onopen = null
				socket.onmessage = null
				socket.onclose = null
				socket.onerror = null
				socket.close()
			}
			if (buffer) {
				buffer.removeEventListener("updateend", pump)
				buffer.removeEventListener("error", brokenVideo)
				if (media.readyState === "open") {
					try {
						buffer.abort()
						media.removeSourceBuffer(buffer)
					} catch {
						// The browser may have already detached a failed decoder.
					}
				}
			}
			queue.clear()
			video.pause()
			video.removeAttribute("src")
			video.srcObject = null
			video.load()
			if (objectURL) URL.revokeObjectURL(objectURL)
		}

		function fail(terminal = false, status: CameraStatus = "error") {
			if (!active()) return
			stop()
			if (terminal) {
				options.onStatus(status)
				return
			}
			options.onStatus("reconnecting")
			retryTimer = setTimeout(connect, cameraRetryDelay(retries++))
		}

		function frame() {
			if (!active() || video.readyState < 2 || !video.videoWidth || video.currentTime === lastTime) return
			lastTime = video.currentTime
			lastFrame = Date.now()
			if (!decoded) {
				decoded = true
				firstFrameAt = Date.now()
				options.onStatus("live")
			}
			// Sustained successful playback resets backoff; one partial frame does not.
			if (Date.now() - firstFrameAt > 10_000) retries = 0
		}

		function brokenVideo() {
			fail()
		}

		function pump() {
			if (!active() || !buffer || buffer.updating || media.readyState !== "open") return
			try {
				const ranges = buffer.buffered
				if (ranges.length) {
					const start = ranges.start(0)
					const end = ranges.end(ranges.length - 1)
					if (video.currentTime < start || end - video.currentTime > 5) {
						video.currentTime = Math.max(ranges.start(ranges.length - 1), end - 1)
					}
					const cutoff = Math.max(end - 30, video.currentTime - 15)
					if (cutoff > start + 5) {
						buffer.remove(0, cutoff)
						return
					}
				}
				const fragment = queue.peek()
				if (fragment) {
					buffer.appendBuffer(fragment)
					queue.shift()
				}
			} catch {
				// A corrupt fragment or exhausted browser quota needs a fresh MP4 init segment.
				fail()
			}
		}

		async function open() {
			if (!active()) return
			try {
				const url = await options.getURL(request.signal)
				if (!active()) return
				socket = new WebSocket(url)
				socket.binaryType = "arraybuffer"
				socket.onopen = () => {
					if (active()) socket?.send(JSON.stringify({ type: "mse", value: codecs }))
				}
				socket.onmessage = (event: MessageEvent) => {
					if (!active()) return
					try {
						if (typeof event.data === "string") {
							if (event.data.length > 2048) return fail()
							const message: { type?: string; value?: string } = JSON.parse(event.data)
							// A server-reported setup/codec problem needs attention, not an endless retry loop.
							// Show our own safe, translated message; never render raw upstream details.
							if (message.type === "error") return fail(true, "source-error")
							if (buffer) return fail()
							if (
								message.type !== "mse" ||
								typeof message.value !== "string" ||
								!message.value.startsWith("video/mp4;") ||
								!MediaSourceClass?.isTypeSupported(message.value)
							) {
								return fail()
							}
							buffer = media.addSourceBuffer(message.value)
							buffer.mode = "segments"
							buffer.addEventListener("updateend", pump)
							buffer.addEventListener("error", brokenVideo)
						} else if (event.data instanceof ArrayBuffer && buffer) {
							lastData = Date.now()
							if (!queue.push(event.data)) return fail()
							pump()
						} else {
							fail()
						}
					} catch {
						fail()
					}
				}
				socket.onclose = () => fail()
				socket.onerror = () => fail()
			} catch (error) {
				if (!active()) return
				const status = (error as { status?: number }).status
				fail(status === 401 || status === 403 || status === 404)
			}
		}

		watchdog = setInterval(() => {
			if (
				Date.now() - lastData > 20_000 ||
				(!decoded && Date.now() - startedAt > 20_000) ||
				(decoded && Date.now() - lastFrame > 20_000)
			)
				fail()
		}, 5_000)
		stopSession = stop
		video.muted = true
		video.playsInline = true
		video.disableRemotePlayback = true
		video.playbackRate = 1
		video.addEventListener("timeupdate", frame)
		video.addEventListener("playing", frame)
		video.addEventListener("error", brokenVideo)
		media.addEventListener("sourceopen", open, { once: true })
		if ((window as MediaSourceWindow).ManagedMediaSource) {
			// ManagedMediaSource is a valid srcObject in Safari, ahead of lib.dom's declarations.
			video.srcObject = media as unknown as MediaStream
		} else {
			objectURL = URL.createObjectURL(media)
			video.src = objectURL
		}
		video.play().catch(() => {
			if (active()) fail(true)
		})
	}

	connect()
	return () => {
		disposed = true
		clearTimeout(retryTimer)
		stopSession()
	}
}
