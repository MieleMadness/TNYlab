import { afterEach, beforeEach, describe, expect, test } from "bun:test"
import {
	CameraFragmentQueue,
	type CameraStatus,
	cameraRetryDelay,
	playCamera,
	supportedCameraCodecs,
} from "../src/lib/camera-media"

describe("camera buffering limits", () => {
	test("preserves MP4 order and refuses excess bytes without evicting the init segment", () => {
		const queue = new CameraFragmentQueue(8)
		const init = new Uint8Array([1, 2, 3]).buffer
		const media = new Uint8Array([4, 5, 6, 7, 8]).buffer
		expect(queue.push(init)).toBe(true)
		expect(queue.push(media)).toBe(true)
		expect(queue.push(new ArrayBuffer(1))).toBe(false)
		expect(queue.byteLength).toBe(8)
		expect(queue.shift()).toBe(init)
		expect(queue.shift()).toBe(media)
		expect(queue.byteLength).toBe(0)
	})

	test("does not retain empty packets and frees queued data on disconnect", () => {
		const queue = new CameraFragmentQueue(4)
		expect(queue.push(new ArrayBuffer(0))).toBe(true)
		expect(queue.peek()).toBeUndefined()
		queue.push(new ArrayBuffer(4))
		queue.clear()
		expect(queue.byteLength).toBe(0)
		expect(queue.peek()).toBeUndefined()
	})

	test("negotiates only browser-supported H.264 without microphone or audio codecs", () => {
		const codecs = supportedCameraCodecs((mime) => mime.includes("42E01E"))
		expect(codecs).toBe("avc1.42E01E")
		expect(supportedCameraCodecs(() => false)).toBe("")
	})

	test("backs off failed streams without tight reconnect loops", () => {
		expect([0, 1, 2, 3, 4, 10].map(cameraRetryDelay)).toEqual([2000, 4000, 8000, 16000, 30000, 30000])
	})
})

class FakeVideo extends EventTarget {
	readyState = 0
	videoWidth = 0
	currentTime = 0
	src = ""
	srcObject: unknown = null
	muted = false
	playsInline = false
	disableRemotePlayback = false
	playbackRate = 1
	paused = false
	loads = 0
	play() {
		return Promise.resolve()
	}
	pause() {
		this.paused = true
	}
	load() {
		this.loads++
	}
	removeAttribute(name: string) {
		if (name === "src") this.src = ""
	}
}

class FakeSourceBuffer extends EventTarget {
	updating = false
	mode = ""
	buffered = { length: 0 }
	appended: ArrayBuffer[] = []
	appendBuffer(data: ArrayBuffer) {
		this.appended.push(data)
	}
	abort() {}
}

class FakeMediaSource extends EventTarget {
	static instances: FakeMediaSource[] = []
	static isTypeSupported(mime: string) {
		return mime.startsWith("video/mp4;")
	}
	readyState = "closed"
	buffer = new FakeSourceBuffer()
	constructor() {
		super()
		FakeMediaSource.instances.push(this)
	}
	open() {
		this.readyState = "open"
		this.dispatchEvent(new Event("sourceopen"))
	}
	addSourceBuffer() {
		return this.buffer
	}
	removeSourceBuffer() {}
}

class FakeSocket {
	static instances: FakeSocket[] = []
	binaryType = ""
	closed = false
	sent: string[] = []
	onopen: (() => void) | null = null
	onclose: (() => void) | null = null
	onerror: (() => void) | null = null
	onmessage: ((message: { data: unknown }) => void) | null = null
	readonly url: string
	constructor(url: string) {
		this.url = url
		FakeSocket.instances.push(this)
	}
	send(message: string) {
		this.sent.push(message)
	}
	close() {
		this.closed = true
	}
}

const globals = globalThis as unknown as Record<string, unknown>
let originalWindow: unknown
let originalSocket: unknown
let originalCreateURL = URL.createObjectURL
let originalRevokeURL = URL.revokeObjectURL
let revoked: string[] = []
let cleanup = () => {}

beforeEach(() => {
	originalWindow = globals.window
	originalSocket = globals.WebSocket
	originalCreateURL = URL.createObjectURL
	originalRevokeURL = URL.revokeObjectURL
	FakeMediaSource.instances = []
	FakeSocket.instances = []
	revoked = []
	globals.window = { MediaSource: FakeMediaSource }
	globals.WebSocket = FakeSocket
	URL.createObjectURL = () => "blob:camera-test"
	URL.revokeObjectURL = (url) => revoked.push(url)
})

afterEach(() => {
	cleanup()
	cleanup = () => {}
	if (originalWindow === undefined) delete globals.window
	else globals.window = originalWindow
	globals.WebSocket = originalSocket
	URL.createObjectURL = originalCreateURL
	URL.revokeObjectURL = originalRevokeURL
})

async function openSession(video: FakeVideo, states: CameraStatus[]) {
	cleanup = playCamera(video as unknown as HTMLVideoElement, {
		getURL: () => Promise.resolve("wss://tnylab.test/api/beszel/cameras/front/stream?t=one-use"),
		onStatus: (value) => states.push(value),
	})
	FakeMediaSource.instances[0].open()
	await Promise.resolve()
	const socket = FakeSocket.instances[0]
	socket.onopen?.()
	return socket
}

describe("camera playback lifecycle", () => {
	test("does not mark a connected socket as live until a decoded video frame arrives", async () => {
		const video = new FakeVideo()
		const states: CameraStatus[] = []
		const socket = await openSession(video, states)
		expect(JSON.parse(socket.sent[0]).type).toBe("mse")
		expect(states).toEqual(["connecting"])
		socket.onmessage?.({ data: JSON.stringify({ type: "mse", value: 'video/mp4; codecs="avc1.42E01E"' }) })
		const fragment = new ArrayBuffer(4)
		socket.onmessage?.({ data: fragment })
		expect(FakeMediaSource.instances[0].buffer.appended).toEqual([fragment])
		expect(states).toEqual(["connecting"])
		video.readyState = 2
		video.videoWidth = 640
		video.currentTime = 1
		video.dispatchEvent(new Event("playing"))
		expect(states.at(-1)).toBe("live")
		cleanup()
		expect(socket.closed).toBe(true)
		expect(video.paused).toBe(true)
		expect(video.src).toBe("")
		expect(revoked).toEqual(["blob:camera-test"])
	})

	test("leaving a view aborts a pending ticket and cannot open a delayed socket", async () => {
		let resolveTicket: (url: string) => void = () => {}
		let signal: AbortSignal | undefined
		cleanup = playCamera(new FakeVideo() as unknown as HTMLVideoElement, {
			getURL: (value) => {
				signal = value
				return new Promise((resolve) => {
					resolveTicket = resolve
				})
			},
			onStatus: () => {},
		})
		FakeMediaSource.instances[0].open()
		cleanup()
		expect(signal?.aborted).toBe(true)
		resolveTicket("wss://tnylab.test/late")
		await Promise.resolve()
		expect(FakeSocket.instances).toHaveLength(0)
	})

	test("Safari ManagedMediaSource uses srcObject and releases it on stop", async () => {
		globals.window = { ManagedMediaSource: FakeMediaSource }
		const video = new FakeVideo()
		await openSession(video, [])
		expect(video.srcObject).toBe(FakeMediaSource.instances[0])
		expect(video.disableRemotePlayback).toBe(true)
		cleanup()
		expect(video.srcObject).toBeNull()
		expect(revoked).toEqual([])
	})

	test("malformed negotiation closes both decoding and the socket", async () => {
		const states: CameraStatus[] = []
		const socket = await openSession(new FakeVideo(), states)
		socket.onmessage?.({ data: JSON.stringify({ type: "mse", value: "text/html" }) })
		expect(socket.closed).toBe(true)
		expect(states.at(-1)).toBe("reconnecting")
	})

	test("a reported camera source error stops retrying and never exposes upstream text", async () => {
		const states: CameraStatus[] = []
		const socket = await openSession(new FakeVideo(), states)
		socket.onmessage?.({
			data: JSON.stringify({ type: "error", value: "Private DVR detail which must not enter UI state" }),
		})
		expect(socket.closed).toBe(true)
		expect(states).toEqual(["connecting", "source-error"])
		expect(socket.onclose).toBeNull()
	})

	test("permission denial does not repeatedly mint tickets", async () => {
		const states: CameraStatus[] = []
		cleanup = playCamera(new FakeVideo() as unknown as HTMLVideoElement, {
			getURL: () => Promise.reject({ status: 403 }),
			onStatus: (state) => states.push(state),
		})
		FakeMediaSource.instances[0].open()
		await Promise.resolve()
		expect(states.at(-1)).toBe("error")
		expect(FakeSocket.instances).toHaveLength(0)
	})
})
