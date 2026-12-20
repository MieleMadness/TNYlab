import { Trans } from "@lingui/react/macro"
import { getPagePath } from "@nanostores/router"
import { CameraIcon, ChevronDownIcon, ChevronUpIcon } from "lucide-react"
import { lazy, Suspense, useState } from "react"
import { $router, Link } from "@/components/router"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { useCameras } from "@/lib/use-cameras"

const CameraGrid = lazy(() => import("./camera-grid").then((module) => ({ default: module.CameraGrid })))

/** Collapsed by default. The catalog is metadata-only; live transport is loaded on demand. */
export function CameraWidget() {
	const { catalog } = useCameras()
	const [expanded, setExpanded] = useState(false)
	if (!catalog?.enabled || !catalog.cameras.length) return null
	return (
		<Card className="mt-4">
			<CardHeader className="flex flex-row flex-wrap items-center justify-between gap-4 py-4">
				<div className="grid gap-1.5">
					<CardTitle className="flex items-center gap-2 text-base">
						<CameraIcon className="size-4" />
						<Trans>Cameras</Trans>
					</CardTitle>
					<CardDescription>
						<Trans>Live views when you need them.</Trans>
					</CardDescription>
				</div>
				<div className="flex items-center gap-2">
					<Button variant="ghost" size="sm" asChild>
						<Link href={getPagePath($router, "cameras")}>
							<Trans>Open cameras</Trans>
						</Link>
					</Button>
					<Button variant="outline" size="sm" aria-expanded={expanded} onClick={() => setExpanded(!expanded)}>
						{expanded ? (
							<>
								<ChevronUpIcon className="me-1.5 size-4" />
								<Trans>Hide</Trans>
							</>
						) : (
							<>
								<ChevronDownIcon className="me-1.5 size-4" />
								<Trans>Show</Trans>
							</>
						)}
					</Button>
				</div>
			</CardHeader>
			{expanded && (
				<CardContent>
					<Suspense
						fallback={
							<p className="text-sm text-muted-foreground">
								<Trans>Loading camera controls…</Trans>
							</p>
						}
					>
						<CameraGrid cameras={catalog.cameras} />
					</Suspense>
				</CardContent>
			)}
		</Card>
	)
}
