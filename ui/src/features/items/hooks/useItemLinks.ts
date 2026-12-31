import { useQuery } from "@tanstack/react-query"
import { listItemDiscussionLinksOptions } from "../../../shared/api/hooks/discussions"

/** What of the chat services is linked to the item, as the reader may see it. */
export function useItemLinks(itemURL: string) {
    return useQuery({ ...listItemDiscussionLinksOptions(itemURL), retry: false }).data ?? []
}
