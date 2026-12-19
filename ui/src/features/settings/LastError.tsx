import { fullText } from "../../shared/lib/dates"
import { useQuery } from "@tanstack/react-query"
import { Button } from "@kam/ui"
import {
    clearIntegrationErrorOptions,
    integrationErrorsOptions,
} from "../../shared/api/hooks/settings"
import { ErrorText } from "../../shared/components/ErrorText"
import { useChange } from "./hooks/useSettings"
import { Aside } from "./components/Kit/Lists"

// The server gives only the errors of integrations that you may manage.
const useIntegrationErrors = () =>
    useQuery({ ...integrationErrorsOptions(), refetchInterval: 15_000 })

// What went wrong the last time with an integration. It stays after the next success, until someone clears it.
export function LastError({ of }: { of: string }) {
    const errors = useIntegrationErrors()
    const clear = useChange(clearIntegrationErrorOptions())
    const last = errors.data?.find((one) => one.integration === of)
    if (!last) return null
    return (
        <section
            aria-label="Last error"
            className="mb-5 grid gap-1 rounded-xl border bg-soft p-4 text-sm"
        >
            <div className="flex flex-wrap items-center gap-3">
                <h3 className="flex-1 font-semibold">Last error</h3>
                <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    disabled={clear.isPending}
                    onClick={() => clear.mutate({ integration: of })}
                >
                    Clear
                </Button>
            </div>
            <p className="text-muted">
                {last.doing} · {fullText(last.at)}
            </p>
            <p className="wrap-break-word">{last.message}</p>
            <ErrorText error={clear.error} />
        </section>
    )
}

// For a list: says that the place behind it shows an error.
export function LastErrorNote({ of }: { of: string[] }) {
    const found = useIntegrationErrors().data?.filter((one) => of.includes(one.integration)) ?? []
    if (!found.length) return null
    const last = Math.max(...found.map((one) => Date.parse(one.at)))
    return <Aside>Last error {fullText(last)}</Aside>
}
