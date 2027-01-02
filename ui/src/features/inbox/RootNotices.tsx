import { DateText } from "../../shared/components/DateText"
import { withClock } from "../../shared/lib/dates"
import { Button } from "@kam/ui"
import { useQuery } from "@tanstack/react-query"
import { useAction } from "../../shared/api/useAction"
import { TriangleAlert, X } from "@kam/ui/icons"
import { AppLink } from "../../shared/components/AppLink"
import { can, useMe } from "../../shared/lib/me"
import { adminNoticesOptions, dismissAdminNoticeOptions } from "../../shared/api/hooks/settings"

export function RootNotices() {
    const me = useMe()
    const root = can(me.data, "*")
    const notices = useQuery({ ...adminNoticesOptions(), enabled: root, refetchInterval: 60_000 })
    const dismiss = useAction(dismissAdminNoticeOptions(), [adminNoticesOptions().queryKey])
    if (!root || !notices.data?.length) return null
    return (
        <ul className="mt-4 grid gap-2" aria-label="Notices for Root">
            {notices.data.map((n) => (
                <li
                    key={n.id}
                    className="flex items-start gap-3 rounded-lg border border-bad/40 bg-bad/6 p-3 text-sm"
                >
                    <TriangleAlert size={16} className="mt-0.5 shrink-0 text-bad" />
                    <span className="min-w-0 flex-1">
                        <strong>{n.title}</strong>
                        <span className="block wrap-break-word text-ink-faint">
                            {withClock(n.body)}
                        </span>
                        <span className="mt-1 block text-xs text-ink-faint">
                            <DateText at={n.at} form="date" />
                            {n.link && (
                                <>
                                    {" · "}
                                    <AppLink
                                        href={n.link}
                                        className="text-primary-text hover:underline"
                                    >
                                        Open settings
                                    </AppLink>
                                </>
                            )}
                        </span>
                    </span>
                    <Button
                        variant="ghost"
                        size="icon-sm"
                        aria-label={"Dismiss · " + n.title}
                        title="Dismiss"
                        disabled={dismiss.isPending}
                        onClick={() => dismiss.mutate(n.id)}
                    >
                        <X size={15} />
                    </Button>
                </li>
            ))}
        </ul>
    )
}
