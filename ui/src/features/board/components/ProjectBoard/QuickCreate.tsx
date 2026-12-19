import type { AddItemInput } from "@kam/api"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { NewItem } from "../../../items/NewItem"
import { useBoard } from "../../hooks/useBoardContext"

/** The dialog that creates an item, for people who may, and what went wrong with the last change of the board. */
export function QuickCreate() {
    const { data, view, write, newItem, projectKey } = useBoard()
    return (
        <>
            {data.canEdit && (
                <NewItem
                    ref={newItem}
                    states={data.states}
                    labels={data.labels}
                    people={data.people}
                    modules={data.modules}
                    cycles={data.cycles}
                    templates={data.templates}
                    backlog={view.backlog}
                    busy={write.isPending}
                    error={write.error?.message}
                    save={(body, done) =>
                        write.mutate(
                            () =>
                                itemsApi.addItem({
                                    key: projectKey,
                                    body: body as AddItemInput,
                                }),
                            { onSuccess: done },
                        )
                    }
                />
            )}
            <ErrorText error={write.error} />
        </>
    )
}
