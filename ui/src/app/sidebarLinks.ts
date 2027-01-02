import { BellRing, BookOpen, Inbox, ListChecks, MessageSquare } from "@kam/ui/icons"
import { useFeature } from "../shared/lib/features"
import { can, useMe } from "../shared/lib/me"

const links = [
    ["Inbox", "inbox", Inbox],
    ["My work", "my-work", ListChecks],
    ["Wiki", "wiki", BookOpen],
    ["Discussions", "discussions", MessageSquare],
    ["Reminders", "reminders", BellRing],
] as const

/** The places everyone has, in the sidebar and its rail: those the person may open. */
export function useSidebarLinks() {
    const me = useMe().data
    const wikiOn = useFeature("wiki")
    return links.filter(
        ([, path]) =>
            (path !== "reminders" || can(me, "reminders.read")) && (path !== "wiki" || wikiOn),
    )
}
