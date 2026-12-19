import { Button } from "@kam/ui"
import { Lock } from "@kam/ui/icons"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { fullText } from "../../../../shared/lib/dates"
import type { WikiState } from "../../hooks/useWiki"

/** Pages someone deleted, folded away, each to restore. */
export function DeletedPages({ wiki }: { wiki: WikiState }) {
    const { index, hide } = wiki
    const deleted = index.data?.deleted ?? []
    return (
        <>
            {deleted.length > 0 && (
                <details className="mt-3 border-t border-line px-2 pt-2.5 text-xs">
                    <summary className="cursor-pointer text-muted">
                        Deleted pages ({deleted.length})
                    </summary>
                    <ul>
                        {deleted.map((gone) => (
                            <li key={gone.id} className="flex items-center gap-2 pt-2">
                                <span
                                    className="min-w-0 flex-1 truncate"
                                    title={
                                        "Deleted by " +
                                        gone.deletedBy +
                                        " · " +
                                        fullText(gone.deletedAt)
                                    }
                                >
                                    {gone.private && (
                                        <Lock
                                            size={11}
                                            aria-label="Private"
                                            className="mr-1 inline"
                                        />
                                    )}
                                    {gone.title}
                                </span>
                                <Button
                                    variant="outline"
                                    size="xs"
                                    aria-label={"Restore " + gone.title}
                                    disabled={hide.isPending}
                                    onClick={() =>
                                        hide.mutate({ page: gone.id, action: "restore" })
                                    }
                                >
                                    Restore
                                </Button>
                            </li>
                        ))}
                    </ul>
                </details>
            )}
            {hide.variables?.action === "restore" && <ErrorText error={hide.error} />}
        </>
    )
}
