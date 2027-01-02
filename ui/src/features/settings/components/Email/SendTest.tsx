import type { ReactNode } from "react"
import type { TestEmailInput } from "@kam/api"
import { Button, cn } from "@kam/ui"
import { testEmailOptions } from "../../../../shared/api/hooks/email"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { fieldsOf } from "../../fieldsOf"
import { useSettingsChange } from "../../hooks/useSettingsChange"

/**
 * Sends a test message with the settings of one kind of mail. With `next`, sending is the page's main action, and that
 * takes its place once it went out.
 */
export function SendTest({
    to,
    kind,
    next,
}: {
    to?: string
    kind?: TestEmailInput["kind"]
    next?: ReactNode
}) {
    const test = useSettingsChange(testEmailOptions())
    const main = next !== undefined
    return (
        <>
            <form
                className={main ? cn("grid gap-3.5") : cn("flex max-w-md items-end gap-2")}
                onSubmit={(event) => test.mutate({ to: fieldsOf(event).to, kind })}
            >
                <label className="flex-1">
                    Send a test message to
                    <input name="to" type="email" defaultValue={to} required />
                </label>
                {!(main && test.isSuccess) && (
                    <Button
                        type="submit"
                        variant={main ? "default" : "outline"}
                        size={main ? "lg" : "default"}
                        className={main ? "w-full" : "h-9"}
                        disabled={test.isPending}
                    >
                        {test.isPending ? "Sending…" : "Send"}
                    </Button>
                )}
            </form>
            <ErrorText error={test.error} />
            {test.isSuccess && (
                <p role="status" className={main ? "text-ink-faint" : "mt-2 text-ink-faint"}>
                    Sent. Check that inbox.
                </p>
            )}
            {test.isSuccess && next}
        </>
    )
}
