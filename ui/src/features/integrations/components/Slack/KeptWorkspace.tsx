import type { WorkspaceChange, WorkspaceStatusAnswer } from "@kam/api"
import { Button } from "@kam/ui"
import { Trash2 } from "@kam/ui/icons"
import { useAction } from "../../../../shared/api/useAction"
import {
    removeWorkspaceOptions,
    replaceWorkspaceOptions,
    slackKeys,
} from "../../../../shared/api/hooks/slack"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { confirm } from "../../../../shared/lib/confirm"
import { productName } from "../../../../shared/lib/product"

const threads = (n: number) => (n === 1 ? "1 linked thread" : `${n} linked threads`)
const accounts = (n: number) => (n === 1 ? "1 linked account" : `${n} linked accounts`)

/** What replacing the workspace kept removes, as the list of a question. */
export function removed(change: { threads: number; accounts: number }) {
    return [
        change.threads === 1
            ? "1 linked thread is unlinked from its work item"
            : `${threads(change.threads)} are unlinked from their work items`,
        change.accounts === 1
            ? "1 linked account is removed"
            : `${accounts(change.accounts)} are removed`,
    ]
}

/** The workspace kept while Slack is disconnected: connect it again to keep what was linked, or remove it all. */
function Kept({ slack, workspace }: { slack: WorkspaceStatusAnswer; workspace: string }) {
    const remove = useAction(removeWorkspaceOptions(), [slackKeys.workspace(workspace)])
    const kept = slack.kept
    if (!kept) return null
    return (
        <div className="grid gap-2 text-sm">
            <p>
                Last connected to {kept.teamName}. Connect it again to keep {threads(kept.threads)}{" "}
                and {accounts(kept.accounts)}.
            </p>
            <Button
                variant="outline"
                size="sm"
                className="w-fit"
                disabled={remove.isPending}
                onClick={() =>
                    confirm(
                        {
                            title: "Remove Slack data?",
                            about: `${productName} forgets ${kept.teamName} and what was linked to it. This can’t be undone.`,
                            list: [
                                ...removed(kept),
                                "Channels with kept messages are archived: read-only for their members, with their messages",
                            ],
                            action: "Remove Slack data",
                            danger: true,
                        },
                        () => remove.mutate(),
                    )
                }
            >
                <Trash2 aria-hidden />
                Remove Slack data
            </Button>
            <ErrorText error={remove.error} />
        </div>
    )
}

/** The app was installed in another workspace: it connects only when an admin says to replace the one kept. */
function Held({ held, workspace }: { held: WorkspaceChange; workspace: string }) {
    const answer = useAction(replaceWorkspaceOptions(), [slackKeys.workspace(workspace)])
    const ask = () =>
        confirm(
            {
                title: `Replace ${held.keptTeam} with ${held.newTeam}?`,
                about: `${productName} was connected to ${held.keptTeam}. Connecting ${held.newTeam} instead removes what was linked to it. This can’t be undone.`,
                list: removed(held),
                action: `Connect ${held.newTeam}`,
                other: { action: `Keep ${held.keptTeam}`, go: () => answer.mutate(false) },
                danger: true,
            },
            () => answer.mutate(true),
        )
    return (
        <div className="grid gap-2 text-sm">
            <p>
                The Slack app was installed in {held.newTeam}, not in {held.keptTeam}. It connects
                once you choose to replace {held.keptTeam}.
            </p>
            <Button
                variant="outline"
                size="sm"
                className="w-fit"
                disabled={answer.isPending}
                onClick={ask}
            >
                Replace {held.keptTeam}…
            </Button>
            <ErrorText error={answer.error} />
        </div>
    )
}

export function KeptWorkspace({
    slack,
    workspace,
}: {
    slack: WorkspaceStatusAnswer
    workspace: string
}) {
    return (
        <>
            {!slack.connected && <Kept slack={slack} workspace={workspace} />}
            {slack.held && <Held held={slack.held} workspace={workspace} />}
        </>
    )
}
