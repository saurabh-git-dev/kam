import { useQuery } from "@tanstack/react-query"
import { Badge } from "@kam/ui"
import { X } from "@kam/ui/icons"
import { backgroundWorkOptions, clearWorkErrorOptions } from "../../shared/api/hooks/settings"
import { ErrorText } from "../../shared/components/ErrorText"
import { fullText } from "../../shared/lib/dates"
import { useChange } from "./hooks/useSettings"
import { Section, Summary } from "./components/Kit/Layout"
import { IconAction, List, Listed, Row } from "./components/Kit/Lists"
import { productName } from "../../shared/lib/product"

// What each kind of work does, in the words of this page.
const kinds: Record<string, string> = {
    inbox: "Inbox: turns changes into notifications",
    email: "Email notifications",
    push: "Web push",
    webhooks: "Webhooks",
    slack: "Slack messages",
    files: "Files: fetched from Slack and removed when deleted",
    cleanup: "Cleanup: old chats, sign-ins and errors, every hour",
    reminders: "Reminders: work due soon or overdue, every 5 minutes",
    backups: "Backups: the database and files to S3, as set under Backups",
}

/** How the work kam does in the background went the last time. Only Root sees it. */
export function BackgroundWork() {
    const work = useQuery(backgroundWorkOptions())
    const clear = useChange(clearWorkErrorOptions())
    const failing = (work.data ?? []).filter((one) => one.failures > 0).length
    return (
        <Section
            title="Background work"
            about={`What ${productName} does next to the web pages: notifications, email, webhooks, Slack and files. Work that keeps failing shows its last error here. Kinds that are not set up are not listed.`}
        >
            {!!work.data?.length && (
                <Summary
                    facts={[
                        {
                            label: "Working",
                            value: work.data.length - failing,
                            tone: "good",
                        },
                        { label: "Failing", value: failing, tone: failing ? "bad" : undefined },
                    ]}
                />
            )}
            <Listed list={work} empty={work.data?.length === 0 && "Nothing has run yet."}>
                {(rows) => (
                    <List label="Background work">
                        {rows.map((one) => (
                            <Row key={one.name}>
                                <span className="min-w-0 flex-1">
                                    {kinds[one.name] ?? one.name}
                                    <small className="block text-xs text-muted">
                                        Ran {fullText(one.ranAt)}
                                        {one.okAt
                                            ? ` · last went well ${fullText(one.okAt)}`
                                            : " · has not gone well yet"}
                                    </small>
                                    {one.error && one.errorAt && (
                                        <small className="block text-xs wrap-break-word text-muted">
                                            {one.doing} · {fullText(one.errorAt)}: {one.error}
                                        </small>
                                    )}
                                </span>
                                <Badge variant={one.failures > 0 ? "destructive" : "secondary"}>
                                    {one.failures > 0
                                        ? `Failing, ${one.failures} in a row`
                                        : "Working"}
                                </Badge>
                                {one.error && (
                                    <IconAction
                                        label="Clear error"
                                        disabled={clear.isPending}
                                        onClick={() => clear.mutate({ name: one.name })}
                                    >
                                        <X size={14} />
                                    </IconAction>
                                )}
                            </Row>
                        ))}
                    </List>
                )}
            </Listed>
            <ErrorText error={clear.error} />
        </Section>
    )
}
