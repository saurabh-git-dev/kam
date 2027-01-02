import type { ChangeConnectedAppInput, ConnectedApp } from "@kam/api"
import { useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { useAction } from "../../shared/api/useAction"
import {
    Badge,
    Button,
    DialogBody,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from "@kam/ui"
import { ErrorText } from "../../shared/components/ErrorText"
import { LoadingRows } from "../../shared/components/Loading"
import {
    authKeys,
    changeConnectedAppOptions,
    connectedAppsOptions,
    disconnectAppOptions,
} from "../../shared/api/hooks/auth"
import { RightsPicker, rightsText } from "../settings/AppRights"
import { day, EmptyNote, List, Popup, RowButton, RowText } from "../settings/SettingsParts"
import { confirm } from "../../shared/lib/confirm"

export function ConnectedApps() {
    const [open, setOpen] = useState<ConnectedApp | null>(null)
    const apps = useQuery(connectedAppsOptions())
    if (apps.isError) return <ErrorText error={apps.error} />
    if (!apps.data) return <LoadingRows label="Loading your apps" />
    return (
        <section aria-labelledby="connected-apps-title">
            <h2 id="connected-apps-title" className="text-base font-semibold">
                Connected apps
            </h2>
            <p className="mt-1 text-ink-faint">
                They act as you and do only what you ticked. When your role changes, they lose what
                you lose.
            </p>
            {apps.data.length ? (
                <div className="mt-4">
                    <List label="Connected apps">
                        {apps.data.map((app) => (
                            <RowButton key={app.id} onClick={() => setOpen(app)}>
                                <RowText
                                    title={app.name}
                                    about={[app.from, rightsText(app.rights)]
                                        .filter(Boolean)
                                        .join(" · ")}
                                />
                                {app.stopped && <Badge variant="destructive">Stopped</Badge>}
                                <Badge variant="outline">{app.mcp ? "MCP" : "API"}</Badge>
                                <small className="max-w-52 flex-none truncate text-xs text-ink-faint">
                                    Used {day(app.usedAt)}
                                </small>
                            </RowButton>
                        ))}
                    </List>
                </div>
            ) : (
                <div className="mt-4">
                    <EmptyNote>
                        <p>None yet. An app shows here after you sign in with it.</p>
                    </EmptyNote>
                </div>
            )}
            <Popup wide value={open} onClose={() => setOpen(null)}>
                {(app) => <EditConnection app={app} onClose={() => setOpen(null)} />}
            </Popup>
        </section>
    )
}

function EditConnection({ app, onClose }: { app: ConnectedApp; onClose: () => void }) {
    const [rights, setRights] = useState(app.rights)
    const keys = [authKeys.connectedApps()]
    const save = useAction(changeConnectedAppOptions(), keys, onClose)
    const disconnect = useAction(disconnectAppOptions(), keys, onClose)
    const busy = save.isPending || disconnect.isPending
    return (
        <>
            <DialogHeader>
                <DialogTitle>{app.name}</DialogTitle>
                <DialogDescription>
                    {app.from && app.from + " · "}Connected {day(app.createdAt)}
                </DialogDescription>
            </DialogHeader>
            <DialogBody className="gap-3">
                {app.stopped && <p role="status">{app.stopped}</p>}
                <RightsPicker
                    wide
                    value={rights}
                    can={app.can}
                    disabled={busy}
                    onChange={setRights}
                />
                {app.mcp && (
                    <small>A tool that is open now may need a new session to see a change.</small>
                )}
                <ErrorText error={save.error ?? disconnect.error} />
            </DialogBody>
            <DialogFooter>
                <Button
                    variant="outline"
                    className="mr-auto"
                    disabled={busy}
                    onClick={() =>
                        confirm(
                            {
                                title: "Disconnect " + app.name + "?",
                                about: "It loses access now.",
                                action: "Disconnect",
                                danger: true,
                            },
                            () => disconnect.mutate(app.id),
                        )
                    }
                >
                    Disconnect
                </Button>
                <Button variant="outline" onClick={onClose}>
                    Cancel
                </Button>
                <Button
                    disabled={busy || !rights.length}
                    onClick={() =>
                        save.mutate({
                            app: app.id,
                            body: { rights: rights as ChangeConnectedAppInput["rights"] },
                        })
                    }
                >
                    Save
                </Button>
            </DialogFooter>
        </>
    )
}
