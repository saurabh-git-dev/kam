import type { RateAnswerInputReasonEnum, Rating } from "@kam/api"
import { useId, useState } from "react"
import { useMutation, useQueryClient } from "@tanstack/react-query"
import { Button, Textarea } from "@kam/ui"
import { ThumbsDown, ThumbsUp } from "@kam/ui/icons"
import { pilotKeys, rateAnswerOptions } from "../../shared/api/hooks/pilot"
import { ErrorText } from "../../shared/components/ErrorText"
import { TipButton } from "./TipButton"

const reasons = [
    ["wrong", "Something is wrong"],
    ["missing", "Something is missing"],
    ["long", "Too long"],
    ["other", "Something else"],
] as const

/** Thumbs up or down for an answer. Down can also say why. */
export function RateAnswer({
    chat,
    answer,
    rating,
}: {
    chat: string
    answer: number
    rating?: Rating | null
}) {
    const client = useQueryClient()
    const id = useId()
    const [asking, setAsking] = useState(false)
    const [note, setNote] = useState(rating?.note ?? "")
    const [reason, setReason] = useState((rating?.reason ?? "") as RateAnswerInputReasonEnum | "")
    const save = useMutation({
        ...rateAnswerOptions(),
        onSuccess: () => client.invalidateQueries({ queryKey: pilotKeys.everyChat() }),
    })
    // Shows the choice at once, also while it is being saved.
    const now = save.isPending ? save.variables.body.good : rating?.good
    const choose = (good: boolean) => {
        const again = now === good
        setAsking(!good && !again)
        if (again || good) {
            setNote("")
            setReason("")
        }
        save.mutate({ chat, message: answer, body: again ? {} : { good } })
    }
    return (
        <>
            {([true, false] as const).map((good) => {
                const Icon = good ? ThumbsUp : ThumbsDown
                const name = good ? "Good answer" : "Bad answer"
                return (
                    <TipButton
                        key={name}
                        label={name}
                        className={now === good ? "text-accent" : undefined}
                        aria-pressed={now === good}
                        disabled={save.isPending}
                        onClick={() => choose(good)}
                    >
                        <Icon fill={now === good ? "currentColor" : "none"} />
                    </TipButton>
                )
            })}
            <ErrorText error={save.error} className="p-0 text-xs" />
            {asking && (
                <div className="w-full">
                    <form
                        className="mt-1 grid max-w-lg gap-3 rounded-lg border border-line bg-panel p-3"
                        onSubmit={(event) => {
                            event.preventDefault()
                            save.mutate(
                                {
                                    chat,
                                    message: answer,
                                    body: { good: false, reason: reason || undefined, note },
                                },
                                { onSuccess: () => setAsking(false) },
                            )
                        }}
                    >
                        <fieldset className="flex flex-wrap gap-2">
                            <legend className="mb-2 font-medium">What was not good?</legend>
                            {reasons.map(([value, label]) => (
                                <label
                                    key={value}
                                    className="flex cursor-pointer items-center gap-2 rounded-md border border-line px-2 py-1 has-checked:border-primary"
                                >
                                    <input
                                        type="radio"
                                        name={id}
                                        checked={reason === value}
                                        onChange={() => setReason(value)}
                                    />
                                    {label}
                                </label>
                            ))}
                        </fieldset>
                        <div className="grid gap-1">
                            <label htmlFor={id + "-note"}>
                                What would have been better? (optional)
                            </label>
                            <Textarea
                                id={id + "-note"}
                                className="min-h-0 font-normal"
                                rows={2}
                                maxLength={500}
                                value={note}
                                onChange={(event) => setNote(event.target.value)}
                            />
                        </div>
                        <p className="text-xs text-muted">
                            People who manage AI can read this. They do not see your name, your
                            question or the answer.
                        </p>
                        <div className="flex justify-end gap-2">
                            <Button
                                type="button"
                                variant="ghost"
                                size="sm"
                                onClick={() => setAsking(false)}
                            >
                                Skip
                            </Button>
                            <Button
                                type="submit"
                                size="sm"
                                disabled={save.isPending || (!reason && !note.trim())}
                            >
                                Send
                            </Button>
                        </div>
                    </form>
                </div>
            )}
        </>
    )
}
