import type { EditItemInput } from "@kam/api"
import { itemsApi } from "../../../shared/api/hooks/items"
import { usePanel, type Detail } from "../components/ItemPanel/context"

export function useItemPanelEdit() {
    const { detail, at, projectKey, id, write } = usePanel()
    /** With `onError`, the caller shows the failure itself, so the panel doesn't show it a second time. */
    const update = (
        patch: Partial<Detail>,
        onSuccess?: () => void,
        onError?: (error: Error) => void,
    ) => {
        if (!detail) return
        const { title, priority, startDate, dueDate } = detail
        const body = { title, priority, startDate, dueDate, ...patch } as EditItemInput
        write.mutate(
            { run: () => itemsApi.editItem({ ...at, body }) },
            {
                onSuccess,
                onError:
                    onError &&
                    ((error) => {
                        write.reset()
                        onError(error)
                    }),
            },
        )
    }
    const bulk = (data: object) =>
        write.mutate({
            run: () =>
                itemsApi.bulkEditProperties({ key: projectKey, body: { itemIds: [id], ...data } }),
        })
    return { update, bulk }
}
