import { useMutation, useQueryClient } from "@tanstack/react-query"
import { itemKeys } from "../../../shared/api/hooks/items"
import { uploadFile } from "../../../shared/editor/uploadFile"
import { Refused } from "../../../shared/lib/request"
import type { Write } from "../components/ItemPanel/context"

/** The changes of an open item: one write at a time, and reading the item again. */
export function useItemPanelWrite(url: string, workspace: string, onSave: () => void) {
    const client = useQueryClient()
    const write = useMutation({
        mutationFn: async ({ run, conflict }: Write) => {
            try {
                await run()
            } catch (problem) {
                if (conflict && problem instanceof Refused && problem.status === 409)
                    throw new Error(conflict, { cause: problem })
                throw problem
            }
        },
        onSuccess: async (_, { wide }) => {
            if (wide) {
                void client.invalidateQueries({ queryKey: ["board", workspace] })
                void client.invalidateQueries({ queryKey: itemKeys.detail() })
                return
            }
            await client.invalidateQueries({ queryKey: itemKeys.detail(url) })
            onSave()
        },
    })
    const refresh = async () => {
        await client.invalidateQueries({ queryKey: itemKeys.detail(url) })
        onSave()
    }
    return { write, refresh }
}

/** Adds files to an open item, one after the other. The item is read again whether it worked or not. */
export function useItemPanelUpload(url: string, onSave: () => void) {
    const client = useQueryClient()
    return useMutation({
        mutationFn: async (batch: File[]) => {
            for (const file of batch) await uploadFile(url, file)
        },
        onSettled: () => {
            onSave()
            return client.invalidateQueries({ queryKey: itemKeys.detail(url) })
        },
    })
}
