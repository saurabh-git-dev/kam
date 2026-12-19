import type { NumbersAnswer } from "@kam/api"
import { fullText } from "../../../../shared/lib/dates"
import { Counts, share, Tiles } from "./Tables"

const reasons: Record<string, string> = {
    wrong: "Something is wrong",
    missing: "Something is missing",
    long: "Too long",
    other: "Something else",
    "": "No reason given",
}

/** The thumbs under the answers in chats, and the notes that came with them. */
export function Ratings({ ratings, notes }: Pick<NumbersAnswer, "ratings" | "notes">) {
    const sum = (good: boolean) =>
        ratings.filter((one) => one.good === good).reduce((all, one) => all + one.count, 0)
    const good = sum(true)
    const bad = sum(false)
    return (
        <section className="space-y-4">
            <div>
                <h3 className="font-semibold">What people think of the answers</h3>
                <p className="text-muted">
                    From the thumbs under an answer in a chat, without names and questions.
                </p>
            </div>
            <Tiles
                rows={[
                    ["Rated", (good + bad).toLocaleString()],
                    ["Good", share(good, good + bad)],
                    ["Bad", share(bad, good + bad)],
                ]}
            />
            {bad > 0 && (
                <Counts
                    title="What was not good"
                    unit="Answers"
                    rows={ratings
                        .filter((one) => !one.good)
                        .map((one) => [reasons[one.reason], one.count])}
                />
            )}
            {notes.length > 0 && (
                <ul className="max-h-80 divide-y divide-line overflow-y-auto rounded-xl border border-line bg-panel">
                    {notes.map((one, i) => (
                        <li key={i} className="px-4 py-2 wrap-break-word">
                            {one.note}
                            <small className="block text-xs text-muted">
                                {one.reason && reasons[one.reason] + " · "}
                                {fullText(one.createdAt)}
                            </small>
                        </li>
                    ))}
                </ul>
            )}
        </section>
    )
}
