import { useQuery } from "@tanstack/react-query"
import { useAction } from "../../../../shared/api/useAction"
import {
    endPersonSessionOptions,
    personSessionsOptions,
} from "../../../../shared/api/hooks/settings"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { SessionRows } from "../../../account/Sessions"
import type { Person } from "../../hooks/useEditPerson"
import { Listed } from "../Kit/Lists"
import { Part } from "./Ask"

/** The browsers where someone is signed in, each with a way to sign them out of it. */
export function PersonSessions({ person, busy }: { person: Person; busy: boolean }) {
    const options = personSessionsOptions(person.id)
    const sessions = useQuery(options)
    const end = useAction(endPersonSessionOptions(), [options.queryKey])
    return (
        <Part title="Sessions">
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
