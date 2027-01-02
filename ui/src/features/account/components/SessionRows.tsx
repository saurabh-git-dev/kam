import type { Session } from "@kam/api"
import { Badge, Button } from "@kam/ui"
import { useState } from "react"
import { DateText } from "../../../shared/components/DateText"
import { confirm } from "../../../shared/lib/confirm"
import { Aside, List, Row, RowText } from "../../settings/components/Kit/Lists"

const shownFirst = 5

type Group = { key: string; device: string; provider: string; sessions: Session[] }

// Sessions of the same browser and sign-in are one row, newest first; this device's own session stays on its own.
function groupsOf(sessions: Session[]) {
    const newest = sessions.toSorted(
        (a, b) => Number(b.current) - Number(a.current) || b.usedAt.localeCompare(a.usedAt),
    )
    const groups = new Map<string, Group>()
    for (const one of newest) {
        const device = one.device || "Unknown device"
        const provider = one.provider || "Password"
        const key = one.current ? "current" : device + "\n" + provider
        const group = groups.get(key) ?? { key, device, provider, sessions: [] }
        group.sessions.push(one)
        groups.set(key, group)
    }
    return [...groups.values()]
}

function SessionGroup({
    group,
    busy,
    onEnd,
}: {
    group: Group
    busy: boolean
    onEnd: (session: Session) => void
}) {
    const [latest] = group.sessions
    const count = group.sessions.length
    return (
        <Row className="py-2">
            <RowText
                title={
                    <span className="flex items-center gap-2">
                        {group.device}
                        {latest.current && <Badge variant="secondary">This device</Badge>}
                        {count > 1 && <Badge variant="secondary">{count} sessions</Badge>}
                    </span>
                }
                about={
                    <>
                        {group.provider} · Signed in <DateText at={latest.createdAt} />
                    </>
                }
            />
            <Aside>
                {latest.current ? (
                    "Active now"
                ) : (
                    <>
                        Active <DateText at={latest.usedAt} />
                    </>
                )}
            </Aside>
            {!latest.current && (
                <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    disabled={busy}
                    onClick={() =>
                        confirm(
                            {
                                title:
                                    count > 1
                                        ? `Revoke ${count} sessions?`
                                        : "Revoke this session?",
                                about: group.device + " will have to sign in again.",
                                action: "Revoke",
                                danger: true,
                            },
                            () => group.sessions.forEach(onEnd),
                        )
                    }
                >
                    {count > 1 ? "Revoke all" : "Revoke"}
                </Button>
            )}
        </Row>
    )
}

export function SessionRows({
    sessions,
    busy,
    onEnd,
}: {
    sessions: Session[]
    busy: boolean
    onEnd: (session: Session) => void
}) {
    const [all, setAll] = useState(false)
    const groups = groupsOf(sessions)
    return (
        <>
            <List label="Sessions">
                {(all ? groups : groups.slice(0, shownFirst)).map((group) => (
                    <SessionGroup key={group.key} group={group} busy={busy} onEnd={onEnd} />
                ))}
            </List>
            {groups.length > shownFirst && (
                <Button
                    type="button"
                    variant="link"
                    className="h-auto justify-self-start p-0 text-ink-faint"
                    onClick={() => setAll(!all)}
                >
                    {all ? "Show fewer" : `Show all ${groups.length}`}
                </Button>
            )}
        </>
    )
}
