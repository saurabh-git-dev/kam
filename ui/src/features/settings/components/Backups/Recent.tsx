import { useEffect, useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { Button } from "@kam/ui"
import { listBackupsOptions } from "../../../../shared/api/hooks/settings"
import { size, when, type Backup } from "../../RestoreSteps"
import { Popup } from "../Kit/Dialog"
import { List, Listed, Row, RowText } from "../Kit/Lists"
import { RestoreDialog } from "./RestoreDialog"

/** The newest backups in the storage; each can be restored. */
export function Recent({ last }: { last: string | null }) {
    const list = useQuery(listBackupsOptions())
    const { refetch } = list
    // A new backup shows as soon as it is made.
    useEffect(() => {
        if (last) refetch()
    }, [last, refetch])
    const [all, setAll] = useState(false)
    const [chosen, setChosen] = useState<Backup | null>(null)
    return (
        <section aria-label="Recent backups" className="grid gap-2">
            <h3 className="font-semibold">Recent backups</h3>
            <Listed
                list={list}
                empty={
                    list.data?.length === 0 &&
                    "No backups yet. The first one runs in a minute or two."
                }
            >
                {(rows) => (
                    <>
                        <List label="Backups">
                            {rows.slice(0, all ? 100 : 5).map((one) => (
                                <Row key={one.key}>
                                    <RowText title={when(one.at)} about={size(one.size)} />
                                    <Button
                                        type="button"
                                        variant="outline"
                                        size="sm"
                                        onClick={() => setChosen(one)}
                                    >
                                        Restore…
                                    </Button>
                                </Row>
                            ))}
                        </List>
                        {rows.length > 5 && (
                            <Button
                                type="button"
                                variant="link"
                                className="h-auto justify-self-start p-0 text-muted"
                                onClick={() => setAll(!all)}
                            >
                                {all ? "Show fewer" : `Show all ${rows.length}`}
                            </Button>
                        )}
                    </>
                )}
            </Listed>
            <Popup value={chosen} wide onClose={() => setChosen(null)}>
                {(backup) => <RestoreDialog backup={backup} onClose={() => setChosen(null)} />}
            </Popup>
        </section>
    )
}
