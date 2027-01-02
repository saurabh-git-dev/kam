import { useQuery } from "@tanstack/react-query"
import { Badge } from "@kam/ui"
import { X } from "@kam/ui/icons"
import { backgroundWorkOptions, clearWorkErrorOptions } from "../../shared/api/hooks/settings"
import { ErrorText } from "../../shared/components/ErrorText"
import { fullText } from "../../shared/lib/dates"
import { useSettingsChange } from "./hooks/useSettingsChange"
import { Section, Summary } from "./components/Kit/Layout"
import { IconAction, List, Listed, Row } from "./components/Kit/Lists"
import { productName } from "../../shared/lib/product"
import { Failure } from "./components/Kit/Failure"
import { jobName } from "./jobNames"

export function BackgroundWork() {
    const work = useQuery(backgroundWorkOptions())
    const clear = useSettingsChange(clearWorkErrorOptions())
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
                                    {jobName(one.name)}
                                    <small className="block text-xs text-ink-faint">
                                        Ran {fullText(one.ranAt)}
                                        {one.okAt
                                            ? ` · last went well ${fullText(one.okAt)}`
                                            : " · has not gone well yet"}
                                    </small>
                                    {one.failures > 0 && one.error && (
                                        <Failure
                                            doing={one.doing}
                                            at={one.errorAt}
                                            error={one.error}
                                        />
                                    )}
                                </span>
                                <Badge variant={one.failures > 0 ? "destructive" : "secondary"}>
                                    {one.failures > 0
                                        ? `Failing, ${one.failures} in a row`
                                        : "Working"}
                                </Badge>
                                {one.failures > 0 && one.error && (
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
