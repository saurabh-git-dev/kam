import { Button } from "@kam/ui"
import { CircleCheck } from "@kam/ui/icons"
import { ErrorText } from "../../shared/components/ErrorText"
import { signInMark } from "../../providers/registry"
import { linkResult, linkResults, useLink, useLinked } from "./linking"

/** The required providers, for someone who has to link them before they can use kam. */
export function LinkRequired() {
    const linked = useLinked()
    const link = useLink()
    const result = linkResult()
    if (linked.error) return <ErrorText error={linked.error} />
    const data = linked.data
    if (!data) return null
    return (
        <div className="grid gap-2">
            {result && result !== linkResults.done && <p role="alert">{result}</p>}
            {data.available
                .filter((one) => one.required)
                .map((one) => {
                    const Mark = signInMark(one.kind)
                    const mine = data.providers.find((provider) => provider.id === one.id)
                    if (!mine)
                        return (
                            <Button
                                key={one.id}
                                variant="outline"
                                size="lg"
                                className="w-full"
                                disabled={link.isPending}
                                onClick={() => link.mutate(one.id)}
                            >
                                <Mark size={16} /> Link {one.name}
                            </Button>
                        )
                    return (
                        <p
                            key={one.id}
                            className="flex items-center gap-2 rounded-md border border-line px-3 py-2 text-sm"
                        >
                            <Mark size={16} />
                            <span className="min-w-0 flex-1 truncate">
                                {one.name}
                                {mine.account && (
                                    <span className="text-muted"> · {mine.account}</span>
                                )}
                            </span>
                            <CircleCheck
                                size={16}
                                className="text-green-600 dark:text-green-400"
                                aria-label="Linked"
                            />
                        </p>
                    )
                })}
            <ErrorText error={link.error} />
        </div>
    )
}
