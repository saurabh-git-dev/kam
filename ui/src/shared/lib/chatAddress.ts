// The addresses of Pilot's page, so that reload, Back and a link open the same place: /pilot for a new session,
// /pilot/chats/<id> for one session, and /pilot/chats/<id>/subs/<sub> with one of its sub sessions open beside it.

export const pilotHere = "/pilot"

export const chatAddress = (session: string, sub?: string) =>
    pilotHere +
    "/chats/" +
    encodeURIComponent(session) +
    (sub ? "/subs/" + encodeURIComponent(sub) : "")

/** The session and the sub session an address names, if any. */
export function sessionsIn(pathname: string) {
    const [, session, sub] = /^\/pilot\/chats\/([^/]+)(?:\/subs\/([^/]+))?\/?$/.exec(pathname) ?? []
    return {
        session: session ? decodeURIComponent(session) : undefined,
        sub: sub ? decodeURIComponent(sub) : undefined,
    }
}

/** Where an address of before, /pilot?chat=<id>&sub=<id>, is now; undefined when it names no session. */
export function movedChat(search: string) {
    const params = new URLSearchParams(search)
    const session = params.get("chat")
    return session ? chatAddress(session, params.get("sub") ?? undefined) : undefined
}
