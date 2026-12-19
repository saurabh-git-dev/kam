import type { EditItemInput } from "@kam/api"
import { itemsApi } from "../../../shared/api/hooks/items"
import { usePanel, type Detail } from "../components/ItemPanel/context"

/** Changes of the open item's own properties: `update` sends the title and dates together, `bulk` one property. */
export function useItemPanelEdit() {
    const { detail, at, projectKey, id, write } = usePanel()
    const item = detail?.item
    const update = (patch: Partial<Detail["item"]>, onSuccess?: () => void) => {
        if (!item) return
        const { title, priority, startDate, dueDate } = item
        const body = { title, priority, startDate, dueDate, ...patch } as EditItemInput
        write.mutate({ run: () => itemsApi.editItem({ ...at, body }) }, { onSuccess })
    }
    const bulk = (data: object) =>
        write.mutate({
            run: () =>
                itemsApi.bulkEditProperties({ key: projectKey, body: { itemIds: [id], ...data } }),
        })
    return { update, bulk }
}
