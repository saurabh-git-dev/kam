import { Button, Input } from "@kam/ui"
import { Plus, Search } from "@kam/ui/icons"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { LoadingRows } from "../../../../shared/components/Loading"
import { SwitchRow } from "../../../settings/components/Kit/Inputs"
import { MemoryDialog } from "./MemoryDialog"
import { MemoryRow } from "./MemoryRow"
import { useMemories } from "./useMemories"

/** What Pilot remembers for the person: the switch and the count, then the list to search, change and delete. */
export function PilotMemory({ workspace }: { workspace: string }) {
    const page = useMemories(workspace)
    const { list } = page
    const data = list.data
    return (
        <div className="grid gap-6">
            {data && (
                <div className="rounded-xl border">
                    <SwitchRow
                        name="Pilot remembers for you"
                        about={
                            data.team
                                ? `${data.count} ${data.count === 1 ? "memory" : "memories"}. Off stops saving and using them; they stay until you delete them.`
                                : "Memory is turned off for the team in Pilot settings."
                        }
                        checked={data.mine && data.team}
                        disabled={!data.team || page.switching}
                        onChange={page.switch}
                    />
                </div>
            )}
            <ErrorText error={page.error ?? list.error} />
            <div className="flex flex-wrap items-center gap-3">
                <label className="relative min-w-48 flex-1">
                    <Search
                        size={14}
                        className="absolute top-1/2 left-2.5 -translate-y-1/2 text-ink-faint"
                    />
                    <Input
                        aria-label="Search memories"
                        className="pl-8"
                        placeholder="Search"
                        value={page.search}
                        onChange={(event) => page.setSearch(event.target.value)}
                    />
                </label>
                <Button size="sm" onClick={page.create}>
                    <Plus size={15} />
                    Add memory
                </Button>
            </div>
            {list.isPending && <LoadingRows label="Loading memories" />}
            {data &&
                (data.items.length ? (
                    <ul className="border-t border-line" aria-label="Memories">
                        {data.items.map((m) => (
                            <MemoryRow key={m.id} m={m} page={page} />
                        ))}
                    </ul>
                ) : (
                    <p className="text-sm text-ink-faint">
                        {page.searching
                            ? "No memory matches."
                            : 'Pilot remembers only what you ask it to. Tell it "remember …" anywhere you ask it, or add a memory here.'}
                    </p>
                ))}
            {data && data.count > 0 && !page.searching && (
                <div>
                    <Button variant="ghost" size="sm" onClick={() => page.removeAll(data.count)}>
                        Delete all
                    </Button>
                </div>
            )}
            {page.dialog && <MemoryDialog key={page.dialog.editing ?? "new"} page={page} />}
        </div>
    )
}
