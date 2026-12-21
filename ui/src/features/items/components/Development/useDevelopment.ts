import { useQuery } from "@tanstack/react-query"
import { itemDevelopmentOptions } from "../../../../shared/api/hooks/codehosts"
import { itemAt } from "../../../../shared/api/hooks/items"

/** The development links of an item. Its status is ready when GitHub or any other code host is. */
export function useDevelopment(itemURL: string) {
    return useQuery({
        ...itemDevelopmentOptions(itemURL, itemAt(itemURL)),
        retry: false,
        select: (data) => ({
            ...data,
            github: data.status,
            status: data.hosts?.some((one) => one.status === "ready")
                ? ("ready" as const)
                : data.status,
        }),
    })
}

export const developmentKey = (itemURL: string) =>
    itemDevelopmentOptions(itemURL, itemAt(itemURL)).queryKey
