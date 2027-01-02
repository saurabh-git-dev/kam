import type { InstructionsAnswer } from "@kam/api"
import { useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { Button } from "@kam/ui"
import { Advanced, Listed, Summary } from "./SettingsParts"
import {
    instructionsOptions,
    pilotSettingsKeys,
    saveInstructionsOptions,
} from "../../shared/api/hooks/pilot"
import { useAction } from "../../shared/api/useAction"
import { ErrorText } from "../../shared/components/ErrorText"

type Instructions = InstructionsAnswer

const ruleNames = {
    chat: "Chats, answers in comments and Slack",
    item: "Summary of a work item",
    project: "Summary of a project",
}

export function PilotInstructions() {
    const saved = useQuery(instructionsOptions())
    return (
        <Listed list={saved}>
            {(data) => (
                <div className="grid gap-6">
                    <Now data={data} />
                    <Write key={data.sessions + "\n\n" + data.summaries} data={data} />
                    <Advanced className="" title="Fixed rules">
                        <p className="text-ink-faint">
                            Pilot always gets these too. They keep your data safe and the answers
                            readable, so they cannot be changed, and they win when an instruction
                            says something else.
                        </p>
                        {data.rules.map((rule) => (
                            <section key={rule.name} aria-label={ruleNames[rule.name]}>
                                <h4 className="font-medium">{ruleNames[rule.name]}</h4>
                                <p className="mt-1 max-h-96 overflow-y-auto text-xs whitespace-pre-wrap text-ink-faint">
                                    {rule.text}
                                </p>
                            </section>
                        ))}
                    </Advanced>
                </div>
            )}
        </Listed>
    )
}

function Now({ data }: { data: Instructions }) {
    if (!data.sessions && !data.summaries)
        return (
            <Summary tone="off" title="No instructions yet">
                Pilot follows only its fixed rules.
            </Summary>
        )
    return (
        <Summary tone="ok" title="Pilot uses your instructions">
            <span>
                {data.sessions.length.toLocaleString()} characters for chats,{" "}
                {data.summaries.length.toLocaleString()} for summaries.
            </span>
        </Summary>
    )
}

function Write({ data }: { data: Instructions }) {
    const [chats, setChats] = useState(data.sessions)
    const [summaries, setSummaries] = useState(data.summaries)
    const save = useAction(saveInstructionsOptions(), [pilotSettingsKeys.all])
    const same = chats === data.sessions && summaries === data.summaries
    return (
        <form
            className="grid gap-5"
            onSubmit={(event) => {
                event.preventDefault()
                save.mutate({ sessions: chats, summaries })
            }}
        >
            <p className="text-ink-faint">
                Tell Pilot about your words, your style and how your team works. It counts for
                everyone, from the next question on. Longer text makes each question cost a little
                more.
            </p>
            <Text
                label="For chats, comments and Slack"
                example={
                    "Call customers “partners”.\nAnswer in short lists.\nA bug without steps to repeat is not ready to start."
                }
                value={chats}
                change={setChats}
                most={data.most}
            />
            <Text
                label="For summaries"
                example="Say first if a customer is waiting."
                value={summaries}
                change={setSummaries}
                most={data.most}
            />
            <div className="flex flex-wrap items-center gap-3">
                <Button type="submit" disabled={same || save.isPending}>
                    {save.isPending ? "Saving…" : "Save instructions"}
                </Button>
            </div>
            <ErrorText error={save.error} />
        </form>
    )
}

function Text({
    label,
    example,
    value,
    change,
    most,
}: {
    label: string
    example: string
    value: string
    change: (value: string) => void
    most: number
}) {
    return (
        <label className="grid gap-1">
            <span className="font-medium">{label}</span>
            <textarea
                rows={6}
                maxLength={most}
                value={value}
                placeholder={example}
                onChange={(event) => change(event.target.value)}
            />
            <small className="text-right text-ink-faint tabular-nums">
                {value.length.toLocaleString()} of {most.toLocaleString()} characters
            </small>
        </label>
    )
}
