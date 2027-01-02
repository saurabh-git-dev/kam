import { Button } from "@kam/ui"
import { useQuery } from "@tanstack/react-query"
import { useAction } from "../../../../shared/api/useAction"
import {
    endPersonSessionOptions,
    personSessionsOptions,
} from "../../../../shared/api/hooks/settings"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { SessionRows } from "../../../account/components/SessionRows"
import type { Person } from "../../hooks/useEditPerson"
import { Listed } from "../Kit/Lists"
import { Part } from "./Ask"

export function PersonSessions({
    person,
    busy,
    onSignOut,
}: {
    person: Person
    busy: boolean
    onSignOut: () => void
}) {
    const options = personSessionsOptions(person.id)
    const sessions = useQuery(options)
    const end = useAction(endPersonSessionOptions(), [options.queryKey])
    return (
        <Part
            title="Sessions"
            description="The browsers and apps they are signed in on now."
            action={
                <Button type="button" variant="secondary" disabled={busy} onClick={onSignOut}>
                    Sign out everywhere
                </Button>
            }
        >
            <Listed
                list={sessions}
                empty={sessions.data?.length === 0 && "Not signed in anywhere."}
            >
                {(list) => (
                    <SessionRows
                        sessions={list}
                        busy={busy || end.isPending}
                        onEnd={(one) => end.mutate({ person: person.id, session: one.id })}
                    />
                )}
            </Listed>
            <ErrorText error={end.error} />
        </Part>
    )
}
