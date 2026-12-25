import { useQuery } from "@tanstack/react-query"
import { itemDevelopmentOptions } from "../../../../shared/api/hooks/codehosts"
import { itemAt } from "../../../../shared/api/hooks/items"

/** The development of an item at every code host. It is ready when any host is, and links are those of every host. */
export function useDevelopment(itemURL: string) {
    return useQuery({
        ...itemDevelopmentOptions(itemURL, itemAt(itemURL)),
        retry: false,
        select: (data) => ({
            ...data,
            ready: data.hosts.some((one) => one.status === "ready"),
            links: data.hosts.flatMap((one) => one.links),
        }),
    })
}

export const developmentKey = (itemURL: string) =>
    itemDevelopmentOptions(itemURL, itemAt(itemURL)).queryKey
