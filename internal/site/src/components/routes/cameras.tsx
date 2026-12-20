import { Trans, useLingui } from "@lingui/react/macro"
import { CameraIcon, ExternalLinkIcon, LoaderCircleIcon, RefreshCwIcon } from "lucide-react"
import { useEffect } from "react"
import { CameraGrid } from "@/components/cameras/camera-grid"
import { FooterRepoLink } from "@/components/footer-repo-link"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { isAdmin } from "@/lib/api"
import { useCameras } from "@/lib/use-cameras"

export default function Cameras() {
	const { t } = useLingui()
	const { catalog, loading, error, reload } = useCameras()
	useEffect(() => {
		document.title = `${t`Cameras`} / TNYlab`
	}, [t])

	return (
		<>
			<Card>
				<CardHeader className="flex flex-row flex-wrap items-center justify-between gap-4">
					<div className="grid gap-2">
						<CardTitle className="flex items-center gap-2">
							<CameraIcon className="size-5" />
							<Trans>Cameras</Trans>
						</CardTitle>
						<CardDescription>
							<Trans>Your local cameras, inside your dashboard. Press play to start a live view.</Trans>
						</CardDescription>
					</div>
					<Button variant="outline" size="sm" onClick={reload} disabled={loading}>
						<RefreshCwIcon className="me-1.5 size-3.5" />
						<Trans>Refresh</Trans>
					</Button>
				</CardHeader>
				<CardContent>
					{loading && !catalog ? (
						<output className="flex items-center justify-center gap-2 py-14 text-sm text-muted-foreground">
							<LoaderCircleIcon className="size-4 animate-spin" />
							<Trans>Loading cameras…</Trans>
						</output>
					) : error ? (
						<div className="rounded-lg border border-destructive/20 bg-destructive/5 p-6" role="alert">
							<p className="text-sm">
								<Trans>The camera list could not be loaded. Check your connection and try Refresh.</Trans>
							</p>
						</div>
					) : catalog?.enabled && catalog.cameras.length ? (
						<CameraGrid cameras={catalog.cameras} />
					) : (
						<div className="grid justify-items-center gap-3 rounded-lg border border-dashed p-8 text-center sm:p-12">
							<CameraIcon className="size-8 text-muted-foreground" />
							<h2 className="text-base font-semibold">
								{catalog?.enabled ? (
									<Trans>No cameras are available for this account.</Trans>
								) : (
									<Trans>Camera viewing is not enabled yet.</Trans>
								)}
							</h2>
							<p className="max-w-md text-sm text-muted-foreground">
								{isAdmin() ? (
									<Trans>
										Connect a local streaming service and choose which cameras each account can view. Your existing DVR
										keeps recording as usual.
									</Trans>
								) : (
									<Trans>Ask your administrator to enable camera viewing or share a camera with your account.</Trans>
								)}
							</p>
							{isAdmin() && (
								<Button variant="outline" size="sm" asChild>
									<a
										href="https://github.com/MieleMadness/TNYlab/blob/main/docs/cameras.md"
										target="_blank"
										rel="noreferrer"
									>
										<Trans>Camera setup guide</Trans>
										<ExternalLinkIcon className="ms-1.5 size-3.5" />
									</a>
								</Button>
							)}
						</div>
					)}
				</CardContent>
			</Card>
			<FooterRepoLink />
		</>
	)
}
