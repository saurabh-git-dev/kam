import type { Settings } from "@kam/api"
import { useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { Button } from "@kam/ui"
import { Pencil } from "@kam/ui/icons"
import { showBackupsOptions } from "../../../../shared/api/hooks/settings"
import { Popup } from "../Kit/Dialog"
import { Advanced, Section, Steps } from "../Kit/Layout"
import { IconAction, List, Listed, Row, RowText } from "../Kit/Lists"
import { EditStorage } from "./EditStorage"
import { Recent } from "./Recent"
import { running } from "./runs"
import { Schedule } from "./Schedule"
import { SetUp } from "./SetUp"
import { Status } from "./Status"
import type { Storage } from "./StorageFields"
import { productName } from "../../../../shared/lib/product"

const where = (storage: Storage) =>
    storage.bucket +
    (storage.prefix ? "/" + storage.prefix.replace(/\/$/, "") : "") +
    " on " +
    (storage.endpoint.replace(/^https?:\/\//, "") || "?")

function filesGo(settings: Settings) {
    if (settings.filesSameStorage) return "File backups go to the folder files/ there."
    return settings.files
        ? "File backups: " + where(settings.files)
        : "No storage for file backups."
}

export function Backups() {
    const [popup, setPopup] = useState<"setup" | "storage" | null>(null)
    // While a backup runs, the page follows it closely; otherwise it notices scheduled ones.
    const page = useQuery({
        ...showBackupsOptions(),
        refetchInterval: (query) => (query.state.data?.runs.some(running) ? 4000 : 30000),
    })
    return (
        <Section
            title="Backups"
            about="Copies of the database and files in S3 storage, made on a schedule. Root hears when one fails."
        >
            <Listed list={page}>
                {({ settings, runs }) => (
                    <>
                        <p className="text-sm text-muted">
                            <code>KAM_SECRET_KEY</code> of this server is not in the backups. Keep
                            it somewhere safe, apart from them: without it, a restore can't read the
                            saved keys and tokens.
                        </p>
                        {settings.database ? (
                            <div className="grid gap-8">
                                <Status runs={runs} settings={settings} />
                                <Recent
                                    last={runs.find((run) => run.kind === "database")?.okAt ?? null}
                                />
                                <section aria-label="Storage" className="grid gap-2">
                                    <h3 className="font-semibold">Storage</h3>
                                    <List>
                                        <Row>
                                            <RowText
                                                className="break-all"
                                                title={where(settings.database)}
                                                about={filesGo(settings)}
                                            />
                                            <IconAction
                                                label="Change storage"
                                                onClick={() => setPopup("storage")}
                                            >
                                                <Pencil size={14} />
                                            </IconAction>
                                        </Row>
                                    </List>
                                </section>
                                <Advanced title="Schedule and passphrase" className="">
                                    <Schedule key={JSON.stringify(settings)} saved={settings} />
                                </Advanced>
                            </div>
                        ) : (
                            <>
                                <Steps
                                    label="Set up backups"
                                    steps={[
                                        {
                                            title: "Create a bucket in S3 storage, and a key for it",
                                            about: "AWS, MinIO, Cloudflare R2 or Backblaze. The key needs to write, read, list and remove there.",
                                        },
                                        {
                                            title: `Give ${productName} the bucket and key`,
                                            about: `${productName} tests them before it goes on.`,
                                        },
                                        {
                                            title: "Choose a passphrase and keep it safe",
                                            about: "Every restore needs it, also on a new server.",
                                        },
                                    ]}
                                />
                                <Button type="button" onClick={() => setPopup("setup")}>
                                    Set up backups
                                </Button>
                            </>
                        )}
                        <Popup value={popup} wide onClose={() => setPopup(null)}>
                            {(which) =>
                                which === "setup" ? (
                                    <SetUp saved={settings} onClose={() => setPopup(null)} />
                                ) : (
                                    <EditStorage saved={settings} onClose={() => setPopup(null)} />
                                )
                            }
                        </Popup>
                    </>
                )}
            </Listed>
        </Section>
    )
}
