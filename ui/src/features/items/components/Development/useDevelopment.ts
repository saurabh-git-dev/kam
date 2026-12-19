import { useQuery } from "@tanstack/react-query"
import { itemDevelopmentOptions } from "../../../../shared/api/hooks/codehosts"
import { itemAt } from "../../../../shared/api/hooks/items"

/** The development links of an item. Its status is ready when GitHub or any other code host is. */
export function useDevelopment(itemURL: string) {
    return useQuery({
        ...itemDevelopmentOptions(itemURL, itemAt(itemURL)),
        retry: false,
        // The rest of the page only asks if there is something to show.
        select: (data) => ({
            ...data,
            github: data.status,
            status: data.hosts?.some((one) => one.status === "ready")
                ? ("ready" as const)
                : data.status,
        }),
    })
}

/** The key the development links are read again by after a change. */
export const developmentKey = (itemURL: string) =>
    itemDevelopmentOptions(itemURL, itemAt(itemURL)).queryKey
