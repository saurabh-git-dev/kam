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
import { confirm } from "../../shared/lib/confirm"
import { productName } from "../../shared/lib/product"
import { Listed } from "../settings/components/Kit/Lists"
import { SessionRows } from "./components/SessionRows"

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
            <p className="text-sm text-ink-faint">
                To manage apps that can use {productName} as you, go to{" "}
                <a className="underline" href="/settings/connections?tab=apps">
                    Connections → Apps and AI tools
                </a>
                .
            </p>
        </FoldBox>
    )
}
