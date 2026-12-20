import { mutationOptions } from "@tanstack/react-query"
import { itemKeys } from "../../../../shared/api/hooks/items"
import { useAction } from "../../../../shared/api/useAction"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { VersionList, VersionsDialog } from "../ItemPanel/TextVersions"
import { saveDescription } from "./save"

/** The versions of the description. Whoever may change it restores an older one as the newest. */
export function DescriptionVersions({
    itemURL,
    text,
    canEdit,
    close,
}: {
    itemURL: string
    text: string
    canEdit: boolean
    close: () => void
}) {
    const restore = useAction(
        mutationOptions({ mutationFn: (body: string) => saveDescription(itemURL, body, text) }),
        [itemKeys.detail(itemURL)],
        close,
    )
    return (
        <VersionsDialog title="Versions of the description" close={close}>
            <VersionList
                url={itemURL}
                busy={restore.isPending}
                restore={canEdit ? (body) => restore.mutate(body) : undefined}
            />
            <ErrorText error={restore.error} />
        </VersionsDialog>
    )
}
