import type { Session } from "@kam/api"
import { useQuery } from "@tanstack/react-query"
import { Badge, Button } from "@kam/ui"
import { FoldBox } from "./components/FoldBox"
import { useAction } from "../../shared/api/useAction"
import {
    authKeys,
    endOtherSessionsOptions,
    endSessionOptions,
    sessionsOptions,
} from "../../shared/api/hooks/auth"
import { ErrorText } from "../../shared/components/ErrorText"
import { agoText, dayOnly } from "../../shared/lib/dates"
import { confirm } from "../../shared/lib/confirm"
import { productName } from "../../shared/lib/product"
import { Aside, List, Listed, Row, RowText } from "../settings/components/Kit/Lists"

/** The browsers of one person: what it is, how they signed in, when, and a way to end each but the one asking. */
export function SessionRows({
    sessions,
    busy,
    onEnd,
}: {
    sessions: Session[]
    busy: boolean
    onEnd: (session: Session) => void
}) {
    return (
        <List label="Sessions">
            {sessions.map((one) => (
                <Row key={one.id} className="py-2">
                    <RowText
                        title={
                            <span className="flex items-center gap-2">
                                {one.device || "Unknown device"}
                                {one.current && <Badge variant="secondary">This device</Badge>}
                            </span>
                        }
                        about={
                            (one.provider || "Password") + " · Signed in " + dayOnly(one.createdAt)
                        }
                    />
                    <Aside>{one.current ? "Active now" : "Active " + agoText(one.usedAt)}</Aside>
                    {!one.current && (
                        <Button
                            type="button"
                            variant="outline"
                            size="sm"
                            disabled={busy}
                            onClick={() =>
                                confirm(
                                    {
                                        title: "Revoke this session?",
                                        about:
                                            (one.device || "That browser") +
                                            " will have to sign in again.",
                                        action: "Revoke",
                                        danger: true,
                                    },
                                    () => onEnd(one),
                                )
                            }
                        >
                            Revoke
                        </Button>
                    )}
                </Row>
            ))}
        </List>
    )
}

/** The browsers where the person is signed in, under Sign-in and security: one block that folds open, with how many
 * there are in its header, and the list inside. */
export function Sessions() {
    const sessions = useQuery(sessionsOptions())
    const keys = [authKeys.sessions()]
    const end = useAction(endSessionOptions(), keys)
    const others = useAction(endOtherSessionsOptions(), keys)
    const busy = end.isPending || others.isPending
    return (
        <FoldBox
            title="Sessions"
            about="Browsers where you’re signed in."
            badges={
                sessions.data && (
                    <Badge variant="secondary">
                        {sessions.data.length === 1 ? "1 active" : sessions.data.length + " active"}
                    </Badge>
                )
            }
        >
            <Listed list={sessions}>
                {(list) => (
                    <>
                        <SessionRows
                            sessions={list}
                            busy={busy}
                            onEnd={(one) => end.mutate(one.id)}
                        />
                        <ErrorText error={end.error ?? others.error} />
                        {list.some((one) => !one.current) && (
                            <Button
                                type="button"
                                variant="outline"
                                className="justify-self-start"
                                disabled={busy}
                                onClick={() =>
                                    confirm(
                                        {
                                            title: "Sign out everywhere else?",
                                            about: "Every other browser is signed out. This one stays signed in.",
                                            action: "Sign out",
                                            danger: true,
                                        },
                                        () => others.mutate(),
                                    )
                                }
                            >
                                Sign out everywhere else
                            </Button>
                        )}
                    </>
                )}
            </Listed>
            <p className="text-sm text-muted">
                To manage apps that can use {productName} as you, go to{" "}
                <a className="underline" href="/settings/linked-apps">
                    Linked apps
                </a>
                .
            </p>
        </FoldBox>
    )
}
