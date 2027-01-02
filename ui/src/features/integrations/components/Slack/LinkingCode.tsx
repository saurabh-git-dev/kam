import type { AccountStatusAnswer } from "@kam/api"
import { Button } from "@kam/ui"
import type { SlackLink } from "../../hooks/useSlackAccount"
import { Advanced } from "../../../settings/SettingsParts"
import { productName } from "../../../../shared/lib/product"

export function LinkingCode({
    account,
    action,
}: {
    account: AccountStatusAnswer
    action: SlackLink
}) {
    return (
        <Advanced className="" title="Use a linking code" defaultOpen={account.codePending}>
            <p className="text-sm text-ink-faint">
                In {account.teamName}, open your Slack profile and choose{" "}
                <strong>More → Copy member ID</strong>. {productName} will send a code to you in
                Slack.
            </p>
            <form
                className="flex flex-wrap items-end gap-3"
                onSubmit={(event) => {
                    event.preventDefault()
                    action.mutate({ type: "challenge", form: event.currentTarget })
                }}
            >
                <label>
                    Slack member ID
                    <input name="memberId" autoComplete="off" maxLength={32} required />
                </label>
                <Button type="submit" variant="outline" disabled={action.isPending}>
                    {account.codePending
                        ? "Send another code in Slack"
                        : "Send linking code in Slack"}
                </Button>
            </form>
            {account.codePending && (
                <form
                    className="flex flex-wrap items-end gap-3"
                    onSubmit={(event) => {
                        event.preventDefault()
                        action.mutate({ type: "confirm", form: event.currentTarget })
                    }}
                >
                    <label>
                        Linking code
                        <input
                            name="code"
                            type="password"
                            autoComplete="one-time-code"
                            maxLength={16}
                            required
                        />
                    </label>
                    <Button type="submit" disabled={action.isPending}>
                        Link Slack account
                    </Button>
                </form>
            )}
        </Advanced>
    )
}
