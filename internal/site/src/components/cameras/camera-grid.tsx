import { Trans, useLingui } from "@lingui/react/macro"
import {
	CameraIcon,
	DownloadIcon,
	LoaderCircleIcon,
	MaximizeIcon,
	PauseIcon,
	PlayIcon,
	RefreshCwIcon,
	VideoOffIcon,
} from "lucide-react"
import { useEffect, useRef, useState } from "react"
import { prependBasePath } from "@/components/router"
import { Button } from "@/components/ui/button"
import { pb } from "@/lib/api"
import { observeCameraLifecycle } from "@/lib/camera-lifecycle"
import { type CameraInfo, type CameraQuality, type CameraStatus, playCamera } from "@/lib/camera-media"
import { cn } from "@/lib/utils"

interface PlaybackCommand {
	sequence: number
	playing: boolean
}

function CameraTile({ camera, command }: { camera: CameraInfo; command: PlaybackCommand }) {
	const { t } = useLingui()
	const root = useRef<HTMLElement>(null)
	const video = useRef<HTMLVideoElement>(null)
	const [playing, setPlaying] = useState(command.playing)
	const [quality, setQuality] = useState<CameraQuality>("preview")
	const [visible, setVisible] = useState(!document.hidden)
	const [inView, setInView] = useState(false)
	const [status, setStatus] = useState<CameraStatus>("connecting")
	const [retry, setRetry] = useState(0)
	const [controlError, setControlError] = useState("")
	const active = playing && visible && inView

	useEffect(() => {
		setPlaying(command.playing)
		if (command.playing) setRetry((value) => value + 1)
	}, [command.sequence, command.playing])

	useEffect(() => {
		return observeCameraLifecycle(root.current, pb.authStore, {
			onPageVisible: setVisible,
			onInView: setInView,
			onIdentityChanged: () => setPlaying(false),
		})
	}, [])

	useEffect(() => {
		if (!camera.hasMainStream) setQuality("preview")
	}, [camera.hasMainStream])

	useEffect(() => {
		if (!active || !video.current) return
		setControlError("")
		return playCamera(video.current, {
			onStatus: setStatus,
			getURL: async (signal) => {
				const { ticket } = await pb.send<{ ticket: string }>(
					`/api/beszel/cameras/${encodeURIComponent(camera.id)}/ticket`,
					{
						method: "POST",
						body: { quality },
						signal,
						requestKey: null,
					}
				)
				const path = prependBasePath(`/api/beszel/cameras/${encodeURIComponent(camera.id)}/stream`)
				const url = new URL(path, window.location.origin)
				url.protocol = url.protocol === "https:" ? "wss:" : "ws:"
				url.searchParams.set("t", ticket)
				return url.toString()
			},
		})
	}, [active, camera.id, quality, retry])

	const live = active && status === "live"
	const waiting = active && (status === "connecting" || status === "reconnecting")
	const failed = active && (status === "error" || status === "source-error")
	const label = !playing
		? t`Paused`
		: !active
			? t`Suspended`
			: {
					connecting: t`Connecting`,
					live: t`Live`,
					reconnecting: t`Reconnecting`,
					"source-error": t`Camera source unavailable`,
					unsupported: t`Browser unsupported`,
					error: t`Playback unavailable`,
				}[status]

	async function fullscreen() {
		setControlError("")
		try {
			if (root.current?.requestFullscreen) {
				await root.current.requestFullscreen()
			} else {
				const nativeVideo = video.current as (HTMLVideoElement & { webkitEnterFullscreen?: () => void }) | null
				if (!nativeVideo?.webkitEnterFullscreen) throw new Error("Fullscreen unavailable")
				nativeVideo.webkitEnterFullscreen()
			}
		} catch {
			setControlError(t`Fullscreen is not available in this browser.`)
		}
	}

	function snapshot() {
		const current = video.current
		if (!live || !current?.videoWidth) return
		setControlError("")
		try {
			const canvas = document.createElement("canvas")
			canvas.width = current.videoWidth
			canvas.height = current.videoHeight
			const context = canvas.getContext("2d")
			if (!context) throw new Error("Canvas unavailable")
			context.drawImage(current, 0, 0)
			canvas.toBlob((blob) => {
				if (!blob) return setControlError(t`The snapshot could not be saved.`)
				const url = URL.createObjectURL(blob)
				const link = document.createElement("a")
				link.href = url
				link.download = `${camera.id}-${new Date().toISOString().replaceAll(":", "-")}.png`
				link.click()
				setTimeout(() => URL.revokeObjectURL(url), 1000)
			}, "image/png")
		} catch {
			setControlError(t`The snapshot could not be saved.`)
		}
	}

	return (
		<article
			ref={root}
			className="overflow-hidden rounded-xl border border-border/70 bg-card shadow-xs fullscreen:flex fullscreen:flex-col fullscreen:justify-center fullscreen:bg-black"
		>
			<div className="relative aspect-video overflow-hidden bg-slate-950 fullscreen:flex-1">
				{/* Camera feeds are video-only and have no caption/audio track. */}
				<video
					ref={video}
					className="h-full w-full object-contain"
					aria-label={t`Live view: ${camera.name}`}
					muted
					playsInline
					autoPlay
				/>
				{!live && (
					<div className="absolute inset-0 flex flex-col items-center justify-center gap-3 px-6 text-center text-slate-300">
						{waiting ? (
							<LoaderCircleIcon className="size-7 animate-spin" aria-hidden />
						) : (
							<VideoOffIcon className="size-7 text-slate-500" aria-hidden />
						)}
						<p className="text-sm font-medium">{label}</p>
						{active && status === "unsupported" && (
							<p className="max-w-xs text-xs text-slate-400">
								<Trans>
									Use a browser with H.264 live-video support, such as a recent Chrome, Edge, Firefox, or Safari.
								</Trans>
							</p>
						)}
						{active && status === "error" && (
							<p className="max-w-xs text-xs text-slate-400">
								<Trans>Press Retry, or check camera access with your administrator.</Trans>
							</p>
						)}
						{active && status === "source-error" && (
							<p className="max-w-xs text-xs text-slate-400">
								<Trans>
									Check the camera connection, its H.264 video setting, and the local streaming service. Press Retry
									after correcting the source.
								</Trans>
							</p>
						)}
						{!playing && (
							<p className="text-xs text-slate-400">
								<Trans>Press play to connect.</Trans>
							</p>
						)}
					</div>
				)}
				<output className="absolute left-3 top-3 flex items-center gap-2 rounded-full border border-white/10 bg-slate-950/85 px-2.5 py-1 text-[11px] font-medium text-slate-200">
					<span className={cn("size-1.5 rounded-full", live ? "bg-emerald-400" : "bg-slate-500")} aria-hidden />
					{label}
				</output>
			</div>
			<div className="flex flex-wrap items-center justify-between gap-3 p-3.5 fullscreen:bg-card">
				<div className="w-full min-w-0 sm:w-auto sm:flex-1">
					<h3 className="truncate text-sm font-semibold">{camera.name}</h3>
					{camera.location && <p className="truncate text-xs text-muted-foreground">{camera.location}</p>}
				</div>
				<div className="flex items-center gap-1.5">
					{camera.hasMainStream && (
						<Button
							size="sm"
							variant="outline"
							className="h-8 text-xs"
							onClick={() => setQuality(quality === "preview" ? "main" : "preview")}
							aria-label={
								quality === "preview"
									? t`Switch ${camera.name} to full quality`
									: t`Switch ${camera.name} to preview quality`
							}
						>
							{quality === "preview" ? <Trans>Preview</Trans> : <Trans>Full quality</Trans>}
						</Button>
					)}
					<Button
						size="icon"
						className="size-8"
						variant={failed || !playing ? "default" : "secondary"}
						onClick={() => (failed ? setRetry((value) => value + 1) : setPlaying(!playing))}
						aria-label={failed ? t`Retry ${camera.name}` : playing ? t`Pause ${camera.name}` : t`Play ${camera.name}`}
					>
						{failed ? (
							<RefreshCwIcon className="size-3.5" />
						) : playing ? (
							<PauseIcon className="size-3.5" />
						) : (
							<PlayIcon className="size-3.5" />
						)}
					</Button>
					<Button
						size="icon"
						className="size-8"
						variant="ghost"
						onClick={snapshot}
						disabled={!live}
						aria-label={t`Save snapshot of ${camera.name}`}
					>
						<DownloadIcon className="size-3.5" />
					</Button>
					<Button
						size="icon"
						className="size-8"
						variant="ghost"
						onClick={fullscreen}
						disabled={!live}
						aria-label={t`View ${camera.name} fullscreen`}
					>
						<MaximizeIcon className="size-3.5" />
					</Button>
				</div>
			</div>
			{controlError && (
				<p className="px-3.5 pb-3 text-xs text-destructive" role="alert">
					{controlError}
				</p>
			)}
		</article>
	)
}

export function CameraGrid({ cameras }: { cameras: CameraInfo[] }) {
	const [command, setCommand] = useState<PlaybackCommand>({ sequence: 0, playing: false })
	return (
		<div className="grid gap-4">
			<div className="flex flex-wrap items-center justify-between gap-3">
				<p className="flex items-center gap-2 text-xs text-muted-foreground">
					<CameraIcon className="size-3.5" />
					<Trans>Video only. Hidden views disconnect automatically.</Trans>
				</p>
				<div className="flex gap-2">
					<Button
						size="sm"
						variant="outline"
						onClick={() => setCommand((value) => ({ sequence: value.sequence + 1, playing: false }))}
					>
						<PauseIcon className="me-1.5 size-3.5" />
						<Trans>Pause all</Trans>
					</Button>
					<Button size="sm" onClick={() => setCommand((value) => ({ sequence: value.sequence + 1, playing: true }))}>
						<PlayIcon className="me-1.5 size-3.5" />
						<Trans>Play all</Trans>
					</Button>
				</div>
			</div>
			<div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
				{cameras.map((camera) => (
					<CameraTile key={camera.id} camera={camera} command={command} />
				))}
			</div>
		</div>
	)
}
