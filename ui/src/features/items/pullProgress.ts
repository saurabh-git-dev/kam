import type { CodehostProgress } from "@kam/api"

/** How far an open pull request is, as the code host tells the account of the person looking. */
export type PullProgress = CodehostProgress

const reviewWords = {
    approved: "Approved",
    changes_requested: "Changes requested",
    pending: "Review pending",
}
const checkWords = {
    running: "Checks running",
    passed: "Checks passed",
    failed: "Checks failed",
}

export type ProgressMark =
    | { part: "review"; value: NonNullable<PullProgress["review"]>; word: string }
    | { part: "checks"; value: NonNullable<PullProgress["checks"]>; word: string }

/** What a host told, review first. A part the host did not tell, or one this page does not know, is left out. */
export function progressMarks(progress?: PullProgress | null): ProgressMark[] {
    const marks: ProgressMark[] = []
    const review = progress?.review
    const checks = progress?.checks
    if (review && Object.hasOwn(reviewWords, review))
        marks.push({ part: "review", value: review, word: reviewWords[review] })
    if (checks && Object.hasOwn(checkWords, checks))
        marks.push({ part: "checks", value: checks, word: checkWords[checks] })
    return marks
}

export const progressWords = (progress?: PullProgress | null) =>
    progressMarks(progress).map((mark) => mark.word)
