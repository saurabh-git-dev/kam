import type { Memory } from "@kam/api"
import { Pencil, Trash2 } from "@kam/ui/icons"
import { AppLink } from "../../../../shared/components/AppLink"
import { agoText } from "../../../../shared/lib/dates"
import { IconAction } from "../../../settings/SettingsParts"
import type { Memories } from "./useMemories"

/** One memory: its text, what it is about, where it was learned and when it was last used. */
export function MemoryRow({ m, page }: { m: Memory; page: Memories }) {
    const about = m.item || m.projects.join(", ")
    return (
        <li className="flex items-start gap-3 border-b border-line py-3">
            <span className="min-w-0 flex-1 text-sm">
                <span className="block whitespace-pre-wrap">{m.text}</span>
                <span className="mt-0.5 block text-xs text-ink-faint">
                    {about && <>{about} · </>}
                    {m.link ? (
                        <AppLink className="text-primary-text" href={m.link}>
                            {m.learned}
                        </AppLink>
                    ) : (
                        m.learned
                    )}
                    {" · used " + agoText(m.lastUsed)}
                </span>
            </span>
            <IconAction label="Edit memory" onClick={() => page.edit(m)}>
                <Pencil size={14} />
            </IconAction>
            <IconAction label="Delete memory" onClick={() => page.remove(m)}>
                <Trash2 size={14} />
            </IconAction>
        </li>
    )
}
