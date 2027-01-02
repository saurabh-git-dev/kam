import { QueryCache, QueryClient } from "@tanstack/react-query"
import { Refused } from "../shared/lib/request"
import { forgetCopy, keepCopy, restoreCopy } from "./localCopy"

export const client: QueryClient = new QueryClient({
    queryCache: new QueryCache({
        // Signed out elsewhere, or the session ended: the local copy goes with it.
        onError: (error) => {
            if (error instanceof Refused && error.status === 401) forgetCopy(client)
        },
    }),
    // Live changes mark what others changed, so an answer may be used for 30 s before it is asked again.
    defaultOptions: { queries: { retry: false, networkMode: "always", staleTime: 30_000 } },
})

restoreCopy(client)
keepCopy(client)
