import type { DecideSuggestionsInput } from "@kam/api"
import { useEffect, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import {
    decideSuggestionsOptions,
    listSuggestionsOptions,
    pilotKeys,
} from "../../../shared/api/hooks/pilot"
import { required, type Suggestion } from "../SuggestionChange"

export type Action = DecideSuggestionsInput["action"]

export function useSuggestions(workspace: string, chat: string, request: string) {
    const client = useQueryClient()
    const all = useQuery(listSuggestionsOptions(workspace, chat))
    const rows = all.data?.filter((row) => row.call === request) ?? []
    const missing = !!all.data && !rows.length
    // A card that just arrived is not in the list that was loaded for an earlier one.
    useEffect(() => {
        if (missing)
            void client.invalidateQueries({ queryKey: pilotKeys.suggestions(workspace, chat) })
    }, [missing, client, workspace, chat])
    // Only what the person changed is kept here, so a card starts with what Pilot was asked for.
    const [changed, setChanged] = useState<Record<string, boolean>>({})
    const ticked = (row: Suggestion) =>
        row.fields.flatMap((field, index) =>
            required(row, field) || (changed[row.id + index] ?? !field.optional) ? [index] : [],
        )
    const [problems, setProblems] = useState<Record<string, string>>({})
    const [offers, setOffers] = useState<Record<string, string>>({})
    const forget = (ids: string[]) => {
        const cleared = Object.fromEntries(ids.map((id) => [id, ""]))
        setProblems((was) => ({ ...was, ...cleared }))
        setOffers((was) => ({ ...was, ...cleared }))
    }
    const decide = useMutation({
        ...decideSuggestionsOptions(),
        onMutate: ({ body: { ids = [] } }) => forget(ids),
        onSuccess: (result) => {
            setProblems((was) => ({ ...was, ...result.problems }))
            setOffers((was) => ({ ...was, ...result.offers }))
        },
        // Boards, lists and item names elsewhere may now be out of date.
        onSettled: () => client.invalidateQueries(),
    })
    return {
        all,
        rows,
        ticked,
        problems,
        offers,
        forget,
        decide,
        tick: (row: Suggestion, index: number) =>
            setChanged({ ...changed, [row.id + index]: !ticked(row).includes(index) }),
        decideOn: (action: Action, ids: string[]) =>
            decide.mutate({
                chat,
                body: {
                    action,
                    ids,
                    ...(action === "apply" && {
                        take: Object.fromEntries(
                            rows
                                .filter((row) => ids.includes(row.id))
                                .map((row) => [row.id, ticked(row)]),
                        ),
                    }),
                },
            }),
    }
}
